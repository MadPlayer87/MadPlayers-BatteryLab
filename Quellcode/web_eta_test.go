package main

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func etaEngine(mode string, now time.Time) Engine {
	p := Plan{50, 3.65, 5, 50, 2.5, 5, 48, 1}
	return Engine{Plan: p, Phases: makePhases(p, mode), Running: true, State: "Aktiv", Latest: &Sample{At: now, V: 3.2, A: 50}, LastAt: now, Ah: 50}
}
func TestETADischarge(t *testing.T) {
	now := time.Now()
	e := etaEngine("discharge", now)
	cell := CellSetup{Profile: CellProfile{Name: "280", Ah: 280, V: 3.2}}
	r := phaseETA(&e, cell, now)
	if !r.Known || r.RemainingSeconds != 16560 || !r.End.Equal(now.Add(276*time.Minute)) {
		t.Fatal(r)
	}
	e.Ah = 281
	if phaseETA(&e, cell, now).Known {
		t.Fatal("past nominal not an endpoint")
	}
	e.Ah = 50
	e.LastAt = now.Add(-9 * time.Second)
	if phaseETA(&e, cell, now).Known {
		t.Fatal("stale")
	}
}
func TestETAChargeAndPause(t *testing.T) {
	now := time.Now()
	e := etaEngine("charge", now)
	if phaseETA(&e, CellSetup{}, now).Known {
		t.Fatal("unknown capacity")
	}
	e.Latest.V = 3.65
	e.Latest.A = 10
	e.Points = []Point{{T: 0, V: 3.65, A: 20, Phase: 0}, {T: 120, V: 3.65, A: 10, Phase: 0}}
	r := phaseETA(&e, CellSetup{}, now)
	if !r.Known || r.RemainingSeconds != 120 {
		t.Fatal(r)
	}
	e.State = "Ruhepause"
	e.StageAt = now.Add(-time.Minute)
	if r := phaseETA(&e, CellSetup{}, now); r.RemainingSeconds != 240 {
		t.Fatal(r)
	}
	e.Running = false
	if phaseETA(&e, CellSetup{}, now).Known {
		t.Fatal("finished")
	}
}
func TestETARechargePrefersDischarge(t *testing.T) {
	now := time.Now()
	e := etaEngine("cycle", now)
	e.Index = 2
	e.Results = []Result{{Phase: e.Phases[0], Ah: 20, Status: "Abgeschlossen"}, {Phase: e.Phases[1], Ah: 100, Status: "Abgeschlossen"}}
	if r := phaseETA(&e, CellSetup{}, now); !r.Known || r.RemainingSeconds != 3600 {
		t.Fatal(r)
	}
}
func TestWebAuthorizationAndActions(t *testing.T) {
	testDir(t)
	c := testResetController()
	c.add(zeroSample())
	c.setWebControl(true)
	cfg := webConfig{"myuser", "safe-password-123", true}
	h := webHandler(c, cfg)
	req := func(action, password, origin, header string) int {
		r := httptest.NewRequest("POST", "http://192.168.1.2:8765/api/v1/action", strings.NewReader(`{"Action":"`+action+`"}`))
		r.RemoteAddr = "192.168.1.3:1234"
		r.SetBasicAuth(cfg.User, password)
		r.Header.Set("Origin", origin)
		r.Header.Set("X-BatteryLab-Control", header)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	origin := "http://192.168.1.2:8765"
	if req("start", "wrong", origin, "1") != 401 || req("start", cfg.Password, "http://bad.example", "1") != 403 || req("start", cfg.Password, origin, "") != 403 || req("start", cfg.Password, origin, "1") != 409 {
		t.Fatal("unauthorized start")
	}
	p := Plan{50, 3.65, 5, 50, 2.5, 5, 48, 1}
	if err := c.armWeb(p, "discharge"); err != nil {
		t.Fatal(err)
	}
	if req("start", cfg.Password, origin, "1") != 200 || req("start", cfg.Password, origin, "1") != 409 {
		t.Fatal("single-use start")
	}
	if c.p.(*resetPort).sent[0][1] != 1 {
		t.Fatal("expected discharge")
	}
	if req("stop", cfg.Password, origin, "1") != 200 || c.e.Running {
		t.Fatal("stop")
	}
	c.add(zeroSample())
	c.add(zeroSample())
	if req("clear", cfg.Password, origin, "1") != 200 || c.p.(*resetPort).sent[len(c.p.(*resetPort).sent)-1][1] != 8 {
		t.Fatal("clear")
	}
	c.setWebControl(false)
	if req("stop", cfg.Password, origin, "1") != 409 {
		t.Fatal("disabled")
	}
}
func TestWebProfileChangeAndActivityRevoke(t *testing.T) {
	c := testResetController()
	c.add(zeroSample())
	c.setWebControl(true)
	p := Plan{50, 3.65, 5, 50, 2.5, 5, 48, 1}
	if err := c.armWeb(p, "cycle"); err != nil {
		t.Fatal(err)
	}
	if err := c.selectCell(CellSetup{}); err != nil || c.webStatus().Armed {
		t.Fatal("profile")
	}
	if err := c.armWeb(p, "charge"); err != nil {
		t.Fatal(err)
	}
	c.add(rsample(10, 50))
	c.add(zeroSample())
	if c.webStatus().Armed {
		t.Fatal("activity")
	}
	if err := c.armWeb(p, "charge"); err != nil {
		t.Fatal(err)
	}
	c.webArm.Until = time.Now().Add(-time.Second)
	if err := c.webAction("start"); err == nil {
		t.Fatal("expiry")
	}
}
func TestWebSnapshotAndReadOnly(t *testing.T) {
	c := testResetController()
	c.add(zeroSample())
	cfg := webConfig{"tester", "password-1234", false}
	h := webHandler(c, cfg)
	r := httptest.NewRequest("GET", "/api/v1/snapshot", nil)
	r.RemoteAddr = "127.0.0.1:5555"
	r.SetBasicAuth(cfg.User, cfg.Password)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	var v struct {
		View
		Web webState
	}
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &v) != nil || v.Web.Control || v.Last == nil || v.Path != "" {
		t.Fatal(w.Code, w.Body.String())
	}
	r = httptest.NewRequest("POST", "/api/v1/action", strings.NewReader(`{"Action":"stop"}`))
	r.RemoteAddr = "127.0.0.1:5555"
	r.SetBasicAuth(cfg.User, cfg.Password)
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-BatteryLab-Control", "1")
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal(w.Code)
	}
}
func TestWebConfigValidation(t *testing.T) {
	for _, c := range []webConfig{{"a:b", "safe-password", false}, {"a b", "safe-password", false}, {"ok", "short", false}} {
		if c.validate() == nil {
			t.Fatal(c)
		}
	}
	if (webConfig{"battery", randomPassword(), false}).validate() != nil {
		t.Fatal("generated password")
	}
}
