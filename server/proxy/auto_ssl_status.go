package proxy

import (
	"crypto/ecdsa"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"io"
	"math"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"ehang.io/nps/lib/file"
)

// CertificateExpiry describes public leaf metadata only.
type CertificateExpiry struct {
	Algorithm string
	KeyType   string `json:",omitempty"`
	ExpiresAt int64
	DaysLeft  int
}

// All times are Unix seconds. ExpiresAt=0 means no certificate is available.
// This is deliberately separate from the private key and the ACME challenge.
type CertificateStatus struct {
	certHistory
	AutoSSLKeyType   string              `json:",omitempty"`
	KeyChangePending bool                `json:",omitempty"`
	Certificates     []CertificateExpiry `json:",omitempty"`
	State            string
	ExpiresAt        int64
	DaysLeft         int
	FailureLimit     int
	CanRetry         bool
	Paused           bool
}

func certificateKeyType(cert *x509.Certificate) string {
	switch pub := cert.PublicKey.(type) {
	case *rsa.PublicKey:
		return "rsa" + strconv.Itoa(pub.N.BitLen())
	case *ecdsa.PublicKey:
		return "ecdsa" + strconv.Itoa(pub.Curve.Params().BitSize)
	}
	return ""
}

func (st *CertificateStatus) expiry(cert *x509.Certificate, now time.Time) {
	item := CertificateExpiry{
		Algorithm: cert.PublicKeyAlgorithm.String(),
		KeyType:   certificateKeyType(cert),
		ExpiresAt: cert.NotAfter.Unix(),
		DaysLeft:  max(0, int(math.Ceil(cert.NotAfter.Sub(now).Hours()/24))),
	}
	st.Certificates = append(st.Certificates, item)
	if st.ExpiresAt == 0 || item.ExpiresAt < st.ExpiresAt {
		st.ExpiresAt, st.DaysLeft = item.ExpiresAt, item.DaysLeft
	}
}

func publicCertError(err error) string {
	// Keep local file names and request URLs out of client-facing responses.
	var pathErr *os.PathError
	var linkErr *os.LinkError
	var requestErr *url.Error
	switch {
	case errors.As(err, &pathErr):
		return "certificate storage: " + pathErr.Err.Error()
	case errors.As(err, &linkErr):
		return "certificate storage: " + linkErr.Err.Error()
	case errors.As(err, &requestErr):
		err = requestErr.Err
	}
	msg := []rune(strings.Join(strings.Fields(err.Error()), " "))
	if len(msg) > 400 {
		return string(msg[:400]) + "…"
	}
	return string(msg)
}

func HostCertificateStatus(h *file.Host) CertificateStatus {
	now := time.Now()
	if h.Scheme == "http" {
		return CertificateStatus{State: "http"}
	}
	if !h.AutoSSL {
		return manualCertificateStatus(h, now)
	}
	order := orderForHost(h)
	st := CertificateStatus{AutoSSLKeyType: order.keyType}
	if !file.ValidAutoSSLHost(h.Host) || h.NoStore || !file.ValidAutoSSLKeyType(order.keyType) {
		st.State = "invalid"
		return st
	}
	s := activeAutoSSL.Load()
	if s == nil || s.ctx.Err() != nil {
		st.State = "unavailable"
		return st
	}
	d := s.domain(order.name)
	d.mu.Lock()
	defer d.mu.Unlock()
	st.certHistory, st.FailureLimit = d.history, autoSSLFailureLimit
	st.Paused = st.Failures >= autoSSLFailureLimit
	// An expired fallback must not make a valid replacement show zero days.
	valid := d.valid(now)
	st.KeyChangePending = valid
	for _, cert := range []*tls.Certificate{d.cert, d.rsaCert} {
		if cert == nil || (valid && !certificateValid(cert, now)) {
			continue
		}
		st.expiry(cert.Leaf, now)
		if certificateKeyType(cert.Leaf) == order.keyType {
			st.KeyChangePending = false
		}
	}
	st.CanRetry = !h.IsClose && d.canStart(now, order.keyType, true)
	switch {
	case h.IsClose:
		st.State = "stopped"
		st.NextRetry = 0
	case d.done != nil:
		st.State = "issuing"
		if valid {
			st.State = "renewing"
		}
		st.NextRetry = 0
	case st.Paused:
		st.State = "paused"
	case st.Failures > 0:
		st.State = "backoff"
	case valid:
		st.State = "valid"
	case d.cert != nil || d.rsaCert != nil:
		st.State = "expired"
	default:
		st.State = "pending"
	}
	return st
}

// RetryHostCertificate runs asynchronously so the admin request never needs
// to wait for the CA. The same domain lock also covers TLS and scheduled work.
func RetryHostCertificate(h *file.Host) error {
	s := activeAutoSSL.Load()
	if s == nil || s.ctx.Err() != nil {
		return errors.New("HTTPS listener is unavailable")
	}
	order := orderForHost(h)
	if !canAutoSSL(h, order.name) || order.check() != nil {
		return errors.New("automatic SSL host is not active")
	}
	d := s.domain(order.name)
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.start(s, order, true) {
		return errors.New("certificate retry is not available yet")
	}
	return nil
}

func manualCertificateStatus(h *file.Host, now time.Time) CertificateStatus {
	if h.CertFilePath == "" || h.KeyFilePath == "" {
		return CertificateStatus{State: "passthrough"}
	}
	st := CertificateStatus{State: "invalid"}
	// Never return a PEM block or load the private key for display.
	data := []byte(h.CertFilePath)
	if !strings.Contains(h.CertFilePath, "-----BEGIN") {
		info, err := os.Stat(h.CertFilePath)
		if err != nil || !info.Mode().IsRegular() || info.Size() > 2<<20 {
			return st
		}
		f, err := os.Open(h.CertFilePath)
		if err != nil {
			return st
		}
		defer f.Close()
		data, err = io.ReadAll(io.LimitReader(f, 2<<20))
		if err != nil {
			return st
		}
	}
	for len(data) > 0 {
		block, rest := pem.Decode(data)
		if block == nil {
			break
		}
		data = rest
		if block.Type != "CERTIFICATE" {
			continue
		}
		leaf, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			return st
		}
		st.expiry(leaf, now)
		if !now.Before(leaf.NotAfter) {
			st.State = "expired"
		} else if !now.Before(leaf.NotBefore) {
			st.State = "manual"
		}
		break
	}
	return st
}
