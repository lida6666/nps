package proxy

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"math/big"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"ehang.io/nps/lib/file"
	"golang.org/x/crypto/acme"
)

func testAutoSSLPEM(t *testing.T, name string, expiry time.Time) []byte {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1), DNSNames: []string{name},
		NotBefore: time.Now().Add(-24 * time.Hour), NotAfter: expiry,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	return append(pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: raw}),
		pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})...)
}

func testAutoSSLDomain(t *testing.T, name string) (*file.Host, string) {
	t.Helper()
	h := &file.Host{Id: 83100, Host: name, Scheme: "all", AutoSSL: true}
	db := file.GetDb()
	db.JsonDb.Hosts.Store(h.Id, h)
	previous := activeAutoSSL.Load()
	t.Cleanup(func() {
		if s := activeAutoSSL.Swap(previous); s != nil && s != previous {
			s.close()
		}
		db.JsonDb.Hosts.Delete(h.Id)
	})
	return h, t.TempDir()
}

func waitAutoSSL(t *testing.T, d *autoSSLDomain) {
	t.Helper()
	d.mu.Lock()
	done := d.done
	d.mu.Unlock()
	if done != nil {
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatal("certificate job did not finish")
		}
	}
}

func testRSAKeyPair(t *testing.T, name string, expiry time.Time) []byte {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(2), DNSNames: []string{name},
		NotBefore: time.Now().Add(-24 * time.Hour), NotAfter: expiry}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return append(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)}),
		pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})...)
}

func TestAutoSSLKeyGeneration(t *testing.T) {
	for _, want := range []string{"rsa2048", "rsa3072", "rsa4096", "ecdsa256", "ecdsa384"} {
		t.Run(want, func(t *testing.T) {
			key, err := generateCertificateKey(want)
			if err != nil {
				t.Fatal(err)
			}
			csr, err := x509.CreateCertificateRequest(rand.Reader, &x509.CertificateRequest{DNSNames: []string{"key.example.org"}}, key)
			if err != nil {
				t.Fatal(err)
			}
			req, err := x509.ParseCertificateRequest(csr)
			if err != nil || req.CheckSignature() != nil {
				t.Fatal("invalid CSR")
			}
			if got := certificateKeyType(&x509.Certificate{PublicKey: req.PublicKey}); got != want {
				t.Fatalf("CSR uses %s, want %s", got, want)
			}
		})
	}
	if _, err := generateCertificateKey("bogus"); err == nil {
		t.Fatal("unsupported key type silently accepted")
	}
}

func TestAutoSSLKeySizeRenewalWindow(t *testing.T) {
	now := time.Now()
	h, dir := testAutoSSLDomain(t, "resize.example.org")
	h.AutoSSLKeyType = "rsa3072"
	s := newAutoSSLStore(dir)
	activeAutoSSL.Store(s)
	for name, data := range map[string][]byte{
		h.Host:          testAutoSSLPEM(t, h.Host, now.Add(30*24*time.Hour)),
		h.Host + "+rsa": testRSAKeyPair(t, h.Host, now.Add(2*time.Hour)),
	} {
		if err := s.cache.Put(t.Context(), name, data); err != nil {
			t.Fatal(err)
		}
	}
	var calls atomic.Int32
	s.issue = func(_ context.Context, order autoSSLOrder, _ func(*tls.Certificate)) ([]byte, error) {
		if order.keyType != "rsa3072" {
			t.Errorf("unexpected size for renewal %s", order.keyType)
		}
		calls.Add(1)
		return nil, errors.New("test renewal")
	}
	s.scan()
	d := s.domain(h.Host)
	waitAutoSSL(t, d)
	if calls.Load() != 1 || !HostCertificateStatus(h).KeyChangePending {
		t.Fatal("long-lived ECDSA fallback delayed the RSA renewal")
	}
}

func TestAutoSSLChangeKey(t *testing.T) {
	h, dir := testAutoSSLDomain(t, "change.example.org")
	s := newAutoSSLStore(dir)
	activeAutoSSL.Store(s)
	now := time.Now()
	ec := testAutoSSLPEM(t, h.Host, now.Add(40*24*time.Hour))
	if err := s.cache.Put(t.Context(), h.Host, ec); err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int32
	rsaData := testRSAKeyPair(t, h.Host, now.Add(80*24*time.Hour))
	s.issue = func(_ context.Context, order autoSSLOrder, _ func(*tls.Certificate)) ([]byte, error) {
		if order.keyType != "rsa2048" {
			t.Errorf("unexpected key type %s", order.keyType)
		}
		calls.Add(1)
		return rsaData, nil
	}

	// Old hosts may only have a valid EC certificate and no configured type.
	hello := &tls.ClientHelloInfo{ServerName: h.Host}
	s.scan()
	cert, err := s.getCertificate(hello)
	if err != nil || cert.Leaf.PublicKeyAlgorithm != x509.ECDSA {
		t.Fatalf("did not retain previous certificate: %v", err)
	}
	waitAutoSSL(t, s.domain(h.Host))
	st := HostCertificateStatus(h)
	if st.State != "valid" || st.AutoSSLKeyType != "rsa2048" || !st.KeyChangePending ||
		!st.CanRetry || st.Certificates[0].KeyType != "ecdsa256" || calls.Load() != 0 {
		t.Fatalf("upgrade triggered a new order or misreported cache: %+v", st)
	}
	if err := RetryHostCertificate(h); err != nil {
		t.Fatal(err)
	}
	waitAutoSSL(t, s.domain(h.Host))
	cert, err = s.getCertificate(hello)
	if err != nil || certificateKeyType(cert.Leaf) != "rsa2048" || calls.Load() != 1 {
		t.Fatalf("did not prefer requested RSA key: %v", err)
	}
	if st = HostCertificateStatus(h); st.KeyChangePending || st.CanRetry || len(st.Certificates) != 2 {
		t.Fatalf("unnecessary second order: %+v", st)
	}
	if err := RetryHostCertificate(h); err == nil {
		t.Fatal("allowed reissuing the same fresh certificate")
	}
	// Same algorithm with a different size also requires a new certificate.
	next := h.WithClosed(false)
	next.AutoSSLKeyType = "rsa3072"
	file.GetDb().JsonDb.Hosts.Store(next.Id, next)
	if st = HostCertificateStatus(next); !st.CanRetry || !st.KeyChangePending {
		t.Fatalf("overlooked a change in RSA key size: %+v", st)
	}
	// The old order must fail closed even if an issuer supplies mismatched data.
	s.issue = func(_ context.Context, order autoSSLOrder, _ func(*tls.Certificate)) ([]byte, error) {
		if order.keyType != "rsa3072" {
			t.Error("incorrect requested size")
		}
		return rsaData, nil
	}
	if err := RetryHostCertificate(next); err != nil {
		t.Fatal(err)
	}
	waitAutoSSL(t, s.domain(h.Host))
	if st = HostCertificateStatus(next); st.Failures != 1 || !st.KeyChangePending || st.State != "backoff" {
		t.Fatalf("installed a certificate of the wrong size: %+v", st)
	}
	if cert, err = s.getCertificate(hello); err != nil || certificateKeyType(cert.Leaf) != "rsa2048" {
		t.Fatal("lost valid fallback after a failed replacement")
	}
}

func TestAutoSSLOrderChangedDuringIssuance(t *testing.T) {
	h, dir := testAutoSSLDomain(t, "stale.example.org")
	h.AutoSSLKeyType = "ecdsa256"
	s := newAutoSSLStore(dir)
	activeAutoSSL.Store(s)
	data := testAutoSSLPEM(t, h.Host, time.Now().Add(72*time.Hour))
	next := h.WithClosed(false)
	next.AutoSSLKeyType = "ecdsa384"
	s.issue = func(_ context.Context, order autoSSLOrder, _ func(*tls.Certificate)) ([]byte, error) {
		if order.keyType != "ecdsa256" {
			t.Errorf("order uses %s", order.keyType)
		}
		file.GetDb().JsonDb.Hosts.Store(h.Id, next)
		return data, nil
	}
	if err := RetryHostCertificate(h); err != nil {
		t.Fatal(err)
	}
	waitAutoSSL(t, s.domain(h.Host))
	if st := HostCertificateStatus(next); st.State != "pending" || st.Failures != 0 || st.ExpiresAt != 0 {
		t.Fatalf("installed or counted a stale order: %+v", st)
	}
	if _, err := s.cache.Get(t.Context(), h.Host); err == nil {
		t.Fatal("persisted a stale certificate")
	}
	if err := RetryHostCertificate(h); err == nil {
		t.Fatal("accepted a stale host configuration")
	}
}

func TestAutoSSLDualCacheAndRenewal(t *testing.T) {
	h, dir := testAutoSSLDomain(t, "dual.example.org")
	s := newAutoSSLStore(dir)
	activeAutoSSL.Store(s)
	now := time.Now()
	ecData := testAutoSSLPEM(t, h.Host, now.Add(30*24*time.Hour))
	rsaData := testRSAKeyPair(t, h.Host, now.Add(2*time.Hour))
	for name, data := range map[string][]byte{h.Host: ecData, h.Host + "+rsa": rsaData} {
		if err := s.cache.Put(t.Context(), name, data); err != nil {
			t.Fatal(err)
		}
	}
	st := HostCertificateStatus(h)
	if st.DaysLeft != 1 || len(st.Certificates) != 2 || st.Certificates[0].Algorithm != "ECDSA" ||
		st.Certificates[1].Algorithm != "RSA" || st.Certificates[0].DaysLeft != 30 {
		t.Fatalf("incorrect certificate expiry: %+v", st)
	}
	hello := func(suite uint16) *tls.ClientHelloInfo {
		return &tls.ClientHelloInfo{ServerName: h.Host, SupportedVersions: []uint16{tls.VersionTLS12},
			CipherSuites: []uint16{suite}, SupportedCurves: []tls.CurveID{tls.CurveP256}, SupportedPoints: []uint8{0},
			SignatureSchemes: []tls.SignatureScheme{tls.ECDSAWithP256AndSHA256, tls.PSSWithSHA256}}
	}
	ecHello := hello(tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256)
	rsaHello := hello(tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256)
	var orders atomic.Int32
	s.issue = func(_ context.Context, order autoSSLOrder, _ func(*tls.Certificate)) ([]byte, error) {
		if order.keyType != file.AutoSSLKeyRSA2048 {
			t.Error("attempted to replace fresh ECDSA certificate")
		}
		orders.Add(1)
		return nil, errors.New("RSA renewal test")
	}
	for _, tc := range []struct {
		hello *tls.ClientHelloInfo
		alg   x509.PublicKeyAlgorithm
	}{
		{ecHello, x509.ECDSA}, {rsaHello, x509.RSA},
	} {
		c, err := s.getCertificate(tc.hello)
		if err != nil || c.Leaf.PublicKeyAlgorithm != tc.alg {
			t.Fatalf("select %s: %v", tc.alg, err)
		}
	}
	waitAutoSSL(t, s.domain(h.Host))
	if st = HostCertificateStatus(h); st.Failures != 1 || orders.Load() != 1 || !st.CanRetry {
		t.Fatalf("wrong order state: %+v", st)
	}
	s.close()
	s = newAutoSSLStore(dir)
	activeAutoSSL.Store(s)
	freshRSA := testRSAKeyPair(t, h.Host, now.Add(60*24*time.Hour))
	s.issue = func(_ context.Context, order autoSSLOrder, _ func(*tls.Certificate)) ([]byte, error) {
		if order.keyType != file.AutoSSLKeyRSA2048 {
			t.Error("retry lost the RSA target")
		}
		return freshRSA, nil
	}
	if err := RetryHostCertificate(h); err != nil {
		t.Fatal(err)
	}
	waitAutoSSL(t, s.domain(h.Host))
	if st = HostCertificateStatus(h); st.DaysLeft != 30 || st.Failures != 0 || st.CanRetry || st.Certificates[1].DaysLeft != 60 {
		t.Fatalf("wrong RSA renewal state: %+v", st)
	}
	if got, err := s.cache.Get(t.Context(), h.Host); err != nil || !bytes.Equal(got, ecData) {
		t.Fatal("overwrote ECDSA key")
	}
	if got, err := s.cache.Get(t.Context(), h.Host+"+rsa"); err != nil || !bytes.Equal(got, freshRSA) {
		t.Fatal("missing renewed RSA key")
	}
}

func TestAutoSSLRSAFirstHandshake(t *testing.T) {
	h, dir := testAutoSSLDomain(t, "rsa-first.example.org")
	s := newAutoSSLStore(dir)
	activeAutoSSL.Store(s)
	data := testRSAKeyPair(t, h.Host, time.Now().Add(90*24*time.Hour))
	var calls atomic.Int32
	s.issue = func(_ context.Context, order autoSSLOrder, _ func(*tls.Certificate)) ([]byte, error) {
		if order.keyType != file.AutoSSLKeyRSA2048 {
			t.Error("missing requested RSA certificate")
		}
		calls.Add(1)
		return data, nil
	}
	hello := &tls.ClientHelloInfo{ServerName: h.Host, SupportedVersions: []uint16{tls.VersionTLS12}, SupportedCurves: []tls.CurveID{tls.CurveP256},
		SupportedPoints: []uint8{0}, CipherSuites: []uint16{tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256}, SignatureSchemes: []tls.SignatureScheme{tls.PSSWithSHA256}}
	for i := 0; i < 2; i++ {
		c, err := s.getCertificate(hello)
		if err != nil || c.Leaf.PublicKeyAlgorithm != x509.RSA {
			t.Fatalf("RSA-only handshake: %v", err)
		}
		s.scan()
	}
	if calls.Load() != 1 || HostCertificateStatus(h).CanRetry {
		t.Fatal("unnecessary second order")
	}
}

func TestAutoSSLFailurePauseAndRetry(t *testing.T) {
	h, dir := testAutoSSLDomain(t, "retry.example.org")
	s := newAutoSSLStore(dir)
	activeAutoSSL.Store(s)
	var calls atomic.Int32
	fail := func(context.Context, autoSSLOrder, func(*tls.Certificate)) ([]byte, error) {
		calls.Add(1)
		return nil, errors.New("validation\nfailed")
	}
	s.issue = fail
	hello := &tls.ClientHelloInfo{ServerName: h.Host}
	d := s.domain(h.Host)
	s.scan()
	if st := HostCertificateStatus(h); st.State != "pending" || !st.CanRetry || calls.Load() != 0 {
		t.Fatalf("status lookup requested a certificate: %+v", st)
	}
	for i := 1; i <= autoSSLFailureLimit; i++ {
		d.mu.Lock()
		d.history.NextRetry = 0 // advance past the automatic backoff
		d.mu.Unlock()
		if i == 1 {
			if _, err := s.getCertificate(hello); err == nil {
				t.Fatal("successful handshake on failed order")
			}
		} else {
			s.scan()
			waitAutoSSL(t, d)
		}
		st := HostCertificateStatus(h)
		if st.Failures != i || st.LastError != "validation failed" || st.LastAttempt == 0 || !st.CanRetry {
			t.Fatalf("attempt %d: %+v", i, st)
		}
		if i < autoSSLFailureLimit && (st.State != "backoff" || st.NextRetry <= st.LastAttempt) {
			t.Fatalf("missing backoff: %+v", st)
		}
		if i == autoSSLFailureLimit && (!st.Paused || st.State != "paused" || st.NextRetry != 0) {
			t.Fatalf("not paused: %+v", st)
		}
		s.scan()
		if _, err := s.getCertificate(hello); err == nil || int(calls.Load()) != i {
			t.Fatal("backoff bypassed by timer or TLS")
		}
	}
	s.close()
	s = newAutoSSLStore(dir)
	activeAutoSSL.Store(s)
	s.issue = fail
	s.scan()
	d = s.domain(h.Host)
	if st := HostCertificateStatus(h); !st.Paused || !st.CanRetry || st.LastError == "" || calls.Load() != 3 {
		t.Fatalf("pause did not survive restart: %+v", st)
	}
	if err := RetryHostCertificate(h); err != nil {
		t.Fatal(err)
	}
	waitAutoSSL(t, d)
	if st := HostCertificateStatus(h); !st.Paused || st.CanRetry || st.NextRetry != 0 || st.Failures != 4 {
		t.Fatalf("unsuccessful manual attempt resumed automatic orders: %+v", st)
	}
	if err := RetryHostCertificate(h); err == nil {
		t.Fatal("manual cooldown bypassed")
	}
	d.mu.Lock()
	d.history.RetryAfter = 0
	d.mu.Unlock()
	data := testRSAKeyPair(t, h.Host, time.Now().Add(48*time.Hour))
	started, release := make(chan struct{}), make(chan struct{})
	s.issue = func(ctx context.Context, _ autoSSLOrder, _ func(*tls.Certificate)) ([]byte, error) {
		calls.Add(1)
		close(started)
		select {
		case <-release:
			return data, nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	if err := RetryHostCertificate(h); err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("manual retry did not start")
	}
	if err := RetryHostCertificate(h); err == nil {
		t.Fatal("duplicate manual order")
	}
	s.scan()
	if st := HostCertificateStatus(h); st.State != "issuing" || st.CanRetry {
		t.Fatalf("job status: %+v", st)
	}
	close(release)
	waitAutoSSL(t, d)
	if st := HostCertificateStatus(h); st.State != "valid" || st.Paused || st.CanRetry || st.Failures != 0 ||
		st.LastError != "" || st.DaysLeft != 2 || st.NextRetry != 0 || calls.Load() != 5 {
		t.Fatalf("manual recovery failed: %+v", st)
	}
	if _, err := s.getCertificate(hello); err != nil {
		t.Fatal(err)
	}
	if err := RetryHostCertificate(h); err == nil {
		t.Fatal("fresh certificate reissued")
	}
	s.close()
	s = newAutoSSLStore(dir)
	activeAutoSSL.Store(s)
	if st := HostCertificateStatus(h); st.State != "valid" || st.DaysLeft != 2 || st.LastError != "" {
		t.Fatalf("recovery did not survive restart: %+v", st)
	}
}

func TestAutoSSLFailedRenewalKeepsCertificate(t *testing.T) {
	h, dir := testAutoSSLDomain(t, "renewal.example.org")
	s := newAutoSSLStore(dir)
	activeAutoSSL.Store(s)
	data := testAutoSSLPEM(t, h.Host, time.Now().Add(2*time.Hour))
	if err := s.cache.Put(t.Context(), h.Host, data); err != nil {
		t.Fatal(err)
	}
	d := s.domain(h.Host)
	d.history.Failures = autoSSLFailureLimit - 1
	var calls atomic.Int32
	s.issue = func(context.Context, autoSSLOrder, func(*tls.Certificate)) ([]byte, error) {
		calls.Add(1)
		return nil, errors.New("renewal failed")
	}
	hello := &tls.ClientHelloInfo{ServerName: h.Host}
	for i := 0; i < 2; i++ {
		if cert, err := s.getCertificate(hello); err != nil || cert == nil {
			t.Fatalf("usable certificate discarded: %v", err)
		}
		waitAutoSSL(t, d)
	}
	if st := HostCertificateStatus(h); !st.Paused || !st.CanRetry || st.DaysLeft != 1 || calls.Load() != 1 {
		t.Fatalf("paused renewal: %+v", st)
	}
	if st := HostCertificateStatus(h.WithClosed(true)); st.State != "stopped" || st.CanRetry {
		t.Fatalf("disabled: %+v", st)
	}
	if err := RetryHostCertificate(h.WithClosed(true)); err == nil {
		t.Fatal("stopped host allowed a retry")
	}
}

func TestAutoSSLBackoffAndRateLimit(t *testing.T) {
	now := time.Now()
	var history certHistory
	for _, delay := range []time.Duration{5 * time.Minute, 30 * time.Minute} {
		history.recordFailure(errors.New("retry"), now, false)
		if history.NextRetry != now.Add(delay).Unix() {
			t.Fatalf("wrong backoff %+v", history)
		}
	}
	limited := &acme.Error{StatusCode: http.StatusTooManyRequests, ProblemType: "urn:ietf:params:acme:error:rateLimited",
		Header: http.Header{"Retry-After": []string{"7200"}}}
	history.recordFailure(limited, now, false)
	d := &autoSSLDomain{history: history}
	if d.canStart(now.Add(time.Hour), file.AutoSSLKeyRSA2048, true) || !d.canStart(now.Add(3*time.Hour), file.AutoSSLKeyRSA2048, true) || d.canStart(now.Add(3*time.Hour), file.AutoSSLKeyRSA2048, false) {
		t.Fatalf("rate limit or pause bypassed: %+v", history)
	}
	for _, header := range []string{"7200", now.Add(2 * time.Hour).UTC().Format(http.TimeFormat)} {
		limited := &acme.Error{StatusCode: http.StatusTooManyRequests, Header: http.Header{"Retry-After": {header}}}
		var gateway certHistory
		gateway.recordFailure(limited, now, true)
		if gateway.RetryAfter != now.Add(2*time.Hour).Unix() || gateway.NextRetry != gateway.RetryAfter {
			t.Fatalf("ignored gateway Retry-After %q: %+v", header, gateway)
		}
	}
}

func TestAutoSSLManualStatus(t *testing.T) {
	now := time.Now().Truncate(time.Second)
	h := &file.Host{Host: "manual.example.org", Scheme: "https"}
	if st := HostCertificateStatus(h); st.State != "passthrough" {
		t.Fatal(st)
	}
	data := testAutoSSLPEM(t, h.Host, now.Add(25*time.Hour))
	_, cert := pem.Decode(data)
	h.CertFilePath = string(cert)
	h.KeyFilePath = "unused.key"
	if st := manualCertificateStatus(h, now); st.DaysLeft != 2 || st.State != "manual" || st.CanRetry {
		t.Fatal(st)
	}
	path := filepath.Join(t.TempDir(), "test.pem")
	if err := os.WriteFile(path, cert, 0600); err != nil {
		t.Fatal(err)
	}
	h.CertFilePath = path
	if st := manualCertificateStatus(h, now.Add(25*time.Hour)); st.State != "expired" || st.DaysLeft != 0 {
		t.Fatal(st)
	}
	h.CertFilePath = path + ".missing"
	if st := HostCertificateStatus(h); st.State != "invalid" || strings.Contains(st.LastError, path) {
		t.Fatal(st)
	}
}

// Concurrent TLS handshakes and the maintenance loop must share one failed
// attempt, even when a user opens the retry dialog at the same time.
func TestAutoSSLConcurrentHandshakes(t *testing.T) {
	h, dir := testAutoSSLDomain(t, "burst.example.org")
	s := newAutoSSLStore(dir)
	activeAutoSSL.Store(s)
	var attempts atomic.Int32
	started, unblock := make(chan struct{}, 1), make(chan struct{})
	s.issue = func(ctx context.Context, _ autoSSLOrder, _ func(*tls.Certificate)) ([]byte, error) {
		attempts.Add(1)
		select {
		case started <- struct{}{}:
		default:
		}
		select {
		case <-unblock:
			return nil, errors.New("local test failure")
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	const clients = 16
	results := make(chan error, clients)
	for i := 0; i < clients; i++ {
		go func() {
			_, err := s.getCertificate(&tls.ClientHelloInfo{ServerName: h.Host})
			results <- err
		}()
	}
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("no certificate job")
	}
	s.scan()
	if err := RetryHostCertificate(h); err == nil {
		t.Fatal("manual retry duplicated a running order")
	}
	close(unblock)
	for i := 0; i < clients; i++ {
		select {
		case err := <-results:
			if err == nil {
				t.Fatal("successful handshake on an unsuccessful order")
			}
		case <-time.After(5 * time.Second):
			t.Fatal("a TLS waiter did not return")
		}
	}
	if st := HostCertificateStatus(h); attempts.Load() != 1 || st.Failures != 1 || st.State != "backoff" {
		t.Fatalf("duplicate attempts: %d, status %+v", attempts.Load(), st)
	}
}

func TestAutoSSLStorageFailure(t *testing.T) {
	h, dir := testAutoSSLDomain(t, "storage.example.org")
	h.AutoSSLKeyType = file.AutoSSLKeyECDSA256
	s := newAutoSSLStore(dir)
	activeAutoSSL.Store(s)
	// A damaged history must not silently re-enable automatic issuance.
	if err := s.cache.Put(t.Context(), h.Host+"+status", []byte("{")); err != nil {
		t.Fatal(err)
	}
	if st := HostCertificateStatus(h); !st.Paused || !st.CanRetry || st.LastError == "" {
		t.Fatalf("damaged history: %+v", st)
	}
	// The cache cannot replace a directory with a PEM file. Keep this
	// failure local to the test and never expose the cache path over HTTP.
	if err := os.Mkdir(filepath.Join(dir, h.Host), 0700); err != nil {
		t.Fatal(err)
	}
	data := testAutoSSLPEM(t, h.Host, time.Now().Add(24*time.Hour))
	s.issue = func(context.Context, autoSSLOrder, func(*tls.Certificate)) ([]byte, error) { return data, nil }
	if err := RetryHostCertificate(h); err != nil {
		t.Fatal(err)
	}
	waitAutoSSL(t, s.domain(h.Host))
	if st := HostCertificateStatus(h); !st.Paused || st.LastError == "" || strings.Contains(st.LastError, dir) || st.ExpiresAt != 0 {
		t.Fatalf("misreported cache write: %+v", st)
	}
}
