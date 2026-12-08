package main

import (
	"math"
	"testing"
	"time"
)

func TestCycleDemo(t *testing.T) {
	e, err := simulate()
	if err != nil {
		t.Fatal(err)
	}
	if len(e.Results) != 3 || e.Results[1].Phase.Mode != "discharge" || e.Results[2].Phase.Mode != "charge" {
		t.Fatal(e.Results)
	}
	for _, r := range e.Results {
		if r.Ah <= 0 || r.Wh <= 0 || r.Status != "Abgeschlossen" {
			t.Fatal(r)
		}
	}
	neg, pos := false, false
	for _, p := range e.Points {
		neg = neg || p.A < 0
		pos = pos || p.A > 0
	}
	if !neg || !pos {
		t.Fatal("missing signed current")
	}
}
func setup(t *testing.T) (*Engine, time.Time, Sample, *[]byte, func([]byte) error) {
	t.Helper()
	now := time.Now()
	s := Sample{At: now, Product: 10, V: 3.2}
	e := &Engine{}
	cmds := []byte{}
	send := func(b []byte) error { cmds = append(cmds, b[1]); return nil }
	if err := e.start(Plan{2, 3.65, .5, 2, 2.8, 0, 48, 1}, "cycle", s, now, send); err != nil {
		t.Fatal(err)
	}
	return e, now, s, &cmds, send
}
func TestUnexpectedStop(t *testing.T) {
	e, n, s, c, send := setup(t)
	s.Mode = 12
	s.SetA = 2
	s.SetV = 3.65
	s.A = 2
	s.At = n.Add(time.Second)
	e.add(s, send)
	s.Mode = 0
	s.A = 0
	s.At = n.Add(2 * time.Second)
	e.add(s, send)
	if e.Running || e.State != "Abbruch" || len(*c) != 1 {
		t.Fatal(e.State, *c)
	}
}
func TestNoData(t *testing.T) {
	e, n, _, c, send := setup(t)
	e.tick(n.Add(9*time.Second), send)
	if e.Running || (*c)[1] != 2 {
		t.Fatal(e.State, *c)
	}
}
func TestWrongMode(t *testing.T) {
	e, n, s, c, send := setup(t)
	s.Mode = 10
	s.SetA = 2
	s.SetV = 3.65
	s.A = 2
	s.At = n.Add(time.Second)
	e.add(s, send)
	if e.Running || (*c)[1] != 2 {
		t.Fatal(e.State, *c)
	}
}
func TestPlan(t *testing.T) {
	p := Plan{2, 3.65, .5, 2, 2.8, 0, 48, 2}
	if p.validate(10) != nil || len(makePhases(p, "cycle")) != 5 {
		t.Fatal(p)
	}
	p.EndA = math.NaN()
	if p.validate(10) == nil {
		t.Fatal("nan")
	}
}
func TestRepeatedCycles(t *testing.T) {
	e, err := simulateCycles(2)
	if err != nil || len(e.Results) != 5 {
		t.Fatal(err, e.Results)
	}
	if e.Results[3].Phase.Round != 2 || e.Results[3].Phase.Mode != "discharge" {
		t.Fatal(e.Results)
	}
}
func TestStartTimeout(t *testing.T) {
	e, n, s, c, send := setup(t)
	s.At = n.Add(10 * time.Second)
	e.add(s, send)
	e.tick(n.Add(16*time.Second), send)
	if e.Running || (*c)[len(*c)-1] != 2 {
		t.Fatal(e.State, *c)
	}
}
func TestStopConfirmation(t *testing.T) {
	e, n, s, c, send := setup(t)
	s.Mode = 12
	s.SetA = 2
	s.SetV = 3.65
	s.A = 2
	s.At = n.Add(time.Second)
	e.add(s, send)
	s.V = 3.65
	s.A = .4
	for i := 2; i <= 4; i++ {
		s.At = n.Add(time.Duration(i) * time.Second)
		e.add(s, send)
	}
	if e.State != "Stoppbestätigung" || (*c)[len(*c)-1] != 2 {
		t.Fatal(e.State, *c)
	}
	s.Mode = 0
	s.A = 0
	s.At = n.Add(5 * time.Second)
	e.add(s, send)
	e.tick(s.At, send)
	if e.Index != 0 {
		t.Fatal("premature advance")
	}
	s.At = n.Add(6 * time.Second)
	e.add(s, send)
	e.tick(s.At, send)
	if e.Index != 1 || (*c)[len(*c)-1] != 1 {
		t.Fatal(e.State, *c)
	}
}
