package main

import "testing"

func TestGraphAxesNominal(t *testing.T) {
	p := Plan{ChargeA: 50, DischargeA: 50, ChargeV: 3.65, DischargeV: 2.5}
	a := graphAxes([]Point{{V: 3.3, A: 50}, {V: 2.5, A: -50}}, p, nil, -1)
	if a.VMin != 2.5 || a.VMax != 3.65 || a.AMax != 50 || a.SignedMin != -50 || a.SignedMax != 50 {
		t.Fatal(a)
	}
}
func TestGraphAxesOtherPlanAndOvershoot(t *testing.T) {
	p := Plan{ChargeA: 10, DischargeA: 20, ChargeV: 4.2, DischargeV: 3}
	a := graphAxes([]Point{{V: 2.91, A: -21.1}, {V: 4.24, A: 10}}, p, nil, -1)
	if a.VMin > 2.91 || a.VMax < 4.24 || a.AMax != 22 || a.SignedMin != -22 || a.SignedMax != 10 {
		t.Fatal(a)
	}
}
func TestGraphAxesSelectedPhase(t *testing.T) {
	p := Plan{ChargeA: 10, DischargeA: 20, ChargeV: 4.2, DischargeV: 3}
	phases := []Phase{{Mode: "charge", A: 10}, {Mode: "discharge", A: 20}}
	a := graphAxes([]Point{{V: 3.8, A: 9}}, p, phases, 0)
	if a.AMax != 10 || a.SignedMin != 0 || a.SignedMax != 10 {
		t.Fatal(a)
	}
	a = graphAxes([]Point{{V: 3.1, A: -19}}, p, phases, 1)
	if a.AMax != 20 || a.SignedMin != -20 || a.SignedMax != 0 {
		t.Fatal(a)
	}
}
func TestGraphDecimationPreservesExtrema(t *testing.T) {
	pts := make([]Point, 1000)
	for i := range pts {
		pts[i] = Point{T: float64(i), V: 3.3, A: 50}
	}
	pts[501].V = 3.72
	pts[502].A = -61
	out := sampleGraph(pts, 0, 100, true)
	v, a := false, false
	for _, p := range out {
		v = v || p.V == 3.72
		a = a || p.A == -61
	}
	if !v || !a {
		t.Fatal("extrema missing")
	}
}
