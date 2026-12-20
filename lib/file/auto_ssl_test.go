package file

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestValidAutoSSLHost(t *testing.T) {
	for _, name := range []string{"site.Example.com", "xn--bcher-kva.example", "demo-1.example.com"} {
		if !ValidAutoSSLHost(name) {
			t.Errorf("rejected valid name %q", name)
		}
	}
	for _, name := range []string{
		"", "*", "*.example.com", "localhost", "127.0.0.1", "::1", "[::1]", "host.123",
		"site.example.com:443", "a.example.com/path", "https://a.example.com", " user.example.com",
		"bücher.example", ".example.com", "a..example.com", "a.example.com.", "-a.example.com",
		"a-.example.com", "bad_name.example.com", "xn--.example", strings.Repeat("a", 64) + ".example",
		strings.Repeat("short.", 42) + "example.com",
	} {
		if ValidAutoSSLHost(name) {
			t.Errorf("accepted invalid name %q", name)
		}
	}
}

func TestAutoSSLValidation(t *testing.T) {
	db := newTestDb(t)
	for _, h := range []*Host{
		{Host: "site.example.com", Scheme: "http", AutoSSL: true},
		{Host: "*.example.com", Scheme: "all", AutoSSL: true},
		{Host: "site.example.com", Scheme: "https", AutoSSL: true, NoStore: true},
	} {
		if err := db.NewHost(h); err == nil {
			t.Errorf("invalid AutoSSL host accepted: %+v", h)
		}
	}
	if list, n := db.GetHost(0, 10, 0, "", "", ""); n != 0 {
		t.Fatalf("invalid hosts were saved: %v", list)
	}
}

func TestAutoSSLPersistenceAndRouteConflicts(t *testing.T) {
	db := newTestDb(t)
	c := newTestClient()
	c.Id = 1
	auto := &Host{Host: "Web.Example.com", Client: c, Scheme: "https", AutoSSL: true, CertFilePath: "cert", KeyFilePath: "key"}
	if err := db.NewHost(auto); err != nil {
		t.Fatal(err)
	}
	if auto.Host != "web.example.com" || auto.CertFilePath != "" || auto.KeyFilePath != "" {
		t.Fatal("automatic mode should normalize the name and drop manual certificate settings")
	}
	httpOnly := &Host{Host: auto.Host, Client: c, Scheme: "http"}
	if err := db.NewHost(httpOnly); err != nil {
		t.Fatal(err)
	}
	manual := &Host{Host: "WEB.example.com", Client: c, Location: "/api", Scheme: "all"}
	if err := db.NewHost(manual); err == nil {
		t.Fatal("mixed automatic and manual HTTPS routes must be rejected")
	}
	stopped := auto.WithClosed(true)
	if err := db.UpdateHost(auto, stopped); err != nil {
		t.Fatal(err)
	}
	if auto.IsClose {
		t.Fatal("updated a configuration still used by existing connections")
	}
	if err := db.NewHost(manual); err != nil {
		t.Fatal(err)
	}
	if err := db.UpdateHost(stopped, stopped.WithClosed(false)); err == nil {
		t.Fatal("starting a conflicting route should fail")
	}

	reloaded := NewJsonDb(db.JsonDb.RunPath)
	reloaded.Clients.Store(c.Id, c)
	reloaded.LoadHostFromJsonFile()
	h, err := (&DbUtils{JsonDb: reloaded}).GetHostById(auto.Id)
	if err != nil || !h.IsClose || !h.AutoSSL {
		t.Fatalf("lost automatic mode or stopped status after reload: %v, %v", h, err)
	}
	updated := manual.WithClosed(false)
	updated.AutoSSL = true
	if err := db.UpdateHost(manual, updated); err != nil {
		t.Fatal(err)
	}
	if err := db.UpdateHost(stopped, stopped.WithClosed(false)); err != nil {
		t.Fatalf("multiple automatic HTTPS routes with distinct paths should be allowed: %v", err)
	}
}

func TestAutoSSLSNIPrefersExactName(t *testing.T) {
	db := newTestDb(t)
	auto := &Host{Host: "site.example.com", Scheme: "https", AutoSSL: true}
	wildcard := &Host{Host: "*.example.com", Scheme: "https", Location: "/long-path"}
	for _, route := range []*Host{auto, wildcard} {
		if err := db.NewHost(route); err != nil {
			t.Fatal(err)
		}
	}
	req := &http.Request{RequestURI: "*", URL: &url.URL{Scheme: "https"}}
	if got, err := db.GetInfoByHost("SITE.example.com", req); err != nil || got != auto {
		t.Fatalf("SNI selected wrong certificate: %v, %v", got, err)
	}
	if got, err := db.GetInfoByHost("unknown.example.com", req); err != nil || got != wildcard {
		t.Fatalf("unexpected automatic certificate for wildcard: %v, %v", got, err)
	}
}
