package main

import (
	"crypto/tls"
	"net/http/httptest"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestCompanionReadOnly(t *testing.T) {
	c := &Controller{}
	c.setWebControl(true)
	h := companionHandler(c, "test-password-123")
	for _, tc := range []struct {
		method, path, addr, pass string
		tls                      bool
		want                     int
	}{{"GET", "/api/app/v1/snapshot", "192.168.1.1:123", "test-password-123", true, 200}, {"GET", "/api/app/v1/snapshot", "192.168.1.1:123", "wrong", true, 401}, {"POST", "/api/v1/action", "192.168.1.1:123", "test-password-123", true, 405}, {"GET", "/api/app/v1/snapshot", "8.8.8.8:123", "test-password-123", true, 403}, {"GET", "/api/app/v1/snapshot", "192.168.1.1:123", "test-password-123", false, 403}} {
		r := httptest.NewRequest(tc.method, tc.path, nil)
		r.RemoteAddr = tc.addr
		if tc.tls {
			r.TLS = &tls.ConnectionState{}
		}
		r.SetBasicAuth("battery", tc.pass)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.want {
			t.Fatalf("%d != %d", w.Code, tc.want)
		}
		if w.Code == 200 && (strings.Contains(w.Body.String(), "\"Path\"") || strings.Contains(w.Body.String(), "\"Raw\"")) {
			t.Fatal("private fields")
		}
	}
	if !c.webStatus().Control {
		t.Fatal("companion modified web control")
	}
}
func TestCompanionIdentity(t *testing.T) {
	dir := t.TempDir()
	_, a, e := companionIdentity(dir)
	if e != nil {
		t.Fatal(e)
	}
	_, b, e := companionIdentity(dir)
	if e != nil || len(a) != 64 || a != b {
		t.Fatal("identity not stable", e)
	}
}

func TestAppImageMeasurementBase(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux only")
	}
	dir := t.TempDir()
	t.Setenv("APPIMAGE", filepath.Join(dir, "BatteryLab.AppImage"))
	t.Setenv("BATTERYLAB_PORTABLE_DIR", "")
	base, e := measurementBase()
	if e != nil || base != dir {
		t.Fatal(base, e)
	}
	t.Setenv("APPIMAGE", "")
	t.Setenv("BATTERYLAB_PORTABLE_DIR", dir)
	base, e = measurementBase()
	if e != nil || base != dir {
		t.Fatal(base, e)
	}
}
