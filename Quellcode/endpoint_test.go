package main

import (
	"testing"
	"time"
)

func chargeAtCutoff(t *testing.T, a float64) (*Engine, time.Time, Sample, *[]byte, func([]byte) error) {
	t.Helper()
	n := time.Now()
	s := Sample{At: n, Product: 10, V: 3.292}
	e := &Engine{}
	cmds := []byte{}
	send := func(b []byte) error { cmds = append(cmds, b[1]); return nil }
	if err := e.start(Plan{50, 3.65, 5, 50, 2.5, 5, 48, 1}, "cycle", s, n, send); err != nil {
		t.Fatal(err)
	}
	s.Mode = 12
	s.SetA = 50
	s.SetV = 3.65
	s.A = 49.99
	s.At = n.Add(time.Second)
	e.add(s, send)
	s.V = 3.651
	s.A = a
	s.At = n.Add(2 * time.Second)
	e.add(s, send)
	return e, n, s, &cmds, send
}
func TestEndpointResidualThenIdle(t *testing.T) {
	e, n, s, cmds, send := chargeAtCutoff(t, 5.17)
	s.Mode = 0
	s.A = 5
	s.At = n.Add(3 * time.Second)
	e.add(s, send)
	if !e.Running || e.State != "Stoppbestätigung" || (*cmds)[1] != 2 || e.IdleCount != 0 {
		t.Fatal(e.State, *cmds, e.Note)
	}
	if e.Points[len(e.Points)-1].A != 5 {
		t.Fatal("residual measurement hidden")
	}
	s.A = .03
	s.At = n.Add(4 * time.Second)
	e.add(s, send)
	if e.Index != 0 {
		t.Fatal("premature advance")
	}
	s.A = 0
	s.At = n.Add(5 * time.Second)
	e.add(s, send)
	if e.State != "Ruhepause" || e.Index != 1 || e.Results[0].Status != "Abgeschlossen" || *e.Results[0].EndV != 3.651 {
		t.Fatal(e.State, e.Results)
	}
	e.tick(s.At, send)
	if len(*cmds) != 2 {
		t.Fatal("no start during rest", *cmds)
	}
	// Keep fresh idle telemetry throughout the rest before next phase.
	s.At = s.At.Add(5 * time.Minute)
	e.add(s, send)
	e.tick(s.At, send)
	if e.State != "Startbestätigung" || (*cmds)[2] != 1 {
		t.Fatal(e.State, *cmds)
	}
}
func TestEndpointResidualPersistent(t *testing.T) {
	e, n, s, cmds, send := chargeAtCutoff(t, 5.01)
	s.Mode = 0
	s.A = 5
	s.At = n.Add(3 * time.Second)
	e.add(s, send)
	s.At = n.Add(8 * time.Second)
	e.add(s, send)
	if e.Running || e.State != "Abbruch" || (*cmds)[len(*cmds)-1] != 2 || e.Results[0].Status != "Abgebrochen" {
		t.Fatal(e.State, *cmds)
	}
}
func TestEndpointResidualTimeoutWithoutFrames(t *testing.T) {
	e, n, s, cmds, send := chargeAtCutoff(t, 5.01)
	s.Mode = 0
	s.A = 5
	s.At = n.Add(3 * time.Second)
	e.add(s, send)
	e.tick(n.Add(8*time.Second), send)
	if e.Running || (*cmds)[len(*cmds)-1] != 2 {
		t.Fatal(e.State, *cmds)
	}
}
func TestEndpointResidualTooHigh(t *testing.T) {
	e, n, s, cmds, send := chargeAtCutoff(t, 5.01)
	s.Mode = 0
	s.A = 30
	s.At = n.Add(3 * time.Second)
	e.add(s, send)
	if e.Running || (*cmds)[1] != 2 {
		t.Fatal(e.State, *cmds)
	}
}
func TestEndpointResidualUnexpectedStop(t *testing.T) {
	e, n, s, cmds, send := chargeAtCutoff(t, 20)
	s.Mode = 0
	s.A = 5
	s.At = n.Add(3 * time.Second)
	e.add(s, send)
	if e.Running || (*cmds)[1] != 2 {
		t.Fatal(e.State, *cmds)
	}
}
func TestEndpointResidualInterruptedIdle(t *testing.T) {
	e, n, s, _, send := chargeAtCutoff(t, 5)
	s.Mode = 0
	s.A = 0
	s.At = n.Add(3 * time.Second)
	e.add(s, send)
	s.A = 1
	s.At = n.Add(4 * time.Second)
	e.add(s, send)
	if e.IdleCount != 0 {
		t.Fatal(e.IdleCount)
	}
	s.A = 0
	s.At = n.Add(5 * time.Second)
	e.add(s, send)
	if e.Index != 0 {
		t.Fatal("premature advance")
	}
	s.At = n.Add(6 * time.Second)
	e.add(s, send)
	if e.Index != 1 || e.State != "Ruhepause" {
		t.Fatal(e.State)
	}
}
func TestEndpointResidualReactivation(t *testing.T) {
	e, n, s, cmds, send := chargeAtCutoff(t, 5)
	s.Mode = 0
	s.A = 5
	s.At = n.Add(3 * time.Second)
	e.add(s, send)
	s.Mode = 12
	s.At = n.Add(4 * time.Second)
	e.add(s, send)
	if e.Running || (*cmds)[len(*cmds)-1] != 2 {
		t.Fatal(e.State, *cmds)
	}
}

func TestDischargeEndpointResidual(t *testing.T) {
	n := time.Now()
	s := Sample{At: n, Product: 10, V: 3.3}
	e := &Engine{}
	cmds := []byte{}
	send := func(b []byte) error { cmds = append(cmds, b[1]); return nil }
	if err := e.start(Plan{50, 3.65, 5, 50, 2.5, 5, 48, 1}, "discharge", s, n, send); err != nil {
		t.Fatal(err)
	}
	s.Mode = 10
	s.SetA = 50
	s.SetV = 2.5
	s.A = 50
	s.At = n.Add(time.Second)
	e.add(s, send)
	s.V = 2.5
	s.At = n.Add(2 * time.Second)
	e.add(s, send)
	s.Mode = 0
	s.V = 2.65
	s.A = .3
	s.At = n.Add(3 * time.Second)
	e.add(s, send)
	if e.State != "Stoppbestätigung" || cmds[1] != 2 {
		t.Fatal(e.State, cmds)
	}
	s.A = 0
	s.At = n.Add(4 * time.Second)
	e.add(s, send)
	s.At = n.Add(5 * time.Second)
	e.add(s, send)
	if e.Running || e.State != "Fertig" || e.Results[0].Status != "Abgeschlossen" || *e.Results[0].EndV != 2.5 {
		t.Fatal(e.State, e.Results)
	}
}
func TestEndpointResidualOutsideVoltageLimit(t *testing.T) {
	e, n, s, cmds, send := chargeAtCutoff(t, 5)
	s.Mode = 0
	s.A = 5
	s.V = 3.8
	s.At = n.Add(3 * time.Second)
	e.add(s, send)
	if e.Running || (*cmds)[1] != 2 {
		t.Fatal(e.State, *cmds)
	}
}
func TestEndpointResidualDuringPause(t *testing.T) {
	e, n, s, cmds, send := chargeAtCutoff(t, 5)
	s.Mode = 0
	s.A = 0
	s.At = n.Add(3 * time.Second)
	e.add(s, send)
	s.At = n.Add(4 * time.Second)
	e.add(s, send)
	s.A = .2
	s.At = n.Add(5 * time.Second)
	e.add(s, send)
	if e.Running || (*cmds)[len(*cmds)-1] != 2 {
		t.Fatal(e.State, *cmds)
	}
}
