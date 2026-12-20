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
