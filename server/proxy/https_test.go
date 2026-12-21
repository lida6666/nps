package proxy

import (
	"bufio"
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"ehang.io/nps/lib/common"
	"ehang.io/nps/lib/conn"
	"ehang.io/nps/lib/file"
	"golang.org/x/crypto/acme"
)

func TestAutoSSLRenewalPolicy(t *testing.T) {
	const domain = "renew.example.org"
	db := file.GetDb()
	var calls atomic.Int32
	ca := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer ca.Close()
	h := &file.Host{Id: 83003, Host: domain, AutoSSL: true, Scheme: "https"}
	db.JsonDb.Hosts.Store(h.Id, h)
	defer db.JsonDb.Hosts.Delete(h.Id)
	client := &http.Client{Transport: autoSSLTransport{http.DefaultTransport}}
	attempt := func(wantAllowed bool) {
		t.Helper()
		before := calls.Load()
		ctx := context.WithValue(t.Context(), orderHostKey{}, autoSSLOrder{domain, file.AutoSSLKeyRSA2048})
		req, err := http.NewRequestWithContext(ctx, "GET", ca.URL, nil)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := client.Do(req)
		if resp != nil {
			resp.Body.Close()
		}
		if (err == nil) != wantAllowed || (calls.Load() != before) != wantAllowed {
			t.Fatalf("allowed=%v, want %v, err=%v", err == nil, wantAllowed, err)
		}
	}
	attempt(true)
	otherKey := h.WithClosed(false)
	otherKey.AutoSSLKeyType = file.AutoSSLKeyECDSA384
	db.JsonDb.Hosts.Store(h.Id, otherKey)
	attempt(false)
	db.JsonDb.Hosts.Store(h.Id, h.WithClosed(true))
	attempt(false)
	db.JsonDb.Hosts.Store(h.Id, &file.Host{Id: h.Id, Host: domain, Scheme: "https"})
	attempt(false)
	db.JsonDb.Hosts.Delete(h.Id)
	attempt(false)
}

func TestAutoSSLRedirect(t *testing.T) {
	const name = "redirect.example.org"
	h := &file.Host{Id: 83004, Host: name, Scheme: "all", AutoSSL: true, AutoHttps: true, Location: "/app"}
	db := file.GetDb()
	db.JsonDb.Hosts.Store(h.Id, h)
	defer db.JsonDb.Hosts.Delete(h.Id)
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/app/x%2Fy?q=one%20two&v=5", nil)
	r.Host = name + ":8080"
	r.URL.Scheme = "http"
	new(httpServer).handleTunneling(w, r)
	if w.Code != http.StatusMovedPermanently || w.Header().Get("Location") != "https://"+name+r.RequestURI {
		t.Fatalf("redirect lost public host, escaped path or query: %d %s", w.Code, w.Header().Get("Location"))
	}
}

type hostEditBridge struct {
	targets chan net.Conn
}

func (b *hostEditBridge) SendLinkInfo(_ int, _ *conn.Link, _ *file.Tunnel) (net.Conn, error) {
	return <-b.targets, nil
}

func TestAutoSSLKeepAliveHostEdit(t *testing.T) {
	const name = "edited.example.org"
	db := file.GetDb()
	const id = 83005
	defer db.JsonDb.Hosts.Delete(id)
	bridge := &hostEditBridge{targets: make(chan net.Conn, 2)}
	server := &httpServer{BaseServer: BaseServer{bridge: bridge}}
	client, proxy := net.Pipe()
	defer client.Close()
	client.SetDeadline(time.Now().Add(5 * time.Second))
	reader := bufio.NewReader(client)
	done := make(chan struct{})
	var clients []*file.Client
	for i := 0; i < 2; i++ {
		cl := file.NewClient("test", false, false)
		clients = append(clients, cl)
		route := &file.Host{Id: id, Host: name, AutoSSL: true, Scheme: "https", Client: cl,
			Flow: new(file.Flow), Target: &file.Target{TargetStr: "127.0.0.1:8080"}}
		db.JsonDb.Hosts.Store(id, route)
		target, backend := net.Pipe()
		defer backend.Close()
		bridge.targets <- target
		go func() {
			if _, err := http.ReadRequest(bufio.NewReader(backend)); err == nil {
				fmt.Fprintf(backend, "HTTP/1.1 200 OK\r\nContent-Length: 1\r\n\r\n%d", i)
			}
		}()
		if i == 0 {
			go func() {
				defer close(done)
				br := bufio.NewReader(proxy)
				r, err := http.ReadRequest(br)
				if err != nil {
					t.Error(err)
					return
				}
				r.URL.Scheme = "https"
				server.handleHttp(conn.NewConn(proxy), r, br)
			}()
		}
		if _, err := fmt.Fprintf(client, "GET / HTTP/1.1\r\nHost: %s\r\n\r\n", name); err != nil {
			t.Fatal(err)
		}
		response, err := http.ReadResponse(reader, nil)
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(response.Body)
		response.Body.Close()
		if err != nil || string(body) != fmt.Sprint(i) {
			t.Fatalf("unexpected response after route change %d: %s (%v)", i, body, err)
		}
	}
	client.Close()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("keep-alive connection did not close")
	}
	for _, cl := range clients {
		if cl.NowConn != 0 {
			t.Fatalf("unbalanced client connection count %d", cl.NowConn)
		}
	}
}

func TestAutoSSLRequiresExplicitHost(t *testing.T) {
	const name = "proxy.example.org"
	for _, tc := range []struct {
		name string
		host *file.Host
		sni  string
		want bool
	}{
		{"exact", &file.Host{Host: name, AutoSSL: true, Scheme: "https"}, name, true},
		{"mixed case", &file.Host{Host: name, AutoSSL: true, Scheme: "all"}, "PROXY.example.org", true},
		{"missing SNI", &file.Host{Host: name, AutoSSL: true, Scheme: "all"}, "", false},
		{"wildcard", &file.Host{Host: "*.example.org", AutoSSL: true, Scheme: "all"}, name, false},
		{"different name", &file.Host{Host: name, AutoSSL: true, Scheme: "all"}, "other.example.org", false},
		{"stopped", &file.Host{Host: name, AutoSSL: true, Scheme: "all", IsClose: true}, name, false},
		{"temporary", &file.Host{Host: name, AutoSSL: true, Scheme: "all", NoStore: true}, name, false},
		{"manual", &file.Host{Host: name, Scheme: "all"}, name, false},
		{"HTTP only", &file.Host{Host: name, AutoSSL: true, Scheme: "http"}, name, false},
	} {
		if got := canAutoSSL(tc.host, tc.sni); got != tc.want {
			t.Errorf("%s: got %t, want %t", tc.name, got, tc.want)
		}
	}
}

// Exercise SNI dispatch and ClientHello replay with a local ACME directory.
// Only an ordinary HTTPS client should initiate an order. A validation probe
// with no outstanding challenge must fail without starting another request.
func TestAutoSSLHandshake(t *testing.T) {
	oldPath := common.ConfPath
	common.ConfPath = t.TempDir()
	defer func() { common.ConfPath = oldPath }()
	const name = "proxy.example.org"
	db := file.GetDb()
	const id = 83002
	db.JsonDb.Hosts.Store(id, &file.Host{Id: id, Host: name, Scheme: "https", AutoSSL: true, Location: "/api"})
	defer db.JsonDb.Hosts.Delete(id)

	var calls atomic.Int32
	directory := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		http.Error(w, "local ACME test", http.StatusBadRequest)
	}))
	defer directory.Close()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := NewHttpsServer(l, nil, false, 0)
	s.autoCert.directoryURL = directory.URL
	done := make(chan error, 1)
	go func() { done <- s.Start() }()
	defer func() {
		s.Close()
		if err := <-done; err != nil {
			t.Error(err)
		}
	}()

	dial := func(protocol string) {
		t.Helper()
		c, err := tls.DialWithDialer(&net.Dialer{Timeout: 5 * time.Second}, "tcp", l.Addr().String(),
			&tls.Config{ServerName: name, NextProtos: []string{protocol}})
		if err == nil {
			c.Close()
			t.Fatal("unexpected certificate from failing test directory")
		}
		if e, ok := err.(net.Error); ok && e.Timeout() {
			t.Fatalf("handshake timed out: %v", err)
		}
	}
	dial(acme.ALPNProto)
	if calls.Load() != 0 {
		t.Fatal("unexpected ACME request for a validation probe")
	}
	dial("http/1.1")
	if calls.Load() == 0 {
		t.Fatal("the first HTTPS handshake did not contact the ACME directory")
	}
	db.JsonDb.Hosts.Delete(id)
	if _, err := autoSSLHostPolicy(name); err == nil {
		t.Fatal("still authorizing a deleted host")
	}
}
