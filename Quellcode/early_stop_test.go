package main

import (
	"testing"
	"time"
)

func rampStop(t *testing.T, mode string, peakA, peakV, idleV float64) (*Engine, Sample, time.Time, *[]byte, func([]byte) error) {
	t.Helper()
	n := time.Now()
	s := Sample{At: n, Product: 10, V: 3.40}
	e := &Engine{}
	cmds := []byte{}
	send := func(b []byte) error { cmds = append(cmds, b[1]); return nil }
	if err := e.start(Plan{50, 3.65, 5, 50, 2.5, 5, 48, 1}, mode, s, n, send); err != nil {
		t.Fatal(err)
	}
	s.Mode = 12
	s.SetA = 50
	s.SetV = 3.65
	s.A = peakA
	s.V = peakV
	s.At = n.Add(time.Second)
	e.add(s, send)
	s.Mode = 0
	s.A = 0
	s.V = idleV
	s.At = n.Add(2 * time.Second)
	e.add(s, send)
	return e, s, n, &cmds, send
}
func earlyConfirm(t *testing.T) (*Engine, Sample, time.Time, *[]byte, func([]byte) error) {
	t.Helper()
	e, s, n, c, send := rampStop(t, "cycle", 21, 3.66, 3.40)
	if e.State != earlyCheckState || len(*c) != 2 || (*c)[1] != 2 {
		t.Fatal(e.State, *c)
	}
	s.At = n.Add(3 * time.Second)
	e.add(s, send)
	if e.State != earlyCheckState {
		t.Fatal(e.State)
	}
	s.At = n.Add(4 * time.Second)
	e.add(s, send)
	if e.State != earlyDecisionState || !e.Running || e.Index != 0 {
		t.Fatal(e.State, e.Index)
	}
	return e, s, n, c, send
}
func TestEarlyChargeStopContinue(t *testing.T) {
	e, s, n, c, send := earlyConfirm(t)
	// No next start while waiting for an operator, including a zero-rest plan.
	e.Plan.RestMin = 0
	e.tick(s.At, send)
	if len(*c) != 2 {
		t.Fatal(*c)
	}
	if err := e.reviewEarly(s.At, e.EarlyStop.DecisionAt, true, send); err != nil {
		t.Fatal(err)
	}
	if e.Index != 1 || e.State != "Ruhepause" || len(*c) != 2 || e.Results[0].Status != earlyResult || prechargeKnown(append(e.Results, Result{}), 1) {
		t.Fatal(e.State, e.Results, *c)
	}
	if e.Results[0].Duration != time.Second {
		t.Fatal(e.Results[0].Duration)
	}
	e.tick(n.Add(5*time.Second), send)
	if (*c)[2] != 1 || e.Phases[e.Index].Mode != "discharge" {
		t.Fatal(*c)
	}
}
func TestEarlyChargeStopAbort(t *testing.T) {
	e, s, _, c, send := earlyConfirm(t)
	if err := e.reviewEarly(s.At, e.EarlyStop.DecisionAt, false, send); err != nil {
		t.Fatal(err)
	}
	if e.Running || e.State != "Abbruch" || (*c)[len(*c)-1] != 2 {
		t.Fatal(e.State, *c)
	}
}
func TestEarlyChargeStopRejectCases(t *testing.T) {
	for _, x := range []struct {
		mode       string
		a, v, idle float64
	}{{"cycle", 21, 3.5, 3.4}, {"cycle", 21, 3.681, 3.4}, {"charge", 21, 3.66, 3.4}} {
		e, _, _, _, _ := rampStop(t, x.mode, x.a, x.v, x.idle)
		if e.Running || e.State != "Abbruch" {
			t.Fatal(x, e.State)
		}
	}
}
func TestEarlyChargeStopUnsafeWhileWaiting(t *testing.T) {
	for _, kind := range []string{"current", "active", "voltage", "product", "timeout", "stale"} {
		e, s, n, c, send := earlyConfirm(t)
		d := e.EarlyStop.DecisionAt
		s.At = n.Add(5 * time.Second)
		switch kind {
		case "current":
			s.A = .5
		case "active":
			s.Mode = 12
		case "voltage":
			s.V = 3.68
		case "product":
			s.Product = 11
		case "timeout":
			e.tick(n.Add(15*time.Second), send)
		case "stale":
			if e.reviewEarly(n.Add(11*time.Second), d, true, send) == nil {
				t.Fatal("accepted stale")
			}
			continue
		}
		if kind != "timeout" {
			e.add(s, send)
		}
		if e.Running || e.reviewEarly(s.At, d, true, send) == nil || (*c)[len(*c)-1] != 2 {
			t.Fatal(kind, e.State, *c)
		}
	}
}
func TestEarlyChargeStopConfirmationTimeout(t *testing.T) {
	e, _, n, c, send := rampStop(t, "cycle", 21, 3.66, 3.4)
	e.tick(n.Add(7*time.Second), send)
	if e.Running || (*c)[len(*c)-1] != 2 {
		t.Fatal(e.State, *c)
	}
}

// Regression: a near-full cell reaches full CC current, then the tester stops
// at voltage without ever providing a confirmed CV end-current measurement.
func TestEarlyStopAfterFullCurrent(t *testing.T) {
	for _, a := range []float64{47.5, 49.9, 50} {
		e, s, n, c, send := rampStop(t, "cycle", a, 3.66, 3.4)
		if e.State != earlyCheckState || len(*c) != 2 || (*c)[1] != 2 {
			t.Fatal(a, e.State, *c)
		}
		for i := 3; i <= 4; i++ {
			s.At = n.Add(time.Duration(i) * time.Second)
			e.add(s, send)
		}
		if e.State != earlyDecisionState || e.EarlyStop.PeakA != a {
			t.Fatal(a, e.State, e.EarlyStop)
		}
		e.Plan.RestMin = 0
		e.tick(s.At, send)
		if len(*c) != 2 {
			t.Fatal("automatic continuation", *c)
		}
		if err := e.reviewEarly(s.At, e.EarlyStop.DecisionAt, true, send); err != nil {
			t.Fatal(err)
		}
		if e.State != "Ruhepause" || e.Results[0].Status != earlyResult {
			t.Fatal(e.State, e.Results)
		}
		e.tick(s.At.Add(time.Second), send)
		if len(*c) != 3 || (*c)[2] != 1 {
			t.Fatal(*c)
		}
	}
}

func TestEarlyStopExtendedWindowAndFreshVoltage(t *testing.T) {
	for _, tc := range []struct {
		name           string
		seconds        int
		recentV, idleV float64
		accept         bool
	}{
		{"50A after 90s", 90, 3.66, 3.40, true},
		{"near cutoff before idle", 120, 3.635, 3.40, true},
		{"idle at cutoff", 120, 3.60, 3.65, true},
		{"old voltage peak only", 120, 3.55, 3.40, false},
		{"above review limit", 90, 3.681, 3.40, false},
		{"after review window", 301, 3.66, 3.40, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			n := time.Now()
			s := Sample{At: n, Product: 10, V: 3.40}
			e := &Engine{}
			cmds := []byte{}
			send := func(b []byte) error { cmds = append(cmds, b[1]); return nil }
			if err := e.start(Plan{50, 3.65, 5, 50, 2.5, 5, 48, 1}, "cycle", s, n, send); err != nil {
				t.Fatal(err)
			}
			s.Mode = 12
			s.SetA = 50
			s.SetV = 3.65
			s.A = 50
			for i := 1; i < tc.seconds; i++ {
				s.At = n.Add(time.Duration(i) * time.Second)
				s.V = 3.55
				if i == 5 {
					s.V = 3.65
				}
				if i == tc.seconds-1 {
					s.V = tc.recentV
				}
				e.add(s, send)
			}
			s.Mode = 0
			s.A = 0
			s.V = tc.idleV
			s.At = n.Add(time.Duration(tc.seconds) * time.Second)
			e.add(s, send)
			if tc.accept {
				if e.State != earlyCheckState || len(cmds) != 2 || cmds[1] != 2 {
					t.Fatal(e.State, cmds)
				}
			} else if e.State != "Abbruch" || e.Running {
				t.Fatal(e.State, cmds)
			}
		})
	}
}
