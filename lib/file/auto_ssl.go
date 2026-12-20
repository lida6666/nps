package file

import (
	"errors"
	"strings"

	"golang.org/x/net/idna"
)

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
	h.Host = strings.ToLower(h.Host)
	h.CertFilePath, h.KeyFilePath = "", ""
	return nil
}
