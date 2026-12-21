package proxy

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"ehang.io/nps/lib/file"
	"golang.org/x/crypto/acme"
	"golang.org/x/crypto/acme/autocert"
)

// Each order carries the DNS name and requested key type. A host
// can be stopped or edited during validation, even between two polls.
type orderHostKey struct{}
type autoSSLTransport struct{ next http.RoundTripper }

func (t autoSSLTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	order, _ := r.Context().Value(orderHostKey{}).(autoSSLOrder)
	if err := order.check(); err != nil {
		if r.Body != nil {
			r.Body.Close()
		}
		return nil, err
	}
	return t.next.RoundTrip(r)
}

func (s *autoSSLStore) acmeClient(ctx context.Context) (*acme.Client, error) {
	s.clientMu.Lock()
	defer s.clientMu.Unlock()
	if s.client != nil {
		return s.client, nil
	}
	key, err := loadACMEAccount(ctx, s.cache)
	if err != nil {
		return nil, err
	}
	c := &acme.Client{
		Key: key, DirectoryURL: s.directoryURL, UserAgent: "nps",
		HTTPClient: &http.Client{Transport: autoSSLTransport{s.transport}},
		// The domain scheduler owns retry policy. Only allow a fresh nonce
		// retry within one action, never a hidden loop of order submissions.
		RetryBackoff: func(n int, _ *http.Request, resp *http.Response) time.Duration {
			if n == 1 && resp.StatusCode == http.StatusBadRequest {
				return time.Second
			}
			return 0
		},
	}
	if _, err := c.Register(ctx, &acme.Account{}, acme.AcceptTOS); err != nil && !errors.Is(err, acme.ErrAccountAlreadyExists) {
		return nil, err
	}
	s.client = c
	return c, nil
}

func loadACMEAccount(ctx context.Context, cache autocert.Cache) (*ecdsa.PrivateKey, error) {
	const key = "acme_account+key"
	data, err := cache.Get(ctx, key)
	if err == nil {
		block, _ := pem.Decode(data)
		if block == nil {
			return nil, errors.New("invalid ACME account key")
		}
		return x509.ParseECPrivateKey(block.Bytes)
	}
	if !errors.Is(err, autocert.ErrCacheMiss) {
		return nil, err
	}
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	der, err := x509.MarshalECPrivateKey(priv)
	if err != nil {
		return nil, err
	}
	data = pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: der})
	if err := cache.Put(ctx, key, data); err != nil {
		return nil, err
	}
	return priv, nil
}

func generateCertificateKey(keyType string) (crypto.Signer, error) {
	switch keyType {
	case file.AutoSSLKeyRSA2048:
		return rsa.GenerateKey(rand.Reader, 2048)
	case file.AutoSSLKeyRSA3072:
		return rsa.GenerateKey(rand.Reader, 3072)
	case file.AutoSSLKeyRSA4096:
		return rsa.GenerateKey(rand.Reader, 4096)
	case file.AutoSSLKeyECDSA256:
		return ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	case file.AutoSSLKeyECDSA384:
		return ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	default:
		return nil, errors.New("unsupported automatic SSL key type")
	}
}

// Use the ACME client directly: autocert.Manager owns independent renewal
// timers, which cannot be paused or reliably counted by the management UI.
func (s *autoSSLStore) obtain(ctx context.Context, request autoSSLOrder, publish func(*tls.Certificate)) ([]byte, error) {
	if err := request.check(); err != nil {
		return nil, err
	}
	name := request.name
	ctx = context.WithValue(ctx, orderHostKey{}, request)
	client, err := s.acmeClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("ACME account: %w", err)
	}
	order, err := client.AuthorizeOrder(ctx, acme.DomainIDs(name))
	if err != nil {
		return nil, fmt.Errorf("ACME order: %w", err)
	}
	if order.Status == acme.StatusPending {
		for _, u := range order.AuthzURLs {
			if err := validateAuthorization(ctx, client, u, name, publish); err != nil {
				return nil, fmt.Errorf("TLS-ALPN-01: %w", err)
			}
		}
		order, err = client.WaitOrder(ctx, order.URI)
		if err != nil {
			return nil, err
		}
	}
	if order.Status != acme.StatusReady || order.FinalizeURL == "" {
		return nil, fmt.Errorf("unexpected ACME order status %q", order.Status)
	}
	key, err := generateCertificateKey(request.keyType)
	if err != nil {
		return nil, err
	}
	csr, err := x509.CreateCertificateRequest(rand.Reader, &x509.CertificateRequest{DNSNames: []string{name}}, key)
	if err != nil {
		return nil, err
	}
	chain, _, err := client.CreateOrderCert(ctx, order.FinalizeURL, csr, true)
	if err != nil {
		return nil, fmt.Errorf("ACME finalize: %w", err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return nil, err
	}
	// Commit the key and its complete chain together in one DirCache write.
	data := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})
	for _, cert := range chain {
		data = append(data, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert})...)
	}
	return data, nil
}

func validateAuthorization(ctx context.Context, c *acme.Client, u, name string, publish func(*tls.Certificate)) error {
	auth, err := c.GetAuthorization(ctx, u)
	if err != nil {
		return err
	}
	if auth.Identifier.Type != "dns" || !strings.EqualFold(auth.Identifier.Value, name) {
		return errors.New("unexpected ACME authorization identifier")
	}
	if auth.Status == acme.StatusValid {
		return nil
	}
	if auth.Status != acme.StatusPending {
		return fmt.Errorf("authorization status: %s", auth.Status)
	}
	for _, challenge := range auth.Challenges {
		if challenge.Type != "tls-alpn-01" {
			continue
		}
		token, err := c.TLSALPN01ChallengeCert(challenge.Token, name)
		if err != nil {
			return err
		}
		publish(&token)
		defer publish(nil)
		if _, err := c.Accept(ctx, challenge); err != nil {
			return err
		}
		_, err = c.WaitAuthorization(ctx, auth.URI)
		return err
	}
	return errors.New("issuer did not offer TLS-ALPN-01")
}

func parseAutoSSLCertificate(data []byte, name string) (*tls.Certificate, error) {
	cert, err := tls.X509KeyPair(data, data)
	if err != nil {
		return nil, err
	}
	if cert.Leaf == nil {
		cert.Leaf, err = x509.ParseCertificate(cert.Certificate[0])
		if err != nil {
			return nil, err
		}
	}
	if err := cert.Leaf.VerifyHostname(name); err != nil {
		return nil, err
	}
	return &cert, nil
}
