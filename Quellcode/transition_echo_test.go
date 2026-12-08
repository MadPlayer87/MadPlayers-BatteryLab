package main

import (
	"encoding/hex"
	"strings"
	"testing"
	"time"
)

// Regression using the actual measurement pattern from a YPSDZ: mode 0C
// followed by mode 02, with identical registers and a valid new checksum.
func echoFrame(t *testing.T, raw string, at time.Time) Sample {
	t.Helper()
	b, err := hex.DecodeString(strings.ReplaceAll(raw, " ", ""))
	if err != nil {
		t.Fatal(err)
	}
	s, err := decode(b)
	if err != nil {
		t.Fatal(err)
	}
	s.At = at
	return s
}

func reportedEcho(t *testing.T, transform func(*Sample)) (*Engine, Sample, *[]byte, func([]byte) error) {
	t.Helper()
	n := time.Now()
	start := Sample{At: n, Product: 10, V: 3.322}
	e := &Engine{}
	cmds := []byte{}
	send := func(b []byte) error { cmds = append(cmds, b[1]); return nil }
	if err := e.start(Plan{50, 3.65, 5, 50, 2.5, 5, 48, 1}, "cycle", start, n, send); err != nil {
		t.Fatal(err)
	}
	initial := echoFrame(t, "FA 0C 14 BF 0F 31 01 2A 04 0E 14 C8 01 7D 02 14 2A 24 F8", n.Add(2*time.Second))
	// Simulate fresh CC frames until the recorded near-cutoff readings.
	for i := 2; i <= 208; i += 2 {
		s := initial
		s.At = n.Add(time.Duration(i) * time.Second)
		s.V = 3.40
		if i == 208 {
			s.V = initial.V
		}
		e.add(s, send)
	}
	at := n.Add(211093 * time.Millisecond)
	s := echoFrame(t, "FA 0C 13 61 0F 42 01 2B 04 12 14 C8 01 7D 02 14 2A 93 F8", at)
	e.add(s, send)
	idle := echoFrame(t, "FA 02 13 61 0F 42 01 2B 04 12 14 C8 01 7D 02 14 2A 9D F8", at.Add(581600*time.Nanosecond))
	if transform != nil {
		transform(&idle)
	}
	e.add(idle, send)
	return e, idle, &cmds, send
}

func TestRecordedStopEchoRequiresFreshIdleAndOperator(t *testing.T) {
	e, s, c, send := reportedEcho(t, nil)
	if !e.Running || e.State != earlyCheckState || !e.EchoTransition || len(*c) != 2 || (*c)[1] != 2 || e.IdleCount != 0 {
		t.Fatal(e.State, e.Note, *c)
	}
	if e.Points[len(e.Points)-1].A != 46.57 {
		t.Fatal("raw current hidden")
	}
	t0 := s.At
	ah := e.Ah
	s.At = t0.Add(2 * time.Second)
	e.add(s, send) // a delayed repeat is not zero
	if e.IdleCount != 0 || e.State != earlyCheckState {
		t.Fatal(e.State, e.IdleCount)
	}
	s.A = 0
	s.V = 3.35
	s.At = t0.Add(4 * time.Second)
	e.add(s, send)
	s.At = s.At.Add(time.Millisecond)
	e.add(s, send) // same reception batch cannot confirm
	if e.IdleCount != 1 || e.State != earlyCheckState {
		t.Fatal(e.State, e.IdleCount)
	}
	s.At = t0.Add(6 * time.Second)
	e.add(s, send)
	if e.State != earlyDecisionState || !e.Running || e.Index != 0 || len(*c) != 2 || e.Ah != ah {
		t.Fatal(e.State, e.Note, *c)
	}
	e.Plan.RestMin = 0
	e.tick(s.At, send)
	if len(*c) != 2 {
		t.Fatal("automatic continuation", *c)
	}
	if err := e.reviewEarly(s.At, e.EarlyStop.DecisionAt, true, send); err != nil {
		t.Fatal(err)
	}
	if e.State != "Ruhepause" || e.Results[0].Status != earlyResult || *e.Results[0].EndV != 3.666 {
		t.Fatal(e.State, e.Results)
	}
	e.tick(s.At.Add(time.Second), send)
	if len(*c) != 3 || (*c)[2] != 1 {
		t.Fatal(*c)
	}
}

func TestRecordedStopEchoFaults(t *testing.T) {
	for _, kind := range []string{"persistent", "timeout", "rising", "reactivated", "voltage", "after-zero", "changed-register", "not-echo"} {
		t.Run(kind, func(t *testing.T) {
			var change func(*Sample)
			if kind == "changed-register" {
				change = func(s *Sample) { s.Ah += .01 }
			}
			if kind == "not-echo" {
				change = func(s *Sample) { s.A = 40 }
			}
			e, s, c, send := reportedEcho(t, change)
			at := s.At
			if change == nil {
				switch kind {
				case "persistent":
					for i := 2; i <= 8; i += 2 {
						s.At = at.Add(time.Duration(i) * time.Second)
						e.add(s, send)
					}
				case "timeout":
					e.tick(at.Add(8*time.Second), send)
				case "rising":
					s.A += .2
					s.At = at.Add(time.Second)
					e.add(s, send)
				case "reactivated":
					s.Mode = 12
					s.At = at.Add(time.Second)
					e.add(s, send)
				case "voltage":
					s.V = 3.68
					s.At = at.Add(time.Second)
					e.add(s, send)
				case "after-zero":
					s.A = 0
					s.At = at.Add(time.Second)
					e.add(s, send)
					s.A = .5
					s.At = at.Add(2 * time.Second)
					e.add(s, send)
				}
			}
			if e.Running || e.State != "Abbruch" || (*c)[len(*c)-1] != 2 {
				t.Fatal(e.State, e.Note, *c)
			}
			for _, cmd := range (*c)[1:] {
				if cmd != 2 {
					t.Fatal("unexpected command", *c)
				}
			}
		})
	}
}

func TestDischargeCutoffEchoThenIdle(t *testing.T) {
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
	s.Mode = 2
	s.At = s.At.Add(time.Millisecond)
	e.add(s, send)
	if e.State != "Stoppbestätigung" || !e.EchoTransition || len(cmds) != 2 {
		t.Fatal(e.State, e.Note, cmds)
	}
	s.A = 0
	s.V = 2.65
	s.At = n.Add(4 * time.Second)
	e.add(s, send)
	s.At = n.Add(6 * time.Second)
	e.add(s, send)
	if e.State != "Fertig" || e.Results[0].Status != "Abgeschlossen" || *e.Results[0].EndV != 2.5 {
		t.Fatal(e.State, e.Results)
	}
}
