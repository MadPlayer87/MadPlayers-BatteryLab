package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestCompanionRememberedDeviceAndLocalCode(t *testing.T) {
	testDir(t)
	a := "192.168.1.239:5000"
	oldCode := strings.Repeat("12", 32)
	newCode := strings.Repeat("34", 32)
	c := &Controller{}
	if err := saveLastESP(espDevice{"BatteryLab-8E3164", a, "READY"}); err != nil {
		t.Fatal(err)
	}
	c.restoreCompanionTarget(a, oldCode)
	// Reproduce the old unnamed UNVERIFIED row when no broadcast reply arrives.
	ds := c.companionScanLocked(nil, time.Now())
	if len(ds) != 1 || ds[0].Name != "BatteryLab-8E3164" || ds[0].State != "UNVERIFIED" || !ds[0].Configured {
		t.Fatal(ds)
	}
	c.setCompanionLocalSelection(espDevice{Address: a}, newCode)
	ds = c.companionScanLocked(nil, time.Now())
	if len(ds) != 1 || ds[0].Name != "BatteryLab-8E3164" || !ds[0].Configured {
		t.Fatal(ds)
	}
	if c.companionScanAddressLocked() != a || c.companionPCCodeLocked(a, time.Now()) != newCode {
		t.Fatal("wrong PC selection/code")
	}
	if got := c.companionPCCodeLocked("192.168.1.240:5000", time.Now()); got != "" {
		t.Fatal("code used for unrelated address")
	}
	v := (&companionSession{control: true}).capture(c, "de")
	b, _ := json.Marshal(v)
	if v.TargetAddress != a || !v.ESPConfigured || strings.Contains(string(b), newCode) || strings.Contains(string(b), oldCode) {
		t.Fatal("wrong snapshot or leaked code")
	}
	c.setCompanionLocalSelection(espDevice{}, "")
	if c.companionPCCodeLocked(a, time.Now()) != oldCode {
		t.Fatal("authenticated fallback lost")
	}
	c.setCompanionLocalSelection(espDevice{Address: "8.8.8.8:5000"}, newCode)
	if c.companionLocalTarget.Address != "" {
		t.Fatal("public endpoint accepted")
	}
}

func TestCompanionReadinessWait(t *testing.T) {
	for _, tc := range []struct {
		states []string
		want   string
		calls  int
	}{
		{[]string{"READY"}, "", 1},
		{[]string{"RECOVERING", "READY"}, "", 2},
		{[]string{"BUSY", "SYNC", "READY"}, "", 3},
		{[]string{"BUSY", "BUSY", "BUSY"}, "ESP_NOT_READY", 3},
		{[]string{"USB-WAIT"}, "ESP_USB_WAIT", 1},
		{[]string{"timeout"}, "", 1},
		{[]string{"RECOVERING", "timeout"}, "ESP_NOT_READY", 2},
	} {
		count := 0
		err := companionWaitReady("192.168.1.239:5000", func(d espDevice) (espStatus, error) {
			if d.Address != "192.168.1.239:5000" || count >= len(tc.states) {
				t.Fatal("wrong probe", d, count)
			}
			state := tc.states[count]
			count++
			if state == "timeout" {
				return espStatus{}, errors.New("no UDP response")
			}
			return espStatus{State: state}, nil
		}, func(time.Duration) {})
		got := ""
		if err != nil {
			got = companionFailureCode(err)
		}
		if got != tc.want || count != tc.calls {
			t.Fatal(tc, got, count)
		}
	}
}

func TestCompanionErrorCodesDoNotLeak(t *testing.T) {
	testDir(t)
	c := &Controller{}
	s := &companionSession{control: true}
	h := companionHandlerWithSession(c, "operator", "custom-password-123", s)
	post := func(q companionCommand) (int, string) {
		b, _ := json.Marshal(q)
		r := httptest.NewRequest("POST", "/api/app/v1/action", strings.NewReader(string(b)))
		r.RemoteAddr = "192.168.1.9:123"
		r.TLS = &tls.ConnectionState{}
		r.SetBasicAuth("operator", "custom-password-123")
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-BatteryLab-Action", "1")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code, strings.TrimSpace(w.Body.String())
	}
	for _, tc := range []struct{ address, want string }{{"192.168.1.239:5000", "PC_CODE_REQUIRED"}, {"8.8.8.8:5000", "INVALID_ENDPOINT"}} {
		v := s.capture(c, "de")
		if status, body := post(companionCommand{Action: "connect", Mode: "esp", Address: tc.address, Token: v.Token, Confirm: true}); status != 409 || body != tc.want {
			t.Fatal(status, body)
		}
		if status, body := post(companionCommand{Action: "connect", Mode: "esp", Address: tc.address, Token: v.Token, Confirm: true}); status != 409 || body != "TICKET_EXPIRED" {
			t.Fatal(status, body)
		}
	}
	if companionFailureCode(errors.New("private path and code")) != "COMMAND_REJECTED" {
		t.Fatal("raw error exposed")
	}
}

// Real TCP/HMAC on the local machine, no physical tester. Skip only when the
// environment has no private address or the dedicated ports are occupied.
func TestCompanionConnectLocalBridge(t *testing.T) {
	testDir(t)
	var listener net.Listener
	var ip net.IP
	addrs, _ := net.InterfaceAddrs()
	for _, addr := range addrs {
		a, _, e := net.ParseCIDR(addr.String())
		if e != nil || a.To4() == nil || !a.IsPrivate() {
			continue
		}
		if l, e := net.Listen("tcp4", net.JoinHostPort(a.String(), espTCPPort)); e == nil {
			listener = l
			ip = a
			break
		}
	}
	if listener == nil {
		t.Skip("no available local private TCP 5000 fixture")
	}
	defer listener.Close()
	udp, err := net.ListenUDP("udp4", &net.UDPAddr{IP: ip, Port: discoveryPort})
	if err != nil {
		t.Skip("local UDP 5001 fixture occupied")
	}
	defer udp.Close()
	udpDone := make(chan struct{})
	defer func() { udp.Close(); <-udpDone }()
	go func() {
		defer close(udpDone)
		for {
			b := make([]byte, 128)
			n, a, e := udp.ReadFromUDP(b)
			if e != nil {
				return
			}
			p := strings.Fields(string(b[:n]))
			if len(p) == 2 {
				_, _ = udp.WriteToUDP([]byte("BLDEVICE1 "+p[1]+" BatteryLab-LOCAL READY"), a)
			}
		}
	}()
	code := strings.Repeat("42", 32)
	challenge := strings.Repeat("ab", 32)
	done := make(chan error, 1)
	go func() {
		conn, e := listener.Accept()
		if e != nil {
			done <- e
			return
		}
		defer conn.Close()
		_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
		if _, e = io.WriteString(conn, "BLBRIDGE2\n"+challenge+"\n"); e != nil {
			done <- e
			return
		}
		proof := make([]byte, 129)
		if _, e = io.ReadFull(conn, proof); e != nil {
			done <- e
			return
		}
		key, _ := hex.DecodeString(code)
		raw, _ := hex.DecodeString(challenge)
		cn, e := hex.DecodeString(string(proof[:64]))
		if e != nil {
			done <- e
			return
		}
		mac := hmac.New(sha256.New, key)
		mac.Write(raw)
		mac.Write(cn)
		mac.Write([]byte("client"))
		if string(proof[64:]) != hex.EncodeToString(mac.Sum(nil))+"\n" {
			done <- fmt.Errorf("invalid client proof")
			return
		}
		mac.Reset()
		mac.Write(raw)
		mac.Write(cn)
		mac.Write([]byte("server"))
		if _, e = io.WriteString(conn, hex.EncodeToString(mac.Sum(nil))+"\n"+bridgeMagic); e != nil {
			done <- e
			return
		}
		b := make([]byte, 10)
		if _, e = io.ReadFull(conn, b); e != nil {
			done <- e
			return
		}
		if string(b) != string(frame(5, 0, 0, 0)) {
			done <- fmt.Errorf("unexpected tester command: %x", b)
			return
		}
		done <- nil
		// Keep the mock connection alive until the controller disconnects.
		_, _ = io.Copy(io.Discard, conn)
	}()
	c := &Controller{}
	a := listener.Addr().String()
	c.setCompanionLocalSelection(espDevice{Name: "BatteryLab-LOCAL", Address: a}, code)
	s := &companionSession{control: true}
	v := s.capture(c, "de")
	if !v.ESPConfigured || !v.CanSelect {
		t.Fatal("local code not available to app")
	}
	if err := s.action(c, companionCommand{Action: "connect", Mode: "esp", Address: a, Token: v.Token, Confirm: true}); err != nil {
		t.Fatal(err)
	}
	defer c.disconnect()
	c.mu.Lock()
	p, ok := c.p.(*tcpPort)
	connected := ok && p.authenticated && !c.e.Running
	c.mu.Unlock()
	if !connected {
		t.Fatal("remote connection not authenticated or unexpected test start")
	}
	select {
	case e := <-done:
		if e != nil {
			t.Fatal(e)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("mock bridge timeout")
	}
}
