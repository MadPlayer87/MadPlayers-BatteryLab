package main

import (
	"math"
	"testing"
)

func TestOverlayLimits(t *testing.T) {
	v, a := overlayLimits([]Point{{V: 3.65, A: 10}, {V: 2.5, A: -50}})
	if v < 3.65 || a < 50 || v > 6 || a > 65 {
		t.Fatalf("limits %v %v", v, a)
	}
	if overlayCurrent(Point{A: -50}) != 50 {
		t.Fatal("current magnitude")
	}
	v, a = overlayLimits(nil)
	if v != 5 || a != 50 {
		t.Fatal("empty fallback")
	}
	for _, n := range []float64{.001, .3, 1, 3.65, 50, 1000} {
		x := overlayAxis(n, 5)
		if x < n || math.IsNaN(x) || math.IsInf(x, 0) {
			t.Fatalf("axis %v %v", n, x)
		}
	}
}
func TestOverlayPhaseRange(t *testing.T) {
	e, err := simulateCycles(2)
	if err != nil {
		t.Fatal(err)
	}
	for i := range e.Phases {
		p, _ := graphPoints(e.Points, e.Phases, i, 12000)
		v, a := overlayLimits(p)
		for _, q := range p {
			if q.V > v || overlayCurrent(q) > a || q.Phase != i {
				t.Fatal("phase range")
			}
		}
	}
}
