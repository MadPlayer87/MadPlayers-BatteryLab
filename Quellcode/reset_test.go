package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type resetPort struct {
	sent [][]byte
	fail bool
}

func (p *resetPort) Read(b []byte) (int, error) { return 0, nil }
func (p *resetPort) Write(b []byte) (int, error) {
	p.sent = append(p.sent, append([]byte(nil), b...))
	if p.fail {
		return 0, errors.New("offline")
	}
	return len(b), nil
}
func (p *resetPort) Close() error { return nil }
func rsample(mode byte, a float64) Sample {
	return Sample{At: time.Now(), Mode: mode, A: a, V: 3.18, Ah: 194.61, Wh: 637.78, Product: 10, SetA: 50, SetV: 2.5}
}
func testResetController() *Controller {
	return &Controller{p: &resetPort{}, monitorAt: time.Now().Add(-time.Minute)}
}
func testDir(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("APPDATA", os.Getenv("XDG_CONFIG_HOME"))
	exeDir := t.TempDir()
	old := measurementExecutable
	measurementExecutable = func() (string, error) { return filepath.Join(exeDir, "BatteryLab.exe"), nil }
	t.Cleanup(func() { measurementExecutable = old })
}
func addObservedDischarge(c *Controller) {
	a := rsample(10, 50)
	a.At = time.Now().Add(-2 * time.Second)
	c.add(a)
	a.At = a.At.Add(2 * time.Second)
	c.add(a)
}
func zeroSample() Sample { s := rsample(0, 0); s.Ah = 0; s.Wh = 0; return s }
func TestStopRetainsMonitor(t *testing.T) {
	c := testResetController()
	addObservedDischarge(c)
	if err := c.stop(); err != nil {
		t.Fatal(err)
	}
	c.add(rsample(0, 50))
	if v := c.view(false); v.LiveReset || v.Last.A != 50 || !v.StopUnconfirmed {
		t.Fatal(v)
	}
	c.add(rsample(0, 0))
	c.add(rsample(0, 0))
	v := c.view(true)
	if v.LiveReset || v.Ah != 50.0/1800 || v.Wh != 159.0/1800 || v.Last.A != 0 || v.StopUnconfirmed || len(v.Points) == 0 {
		t.Fatal(v)
	}
	if err := c.stop(); err != nil || len(c.p.(*resetPort).sent) != 1 {
		t.Fatal("idle STOP must not clear", err)
	}
}
func TestCompletedCycleRetainsResult(t *testing.T) {
	c := testResetController()
	e, err := simulate()
	if err != nil {
		t.Fatal(err)
	}
	c.e = e
	c.add(zeroSample())
	v := c.view(true)
	if v.Running || v.LiveReset || v.Ah != e.Ah || v.Wh != e.Wh || v.Ah <= 0 || len(v.Results) != 3 || len(v.Points) == 0 {
		t.Fatal(v)
	}
	for _, r := range v.Results {
		if r.StartV == nil || r.EndV == nil || r.StartAt.IsZero() || r.EndAt.Before(r.StartAt) {
			t.Fatal(r)
		}
	}
}
func TestClearArchiveAndHardwareAck(t *testing.T) {
	testDir(t)
	c := testResetController()
	addObservedDischarge(c)
	c.add(rsample(0, 0))
	if err := c.reset(); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(c.p.(*resetPort).sent[0], []byte{0xfa, 8, 0, 0, 0, 0, 0, 0, 8, 0xf8}) {
		t.Fatal("original frame")
	}
	c.add(rsample(0, 0))
	c.add(rsample(0, 0))
	if !c.resetPending || !c.view(false).HasPoints {
		t.Fatal("nonzero counters cleared")
	}
	c.add(zeroSample())
	if !c.resetPending {
		t.Fatal("one zero")
	}
	c.add(zeroSample())
	v := c.view(true)
	if v.ResetPending || v.HasPoints || v.Ah != 0 || v.Wh != 0 || v.State != "Bereit" || !v.Connected {
		t.Fatal(v)
	}
	dir, err := measurementDir()
	if err != nil {
		t.Fatal(err)
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*_Archiv.csv"))
	if len(files) != 1 {
		t.Fatal(files)
	}
	b, err := os.ReadFile(files[0])
	if err != nil || !strings.Contains(string(b), "0.027778") {
		t.Fatal(err, string(b))
	}
	c.add(zeroSample())
	if c.view(false).HasPoints {
		t.Fatal("idle graph repopulated")
	}
}
func TestClearTimeout(t *testing.T) {
	testDir(t)
	c := testResetController()
	c.add(rsample(0, 0))
	if err := c.reset(); err != nil {
		t.Fatal(err)
	}
	c.resetTimeout(c.resetAt.Add(16 * time.Second))
	v := c.view(false)
	if v.ResetPending || v.LiveReset || !v.HasPoints || v.Ah != 0 {
		t.Fatal(v)
	}
	c.add(zeroSample())
	c.add(zeroSample())
	if v := c.view(false); !v.HasPoints || v.Ah != 0 {
		t.Fatal("late clear")
	}
}
func TestClearSendFailure(t *testing.T) {
	testDir(t)
	c := testResetController()
	c.add(rsample(0, 0))
	c.p.(*resetPort).fail = true
	if c.reset() == nil {
		t.Fatal("expected error")
	}
	v := c.view(false)
	if v.ResetPending || v.LiveReset || !v.HasPoints || v.Ah != 0 {
		t.Fatal(v)
	}
}
func TestClearRefusesRunningOrStale(t *testing.T) {
	c := testResetController()
	c.add(rsample(10, 50))
	if c.reset() == nil || len(c.p.(*resetPort).sent) != 0 {
		t.Fatal("active clear")
	}
	s := rsample(0, 0)
	s.At = time.Now().Add(-10 * time.Second)
	c.add(s)
	if c.reset() == nil || c.view(false).Last != nil {
		t.Fatal("stale clear")
	}
	e, _ := simulate()
	e.Running = true
	e.State = "Ruhepause"
	e.Index = 1
	c.e = e
	c.last = &Sample{At: time.Now(), Product: 10, V: 3.3}
	if c.reset() == nil || !c.e.Running {
		t.Fatal("pause clear")
	}
}
func TestNewTestResetsAndArchives(t *testing.T) {
	testDir(t)
	c := testResetController()
	e, err := simulate()
	if err != nil {
		t.Fatal(err)
	}
	c.e = e
	c.add(rsample(0, 0))
	if err := c.start(Plan{50, 3.65, 5, 50, 2.5, 0, 48, 1}, "cycle"); err != nil {
		t.Fatal(err)
	}
	defer c.closeLog()
	v := c.view(true)
	if v.Ah != 0 || v.Wh != 0 || len(v.Points) != 0 || len(v.Results) != 0 || !v.Running || v.PhaseStartV == nil || *v.PhaseStartV != 3.18 {
		t.Fatal(v)
	}
	dir, err := measurementDir()
	if err != nil {
		t.Fatal(err)
	}
	fs, _ := filepath.Glob(filepath.Join(dir, "*_Archiv_Ergebnis.csv"))
	if len(fs) != 1 {
		t.Fatal(fs)
	}
	b, _ := os.ReadFile(fs[0])
	if !strings.Contains(string(b), "Startspannung_V_Leerlauf") || !strings.Contains(string(b), "Endspannung_V_letzter_Aktivwert") {
		t.Fatal(string(b))
	}
}
func TestAbortRetainsLastLoadedVoltage(t *testing.T) {
	testDir(t)
	c := testResetController()
	c.add(rsample(0, 0))
	if err := c.start(Plan{50, 3.65, 5, 50, 2.5, 0, 48, 1}, "discharge"); err != nil {
		t.Fatal(err)
	}
	s := rsample(10, 50)
	s.V = 3.1
	c.add(s)
	s.At = s.At.Add(time.Second)
	s.V = 3.05
	c.add(s)
	if err := c.stop(); err != nil {
		t.Fatal(err)
	}
	c.add(zeroSample())
	c.add(zeroSample())
	v := c.view(true)
	if v.Ah <= 0 || len(v.Results) != 1 || v.LiveReset || v.Results[0].Status != "Abgebrochen" || *v.Results[0].StartV != 3.18 || *v.Results[0].EndV != 3.05 {
		t.Fatal(v)
	}
}
func TestVoltageUnknownBeforeActivation(t *testing.T) {
	e, n, _, _, send := setup(t)
	e.abort(n.Add(time.Second), "abbruch", send)
	if len(e.Results) != 1 || e.Results[0].StartV == nil || e.Results[0].EndV != nil {
		t.Fatal(e.Results)
	}
}

func TestMonitorCountersRetainedOnHardwareZero(t *testing.T) {
	testDir(t)
	c := testResetController()
	addObservedDischarge(c)
	c.add(zeroSample())
	c.add(zeroSample())
	if v := c.view(false); v.Ah != 50.0/1800 || v.Wh != 159.0/1800 {
		t.Fatal(v)
	}
	if err := c.reset(); err != nil {
		t.Fatal(err)
	}
	c.add(zeroSample())
	if v := c.view(false); v.Ah != 50.0/1800 || !v.ResetPending {
		t.Fatal(v)
	}
	c.add(zeroSample())
	if v := c.view(false); v.Ah != 0 || v.ResetPending {
		t.Fatal(v)
	}
}

func TestClearUnexpectedActivityStops(t *testing.T) {
	testDir(t)
	c := testResetController()
	c.add(rsample(0, 0))
	if err := c.reset(); err != nil {
		t.Fatal(err)
	}
	c.add(rsample(10, 50))
	v := c.view(false)
	sent := c.p.(*resetPort).sent
	if v.ResetPending || v.LiveReset || !v.StopUnconfirmed || len(sent) != 2 || sent[1][1] != 2 {
		t.Fatal(v, sent)
	}
	b, e := os.ReadFile(c.clearTrace)
	if e != nil || !strings.Contains(string(b), "TX FA 08") || !strings.Contains(string(b), "STOPP-Versuch") {
		t.Fatal(e, string(b))
	}
}
func TestClearCanBeStopped(t *testing.T) {
	testDir(t)
	c := testResetController()
	c.add(rsample(0, 0))
	if err := c.reset(); err != nil {
		t.Fatal(err)
	}
	if err := c.stop(); err != nil {
		t.Fatal(err)
	}
	if c.resetPending || !c.stopUnconfirmed || c.p.(*resetPort).sent[1][1] != 2 {
		t.Fatal(c.view(false))
	}
}
