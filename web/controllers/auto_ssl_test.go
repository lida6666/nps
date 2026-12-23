package controllers

import (
	"net/http/httptest"
	"strings"
	"testing"

	"ehang.io/nps/lib/file"
	"github.com/astaxie/beego/context"
)

func TestHostFormAutoSSL(t *testing.T) {
	previous := &file.Host{Id: 7, AutoSSL: true, IsClose: true, Flow: &file.Flow{InletFlow: 42}}
	for _, tc := range []struct {
		form     string
		previous *file.Host
		autoSSL  bool
		redirect bool
	}{
		{"scheme=all&AutoHttps=1", nil, false, true},
		{"scheme=https&auto_ssl=1", nil, true, false},
		{"scheme=all&auto_ssl=1&AutoHttps=1", nil, true, true},
		{"scheme=https", previous, true, false},
		{"scheme=all&auto_ssl=0", previous, false, false},
		{"scheme=http&AutoHttps=1", previous, false, false},
	} {
		req := httptest.NewRequest("POST", "/", strings.NewReader(tc.form))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		controller := new(IndexController)
		controller.Ctx = context.NewContext()
		controller.Ctx.Reset(httptest.NewRecorder(), req)
		h := controller.hostFromForm("site.example.com", "127.0.0.1:8080", tc.previous)
		if h.AutoSSL != tc.autoSSL || h.AutoHttps != tc.redirect {
			t.Errorf("%s: AutoSSL=%v, AutoHttps=%v", tc.form, h.AutoSSL, h.AutoHttps)
		}
		if tc.previous != nil && (h.Id != previous.Id || h.Flow != previous.Flow || !h.IsClose || !previous.AutoSSL) {
			t.Errorf("%s: edit lost host state or mutated original", tc.form)
		}
	}
}

func TestHostFormAutoSSLKeyType(t *testing.T) {
	previous := &file.Host{Id: 13, AutoSSL: true, AutoSSLKeyType: "ecdsa384"}
	for _, tc := range []struct {
		param string
		want  string
	}{
		{"", "rsa2048"},
		{"&auto_ssl_key_type=", "rsa2048"},
		{"&auto_ssl_key_type=+%09+", "rsa2048"},
		{"&auto_ssl_key_type=RSA2048", "rsa2048"},
		{"&auto_ssl_key_type=rsa3072", "rsa3072"},
		{"&auto_ssl_key_type=+RsA4096+", "rsa4096"},
		{"&auto_ssl_key_type=ecdsa256", "ecdsa256"},
		{"&auto_ssl_key_type=ECDSA384", "ecdsa384"},
		{"&auto_ssl_key_type=bogus", "bogus"}, // rejected when saving, never silently defaulted
	} {
		for _, original := range []*file.Host{nil, previous} {
			form := "scheme=https" + tc.param
			if original == nil {
				form += "&auto_ssl=1"
			}
			req := httptest.NewRequest("POST", "/", strings.NewReader(form))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			controller := new(IndexController)
			controller.Ctx = context.NewContext()
			controller.Ctx.Reset(httptest.NewRecorder(), req)
			h := controller.hostFromForm("test.example.org", "127.0.0.1:9000", original)
			if !h.AutoSSL || h.AutoSSLKeyType != tc.want || previous.AutoSSLKeyType != "ecdsa384" {
				t.Errorf("form %q original=%p got %q, want %q", form, original, h.AutoSSLKeyType, tc.want)
			}
		}
	}
}

func TestHostFormPreservesProtoVersion(t *testing.T) {
	previous := &file.Host{Id: 17, AutoSSL: true, AutoSSLKeyType: "ecdsa256", ProtoVersion: "V1"}
	req := httptest.NewRequest("POST", "/", strings.NewReader("scheme=https&proto_version=V2&auto_ssl_key_type=ecdsa256"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	controller := new(IndexController)
	controller.Ctx = context.NewContext()
	controller.Ctx.Reset(httptest.NewRecorder(), req)
	h := controller.hostFromForm("proxy.example.org", "127.0.0.1:9443", previous)
	if h.ProtoVersion != "V2" || !h.AutoSSL || h.AutoSSLKeyType != "ecdsa256" || previous.ProtoVersion != "V1" {
		t.Fatalf("unexpected host from form: got %+v, previous %+v", h, previous)
	}
}
