package main

import (
	"crypto/tls"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCompanionClientExpiry(t *testing.T) {
	var c companionClients
	n := time.Now()
	c.touch("172.30.0.7", "", n)
	c.touch("172.30.0.7", "", n.Add(time.Second))
	if c.count(n.Add(2*time.Second)) != 1 {
		t.Fatal("same IP counted twice")
	}
	c.touch("172.30.0.7", "12345678-1234-1234-1234-123456789abc", n.Add(2*time.Second))
	c.touch("172.30.0.7", "12345678-1234-1234-1234-123456789abd", n.Add(2*time.Second))
	if c.count(n.Add(3*time.Second)) != 3 {
		t.Fatal("installation IDs not distinguished")
	}
	if c.count(n.Add(14*time.Second)) != 0 {
		t.Fatal("stale clients")
	}
}

func TestCompanionClientAuthenticatedVPN(t *testing.T) {
	c := &Controller{}
	s := &companionSession{}
	h := companionHandlerWithSession(c, "battery", "test-password-123", s)
	request := func(password string) int {
		r := httptest.NewRequest("GET", "/api/app/v1/snapshot", nil)
		r.TLS = &tls.ConnectionState{}
		r.RemoteAddr = "172.30.0.7:48220"
		r.SetBasicAuth("battery", password)
		r.Header.Set("X-BatteryLab-Client", "12345678-1234-1234-1234-123456789abc")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	if request("wrong") != 401 || s.clients.count(time.Now()) != 0 {
		t.Fatal("unauthenticated client counted")
	}
	if request("test-password-123") != 200 || s.clients.count(time.Now()) != 1 {
		t.Fatal("VPN client not counted")
	}
}
