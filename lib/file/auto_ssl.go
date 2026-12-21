package file

import (
	"errors"
	"strings"

	"golang.org/x/net/idna"
)

// Key types describe the certificate key, independently of the ACME account.
const (
	AutoSSLKeyRSA2048  = "rsa2048"
	AutoSSLKeyRSA3072  = "rsa3072"
	AutoSSLKeyRSA4096  = "rsa4096"
	AutoSSLKeyECDSA256 = "ecdsa256"
	AutoSSLKeyECDSA384 = "ecdsa384"
)

// NormalizeAutoSSLKeyType also handles old hosts saved without a key type.
// Leave unknown values intact so validation can reject them.
func NormalizeAutoSSLKeyType(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	if value == "" {
		return AutoSSLKeyRSA2048
	}
	return value
}

func ValidAutoSSLKeyType(value string) bool {
	switch value {
	case AutoSSLKeyRSA2048, AutoSSLKeyRSA3072, AutoSSLKeyRSA4096, AutoSSLKeyECDSA256, AutoSSLKeyECDSA384:
		return true
	}
	return false
}

// ValidAutoSSLHost accepts a single DNS hostname in ASCII (including Punycode).
// Never derive an ACME order from a wildcard, IP address or arbitrary SNI.
func ValidAutoSSLHost(name string) bool {
	dot := strings.LastIndexByte(name, '.')
	if dot <= 0 || len(name) > 253 || strings.Trim(name[dot+1:], "0123456789") == "" {
		return false
	}
	for i := 0; i < len(name); i++ {
		if name[i] >= 128 {
			return false
		}
	}
	name = strings.ToLower(name)
	ascii, err := idna.Registration.ToASCII(name)
	return err == nil && ascii == name
}

func (h *Host) validateAutoSSL() error {
	if !h.AutoSSL {
		h.AutoSSLKeyType = ""
		return nil
	}
	if h.NoStore {
		return errors.New("automatic SSL is not available for temporary hosts")
	}
	if h.Scheme != "https" && h.Scheme != "all" {
		return errors.New("automatic SSL requires HTTPS or all")
	}
	if !ValidAutoSSLHost(h.Host) {
		return errors.New("automatic SSL requires a valid domain name without wildcards")
	}
	h.AutoSSLKeyType = NormalizeAutoSSLKeyType(h.AutoSSLKeyType)
	if !ValidAutoSSLKeyType(h.AutoSSLKeyType) {
		return errors.New("unsupported automatic SSL key type")
	}
	h.Host = strings.ToLower(h.Host)
	h.CertFilePath, h.KeyFilePath = "", ""
	return nil
}
