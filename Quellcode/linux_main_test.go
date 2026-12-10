//go:build linux

package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLinuxUIAccess(t *testing.T) {
	a := &linuxApp{host: "127.0.0.1:12345", token: "testtoken", done: make(chan struct{})}
	for _, tc := range []struct {
		path, host, method, origin, header string
		want                               int
	}{
		{"/testtoken/", "127.0.0.1:12345", "GET", "", "", 200},
		{"/wrong/", "127.0.0.1:12345", "GET", "", "", 404},
		{"/testtoken/", "attacker.test", "GET", "", "", 404},
		{"/testtoken/action", "127.0.0.1:12345", "POST", "", "", 403},
		{"/testtoken/action", "127.0.0.1:12345", "POST", "http://attacker.test", "1", 403},
		{"/testtoken/action", "127.0.0.1:12345", "POST", "http://127.0.0.1:12345", "1", 200},
	} {
		r := httptest.NewRequest(tc.method, "http://"+tc.host+tc.path, strings.NewReader(`{"Action":"ports"}`))
		r.Header.Set("Origin", tc.origin)
		r.Header.Set("X-BatteryLab-Local", tc.header)
		w := httptest.NewRecorder()
		a.ServeHTTP(w, r)
		if w.Code != tc.want {
			t.Fatalf("%+v => %d", tc, w.Code)
		}
	}
}
func TestLinuxPortPaths(t *testing.T) {
	for _, s := range []string{"/dev/ttyUSB0", "/dev/ttyACM12", "/dev/serial/by-id/usb-ESP32", "/dev/pts/2"} {
		if !validLinuxPort(s) {
			t.Fatal(s)
		}
	}
	for _, s := range []string{"/etc/passwd", "/dev/ttyUSB0;sh", "/dev/serial/by-id/../../etc/passwd", "COM3", "/dev/ttyusb0"} {
		if validLinuxPort(s) {
			t.Fatal(s)
		}
	}
}
func TestLinuxNoStartWithoutApproval(t *testing.T) {
	a := &linuxApp{done: make(chan struct{})}
	if _, err := a.action(linuxReq{Action: "start", Mode: "cycle"}); err == nil {
		t.Fatal("unapproved start")
	}
}

var _ http.Handler = (*linuxApp)(nil)
