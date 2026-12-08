package main

import (
	"fmt"
	"math"
	"time"
)

// Runs the identical cycle engine with a deterministic virtual cell; no serial IO.
func simulate() (Engine, error) { return simulateCycles(1) }
func simulateCycles(n int) (Engine, error) {
	p := Plan{5, 3.65, .5, 10, 2.8, .1, 48, n}
	t := time.Now()
	s := Sample{At: t, Product: 10, V: 3.2}
	var e Engine
	var command byte
	send := func(b []byte) error { command = b[1]; return nil }
	if err := e.start(p, "cycle", s, t, send); err != nil {
		return e, err
	}
	step := 0
	for i := 0; i < 10000 && e.Running; i++ {
		t = t.Add(2 * time.Second)
		s.At = t
		phase := e.Phases[e.Index]
		if e.State == "Ruhepause" || command == 2 {
			s.Mode = 0
			s.A = 0
			step = 0
		} else {
			step++
			x := math.Min(1, float64(step)/180)
			s.SetA = phase.A
			s.SetV = phase.V
			if command == 0x21 {
				s.Mode = 12
				s.V = 3.12 + .53*math.Min(1, x*1.6)
				s.A = phase.A
				if x > .65 {
					s.A = math.Max(.25, phase.A*(1-x)/.35)
				}
			} else if command == 1 {
				s.Mode = 10
				s.V = 3.55 - .77*math.Pow(x, 3)
				s.A = phase.A
			}
		}
		e.add(s, send)
		e.tick(t, send)
	}
	if e.State != "Fertig" {
		return e, fmt.Errorf("Simulation fehlgeschlagen: %s", e.Note)
	}
	return e, nil
}
