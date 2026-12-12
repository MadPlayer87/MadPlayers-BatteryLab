package main

import (
	"crypto/tls"
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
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

func TestCompanionRemoteControl(t *testing.T) {
	testDir(t)
	c := testResetController()
	c.add(zeroSample())
	s := &companionSession{control: true}
	h := companionHandlerWithSession(c, "operator", "custom-password-123", s)
	req := func(method, path, body, user, password, origin string, header bool) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.RemoteAddr = "192.168.1.9:123"
		r.TLS = &tls.ConnectionState{}
		r.SetBasicAuth(user, password)
		if header {
			r.Header.Set("X-BatteryLab-Action", "1")
			r.Header.Set("Content-Type", "application/json")
		}
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	snapshot := func() companionSnapshot {
		w := req("GET", "/api/app/v1/snapshot", "", "operator", "custom-password-123", "", false)
		if w.Code != 200 {
			t.Fatal(w.Code)
		}
		var v companionSnapshot
		if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(w.Body.String(), "custom-password") {
			t.Fatal("credential leak")
		}
		return v
	}
	post := func(q companionCommand, user, pass, origin string, header bool) int {
		b, _ := json.Marshal(q)
		return req("POST", "/api/app/v1/action", string(b), user, pass, origin, header).Code
	}
	p := Plan{50, 3.65, 5, 50, 2.5, 5, 48, 1}
	v := snapshot()
	if !v.Control || !v.CanStart || len(v.Token) != 64 {
		t.Fatal(v)
	}
	q := companionCommand{Action: "start", Token: v.Token, Mode: "charge", Plan: p, Confirm: true, Clear: true}
	if got := post(q, "battery", "custom-password-123", "", true); got != 401 {
		t.Fatal("wrong user", got)
	}
	if got := post(q, "operator", "wrong", "", true); got != 401 {
		t.Fatal("wrong password", got)
	}
	if got := post(q, "operator", "custom-password-123", "https://elsewhere.invalid", true); got != 403 {
		t.Fatal("origin", got)
	}
	if got := post(q, "operator", "custom-password-123", "", false); got != 403 {
		t.Fatal("missing header", got)
	}
	q.Confirm = false
	if got := post(q, "operator", "custom-password-123", "", true); got != 409 {
		t.Fatal("unconfirmed", got)
	}
	q.Confirm = true
	bad := q
	bad.Token = "wrong"
	if got := post(bad, "operator", "custom-password-123", "", true); got != 409 {
		t.Fatal("token", got)
	}
	if len(c.p.(*resetPort).sent) != 0 {
		t.Fatal("unauthorized write")
	}
	if got := post(q, "operator", "custom-password-123", "", true); got != 200 {
		t.Fatal("clear/start", got)
	}
	if len(c.p.(*resetPort).sent) != 1 || !c.view(false).ResetPending || c.view(false).Running {
		t.Fatal("start before CLEAR confirmation")
	}
	if got := post(q, "operator", "custom-password-123", "", true); got != 409 {
		t.Fatal("replay", got)
	}
	if len(c.p.(*resetPort).sent) != 1 {
		t.Fatal("replayed write")
	}
	v = snapshot()
	if v.CanStart || v.CanClear || !v.CanStop {
		t.Fatal("CLEAR pending controls", v)
	}
	if got := post(companionCommand{Action: "stop", Token: v.Token, Confirm: true}, "operator", "custom-password-123", "", true); got != 200 {
		t.Fatal("stop", got)
	}
	if !c.view(false).StopUnconfirmed || c.view(false).ResetPending {
		t.Fatal("STOP must cancel pending CLEAR/start")
	}
	s.close()
	v = snapshot()
	if v.Control || v.Token != "" {
		t.Fatal("closed session")
	}
}
func TestCompanionRejectsStaleAndUnsafeStart(t *testing.T) {
	testDir(t)
	c := testResetController()
	c.add(zeroSample())
	s := &companionSession{control: true}
	var v companionSnapshot
	s.snapshot(c, &v)
	q := companionCommand{Action: "start", Mode: "cycle", Token: v.Token, Confirm: true, Plan: Plan{50, 3.65, 5, 50, 2.5, 5, 48, 1}}
	q.Plan.ChargeA = 99
	if s.action(c, q) == nil || len(c.p.(*resetPort).sent) != 0 {
		t.Fatal("unsafe model limit")
	}
	s.snapshot(c, &v)
	q.Token = v.Token
	q.Plan.ChargeA = 50
	s.ticket.until = time.Now().Add(-time.Second)
	if s.action(c, q) == nil {
		t.Fatal("expired token")
	}
	s.snapshot(c, &v)
	q.Token = v.Token
	c.last.At = time.Now().Add(-10 * time.Second)
	if s.action(c, q) == nil {
		t.Fatal("stale sample")
	}
	c.add(zeroSample())
	s.snapshot(c, &v)
	q.Token = v.Token
	c.p = &resetPort{}
	if s.action(c, q) == nil || len(c.p.(*resetPort).sent) != 0 {
		t.Fatal("new connection")
	}
	v = companionSnapshot{}
	s.snapshot(c, &v)
	if !v.Control || v.Token == q.Token {
		t.Fatal("grant must survive connection change with a new ticket")
	}
}
