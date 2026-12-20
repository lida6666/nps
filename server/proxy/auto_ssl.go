package proxy

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"ehang.io/nps/lib/file"
	"github.com/astaxie/beego/logs"
	"golang.org/x/crypto/acme"
	"golang.org/x/crypto/acme/autocert"
)

const autoSSLFailureLimit = 3

// The HTTPS listener owns the store. The Web controller only reads public
// status or queues a retry for a host it has already authorized.
var activeAutoSSL atomic.Pointer[autoSSLStore]

func canAutoSSL(h *file.Host, name string) bool {
	return h.AutoSSL && !h.IsClose && !h.NoStore && (h.Scheme == "https" || h.Scheme == "all") &&
		file.ValidAutoSSLHost(name) && strings.EqualFold(h.Host, name)
}

func autoSSLHostPolicy(name string) error {
	h, err := file.GetDb().GetInfoByHost(name, buildHttpsRequest(name))
	if err == nil && canAutoSSL(h, name) {
		return nil
	}
	return fmt.Errorf("automatic TLS is not enabled for %q", name)
}

type autoSSLStore struct {
	ctx     context.Context
	close   context.CancelFunc
	cache   autocert.Cache
	domains sync.Map // normalized DNS name => *autoSSLDomain
	issue   func(context.Context, string, bool, func(*tls.Certificate)) ([]byte, error)

	clientMu     sync.Mutex
	client       *acme.Client
	directoryURL string
	transport    http.RoundTripper
}

type autoSSLDomain struct {
	load      sync.Once
	mu        sync.Mutex
	cert      *tls.Certificate
	rsaCert   *tls.Certificate
	challenge *tls.Certificate
	done      chan struct{}
	history   certHistory
}

// Persist only completed attempts. Neither keys nor validation tokens are in
// the status document. One order counts once regardless of concurrent clients.
type certHistory struct {
	Failures    int
	LastError   string
	LastAttempt int64
	NextRetry   int64
	RetryAfter  int64
	RetryRSA    bool `json:",omitempty"`
}

func newAutoSSLStore(dir string) *autoSSLStore {
	ctx, cancel := context.WithCancel(context.Background())
	s := &autoSSLStore{
		ctx: ctx, close: cancel, cache: autocert.DirCache(dir),
		directoryURL: acme.LetsEncryptURL, transport: http.DefaultTransport,
	}
	s.issue = s.obtain
	return s
}

func (s *autoSSLStore) domain(name string) *autoSSLDomain {
	v, _ := s.domains.LoadOrStore(name, new(autoSSLDomain))
	d := v.(*autoSSLDomain)
	d.load.Do(func() {
		data, err := s.cache.Get(s.ctx, name+"+status")
		if err == nil {
			err = json.Unmarshal(data, &d.history)
		}
		if err != nil && !errors.Is(err, autocert.ErrCacheMiss) {
			d.history = certHistory{Failures: autoSSLFailureLimit, LastError: "cannot load automatic certificate status"}
		}
		load := func(key string) *tls.Certificate {
			data, err := s.cache.Get(s.ctx, key)
			if err == nil {
				var cert *tls.Certificate
				cert, err = parseAutoSSLCertificate(data, name)
				if err == nil {
					return cert
				}
			}
			if !errors.Is(err, autocert.ErrCacheMiss) && d.history.LastError == "" {
				d.history.LastError = "cannot load cached certificate"
			}
			return nil
		}
		// autocert can have two independent, valid certificates for one name.
		d.cert = load(name)
		d.rsaCert = load(name + "+rsa")
	})
	return d
}

func certificateValid(cert *tls.Certificate, now time.Time) bool {
	return cert != nil && !now.Before(cert.Leaf.NotBefore) && now.Before(cert.Leaf.NotAfter)
}

func (d *autoSSLDomain) valid(now time.Time) bool {
	return certificateValid(d.cert, now) || certificateValid(d.rsaCert, now)
}

func certificateDue(cert *tls.Certificate, now time.Time) bool {
	if !certificateValid(cert, now) {
		return true
	}
	leaf := cert.Leaf
	window := min(leaf.NotAfter.Sub(leaf.NotBefore)/3, 30*24*time.Hour)
	return !now.Before(leaf.NotAfter.Add(-window))
}

// Renew one certificate at a time. Both keys share the domain's order lock,
// backoff and pause. A failed RSA order must retry the same key type.
func (d *autoSSLDomain) renewalTarget(now time.Time) (*tls.Certificate, bool) {
	if d.history.RetryRSA {
		return d.rsaCert, true
	}
	if d.rsaCert != nil && (d.cert == nil || (d.history.Failures == 0 &&
		certificateDue(d.rsaCert, now) && (!certificateDue(d.cert, now) ||
		d.rsaCert.Leaf.NotAfter.Before(d.cert.Leaf.NotAfter)))) {
		return d.rsaCert, true
	}
	return d.cert, false
}

func (d *autoSSLDomain) compatible(hello *tls.ClientHelloInfo, now time.Time) *tls.Certificate {
	for _, cert := range []*tls.Certificate{d.cert, d.rsaCert} {
		if certificateValid(cert, now) && (len(hello.SupportedVersions) == 0 || hello.SupportsCertificate(cert) == nil) {
			return cert
		}
	}
	return nil
}

// An explicit RSA-only client may need its own certificate on the first
// connection. Never create a second order just because RSA is supported.
func rsaOnly(hello *tls.ClientHelloInfo) bool {
	var rsaSuite, ecSuite, tls13, rsaSig, ecSig bool
	for _, cs := range hello.CipherSuites {
		switch cs {
		case tls.TLS_AES_128_GCM_SHA256, tls.TLS_AES_256_GCM_SHA384, tls.TLS_CHACHA20_POLY1305_SHA256:
			tls13 = true
		default:
			name := tls.CipherSuiteName(cs)
			rsaSuite = rsaSuite || strings.HasPrefix(name, "TLS_ECDHE_RSA_")
			ecSuite = ecSuite || strings.HasPrefix(name, "TLS_ECDHE_ECDSA_")
		}
	}
	for _, sig := range hello.SignatureSchemes {
		switch sig {
		case tls.PSSWithSHA256, tls.PSSWithSHA384, tls.PSSWithSHA512, tls.PKCS1WithSHA256, tls.PKCS1WithSHA384, tls.PKCS1WithSHA512:
			rsaSig = true
		case tls.ECDSAWithP256AndSHA256:
			ecSig = true
		}
	}
	return (rsaSuite && !ecSuite && !tls13) || ((rsaSuite || tls13) && rsaSig && !ecSig)
}

// One maintenance loop handles retries and renewals, including after restart.
// An unvisited host with no previous attempts is left alone until first use.
func (s *autoSSLStore) maintain() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		s.scan()
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (s *autoSSLStore) scan() {
	active := make(map[string]bool)
	file.GetDb().JsonDb.Hosts.Range(func(_, v any) bool {
		h := v.(*file.Host)
		name := strings.ToLower(h.Host)
		if !active[name] && canAutoSSL(h, name) {
			active[name] = true
			d := s.domain(name)
			d.mu.Lock()
			if d.cert != nil || d.rsaCert != nil || d.history.Failures > 0 {
				d.start(s, name, false)
			}
			d.mu.Unlock()
		}
		return s.ctx.Err() == nil
	})
	s.domains.Range(func(k, v any) bool {
		if !active[k.(string)] && autoSSLHostPolicy(k.(string)) != nil {
			d := v.(*autoSSLDomain)
			d.mu.Lock()
			if d.done == nil {
				s.domains.CompareAndDelete(k, v)
			}
			d.mu.Unlock()
		}
		return true
	})
}

func (s *autoSSLStore) getCertificate(hello *tls.ClientHelloInfo) (*tls.Certificate, error) {
	name := strings.ToLower(hello.ServerName)
	if err := autoSSLHostPolicy(name); err != nil {
		return nil, err
	}
	d := s.domain(name)
	d.mu.Lock()
	defer d.mu.Unlock()
	if len(hello.SupportedProtos) == 1 && hello.SupportedProtos[0] == acme.ALPNProto {
		if d.challenge == nil {
			return nil, errors.New("no pending TLS-ALPN-01 challenge")
		}
		return d.challenge, nil
	}
	cert := d.compatible(hello, time.Now())
	if cert == nil && d.done == nil && d.rsaCert == nil && d.history.Failures == 0 && rsaOnly(hello) {
		d.history.RetryRSA = true
	}
	d.start(s, name, false)
	// Renewals, including paused renewals, never displace a usable certificate.
	if cert != nil {
		return cert, nil
	}
	if done := d.done; done != nil {
		d.mu.Unlock()
		ctx := hello.Context()
		if ctx == nil {
			ctx = s.ctx
		}
		select {
		case <-done:
		case <-s.ctx.Done():
		case <-ctx.Done():
		}
		d.mu.Lock()
	}
	cert = d.compatible(hello, time.Now())
	if cert == nil {
		return nil, errors.New("automatic certificate unavailable, see host certificate status")
	}
	if err := autoSSLHostPolicy(name); err != nil {
		return nil, err
	}
	return cert, nil
}

// Caller holds d.mu. Only a manual request may bypass the automatic backoff
// or failure limit. An issuer's Retry-After always takes precedence.
func (d *autoSSLDomain) canStart(now time.Time, manual bool) bool {
	h := d.history
	target, _ := d.renewalTarget(now)
	return d.done == nil && certificateDue(target, now) && now.Unix() >= h.RetryAfter &&
		(manual || (h.Failures < autoSSLFailureLimit && now.Unix() >= h.NextRetry))
}

func (d *autoSSLDomain) start(s *autoSSLStore, name string, manual bool) bool {
	now := time.Now()
	if s.ctx.Err() != nil || !d.canStart(now, manual) {
		return false
	}
	d.done = make(chan struct{})
	d.history.LastAttempt = now.Unix()
	_, useRSA := d.renewalTarget(now)
	go d.run(s, name, manual, useRSA)
	return true
}

func (d *autoSSLDomain) run(s *autoSSLStore, name string, manual, useRSA bool) {
	ctx, cancel := context.WithTimeout(s.ctx, 3*time.Minute)
	defer cancel()
	publish := func(challenge *tls.Certificate) {
		d.mu.Lock()
		d.challenge = challenge
		d.mu.Unlock()
	}
	var data []byte
	var cert *tls.Certificate
	err := autoSSLHostPolicy(name)
	if err == nil {
		data, err = s.issue(ctx, name, useRSA, publish)
	}
	if err == nil {
		cert, err = parseAutoSSLCertificate(data, name)
		if err == nil && (time.Now().Before(cert.Leaf.NotBefore) || !time.Now().Before(cert.Leaf.NotAfter)) {
			err = errors.New("issued certificate is outside its validity period")
		}
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	defer func() {
		d.challenge = nil
		close(d.done)
		d.done = nil
	}()
	if s.ctx.Err() != nil || autoSSLHostPolicy(name) != nil {
		return
	}
	if err == nil {
		key := name
		if useRSA {
			key += "+rsa"
		}
		err = s.cache.Put(s.ctx, key, data)
	}
	if err == nil {
		if useRSA {
			d.rsaCert = cert
		} else {
			d.cert = cert
		}
		d.history = certHistory{LastAttempt: d.history.LastAttempt}
		logs.Info("AutoSSL %s: certificate valid until %s", name, cert.Leaf.NotAfter.UTC().Format(time.RFC3339))
	} else {
		d.history.RetryRSA = useRSA
		d.history.recordFailure(err, time.Now(), manual)
		logs.Warn("AutoSSL %s: attempt %d: %v", name, d.history.Failures, err)
	}
	status, _ := json.Marshal(d.history)
	if e := s.cache.Put(s.ctx, name+"+status", status); e != nil {
		d.history.LastError = strings.TrimSpace(d.history.LastError + " (cannot save certificate status)")
		logs.Error("AutoSSL %s: saving status: %v", name, e)
	}
}

func (h *certHistory) recordFailure(err error, now time.Time, manual bool) {
	h.Failures++
	h.LastError = publicCertError(err)
	h.NextRetry, h.RetryAfter = 0, 0
	if manual {
		h.RetryAfter = now.Add(time.Minute).Unix()
	}
	var problem *acme.Error
	if errors.As(err, &problem) {
		// A gateway can supply Retry-After without the ACME rateLimited type.
		// Both delay-seconds and HTTP-date apply to manual requests as well.
		value := strings.TrimSpace(problem.Header.Get("Retry-After"))
		var until int64
		if seconds, err := strconv.ParseUint(value, 10, 32); err == nil {
			until = now.Unix() + int64(seconds)
		} else if at, err := http.ParseTime(value); err == nil {
			until = at.Unix()
		}
		if _, limited := acme.RateLimit(problem); until <= now.Unix() && (limited || problem.StatusCode == http.StatusTooManyRequests) {
			until = now.Add(time.Hour).Unix()
		}
		h.RetryAfter = max(h.RetryAfter, until)
	}
	if h.Failures < autoSSLFailureLimit {
		delay := 5 * time.Minute
		if h.Failures > 1 {
			delay = 30 * time.Minute
		}
		h.NextRetry = max(h.RetryAfter, now.Add(delay).Unix())
	}
}
