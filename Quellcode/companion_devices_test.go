package main

import (
	"crypto/tls"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestCompanionDeviceSelectionLimits(t *testing.T) {
	for _, a := range []string{"8.8.8.8", "192.168.1.2:443", "127.0.0.1", "example.net", "224.0.0.1"} {
		if _, e := companionEndpoint(a); e == nil {
			t.Fatal("accepted", a)
		}
	}
	if a, e := companionEndpoint("172.30.0.7"); e != nil || a != "172.30.0.7:5000" {
		t.Fatal(a, e)
	}
	c := &Controller{}
	if !c.companionCanSelectLocked() {
		t.Fatal("cannot select initial device")
	}
	for _, q := range []companionCommand{{Mode: "usb", Address: "invalid-device"}, {Mode: "esp", Address: "192.168.1.1", Code: "bad"}, {Mode: "monitor", Address: "192.168.1.1:80"}, {Mode: "watchdog", Address: "8.8.8.8"}, {Mode: "unknown"}} {
		if c.companionSelectLocked(q) == nil {
			t.Fatal("accepted", q.Mode)
		}
	}
	c.stopUnconfirmed = true
	if c.companionCanSelectLocked() {
		t.Fatal("unconfirmed stop")
	}
	c.stopUnconfirmed = false
	c.maintenance = true
	if c.companionCanSelectLocked() {
		t.Fatal("maintenance")
	}
	c.maintenance = false
	c.p = &tcpPort{guarded: true}
	c.remoteMode = 1
	if c.companionTestControlLocked() {
		t.Fatal("legacy start allowed")
	}
	c.p = &tcpPort{guarded: true, authenticated: true}
	if !c.companionTestControlLocked() {
		t.Fatal("authenticated control denied")
	}
}
func TestCompanionDeviceSnapshot(t *testing.T) {
	c := &Controller{p: &tcpPort{guarded: true, authenticated: true}, remoteMode: 1, name: "192.168.1.5:5000", connectionEpoch: 7, companionCode: strings.Repeat("12", 32)}
	s := &companionSession{espEpoch: 7, espNext: time.Now().Add(time.Hour), esp: espStatus{Name: "BatteryLab-8E", Address: c.name, Received: time.Now(), Detailed: true, Firmware: "2.7.12", State: "CONNECTED"}}
	v := s.capture(c, "de")
	if !v.Connected || v.Control || v.DeviceName != "BatteryLab-8E" || v.ConnectionKind != "ESP32" || v.ESPStatus == nil || !strings.Contains(v.ESPDiagnostics, "aktuell") {
		t.Fatal(v)
	}
	s.esp.Received = time.Now().Add(-6 * time.Second)
	v = s.capture(c, "de")
	if v.ESPStatus != nil || v.DeviceName != "" {
		t.Fatal("stale status")
	}
	c.p = nil
	c.connectionEpoch++
	v = s.capture(c, "de")
	if v.Connected || v.ESPStatus != nil || v.ConnectionAddress != "" {
		t.Fatal("old device")
	}
}
func TestCompanionDiscoveryRequiresGrant(t *testing.T) {
	h := companionHandlerWithSession(&Controller{}, "battery", "test-password-123", &companionSession{})
	r := httptest.NewRequest("GET", "/api/app/v1/devices", nil)
	r.RemoteAddr = "172.30.0.7:9000"
	r.TLS = &tls.ConnectionState{}
	r.SetBasicAuth("battery", "test-password-123")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal(w.Code)
	}
}
