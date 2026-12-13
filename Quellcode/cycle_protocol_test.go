package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestCompanionLiveProtocol(t *testing.T) {
	testDir(t)
	start, end := 3.42, 3.652
	c := &Controller{e: Engine{Running: true, Started: time.Now(), State: "Aktiv", Phases: []Phase{{Name: "Laden", Round: 1}, {Name: "Entladen", Round: 1}}, Index: 0, Ah: 53.985, Wh: 188.99, PhaseStartV: &start, PhaseEndV: &end}, note: "private-file-path", reportNotice: "PDF-Export error C:\\private\\logs"}
	s := &companionSession{}
	got := s.capture(c, "de")
	for _, want := range []string{"01", "53.985 Ah", "188.990 Wh", "3.652", "Aktiv"} {
		if !strings.Contains(got.CycleProtocol, want) {
			t.Fatalf("missing %q: %s", want, got.CycleProtocol)
		}
	}
	if strings.Contains(got.CycleProtocol, "private") {
		t.Fatal("private note leaked")
	}
	c.e.Results = []Result{{Phase: c.e.Phases[0], Ah: 54, Wh: 189, StartV: &start, EndV: &end, Duration: time.Hour, Status: "Abgeschlossen"}}
	c.e.Index = 1
	c.e.State = "Ruhepause"
	got = s.capture(c, "de")
	if !strings.Contains(got.CycleProtocol, "54.000 Ah") || !strings.Contains(got.CycleProtocol, "Ruhepause") {
		t.Fatal(got.CycleProtocol)
	}
	c.e.Running = false
	c.e.State = "Fertig"
	if got = s.capture(c, "en"); !strings.Contains(got.CycleProtocol, "54.000 Ah") {
		t.Fatal(got.CycleProtocol)
	}
}

func TestCompanionCodesStayOnPC(t *testing.T) {
	testDir(t)
	c := &Controller{}
	code := strings.Repeat("12", 32)
	c.restoreCompanionTarget("192.168.1.50", code)
	now := time.Now()
	ds := c.companionScanLocked([]espDevice{{Name: "BatteryLab-8E", Address: "192.168.1.50:5000", State: "READY"}, {Name: "BatteryLab-9F", Address: "192.168.1.51:5000", State: "READY"}, {Name: "BatteryLab-BAD", Address: "8.8.8.8:5000", State: "READY"}}, now)
	if len(ds) != 2 || !ds[0].Configured || ds[1].Configured {
		t.Fatal(ds)
	}
	b, err := json.Marshal(ds)
	if err != nil || strings.Contains(string(b), code) || !strings.Contains(string(b), `"Configured":true`) {
		t.Fatal(string(b), err)
	}
	if c.companionPCCodeLocked("192.168.1.50:5000", now) != code || c.companionPCCodeLocked("192.168.1.51:5000", now) != "" {
		t.Fatal("incorrect credential binding")
	}
	s := &companionSession{control: true}
	v := s.capture(c, "de")
	if e := s.action(c, companionCommand{Action: "connect", Token: v.Token, Mode: "esp", Confirm: true, Address: "192.168.1.50", Code: code}); e == nil {
		t.Fatal("remote code accepted")
	}
	if c.p != nil {
		t.Fatal("unexpected connection")
	}
	if e := c.companionSelectLocked(companionCommand{Mode: "manual", Address: "192.168.1.51"}); e == nil {
		t.Fatal("unconfigured device accepted")
	}
}
