package main

import "math"

// GraphAxes describes presentation only; never used for control or safety.
type GraphAxes struct{ VMin, VMax, AMax, SignedMin, SignedMax float64 }

func graphAxes(points []Point, plan Plan, phases []Phase, selected int) GraphAxes {
	valid := func(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }
	lo, hi := plan.DischargeV, plan.ChargeV
	if !valid(lo) || !valid(hi) || lo < 0 || hi <= lo || hi == 0 {
		lo, hi = 2.5, 3.65
	}
	charge, discharge := plan.ChargeA, plan.DischargeA
	if !valid(charge) || charge <= 0 {
		charge = 50
	}
	if !valid(discharge) || discharge <= 0 {
		discharge = 50
	}
	positive, negative := charge, discharge
	if len(phases) > 0 {
		positive, negative = 0, 0
		for i, p := range phases {
			if selected >= 0 && selected < len(phases) && i != selected {
				continue
			}
			if !valid(p.A) || p.A <= 0 {
				continue
			}
			if p.Mode == "charge" {
				positive = math.Max(positive, p.A)
			}
			if p.Mode == "discharge" {
				negative = math.Max(negative, p.A)
			}
		}
		if positive == 0 && negative == 0 {
			positive, negative = charge, discharge
		}
	}
	for _, p := range points {
		if valid(p.V) {
			if p.V < lo {
				lo = math.Floor(p.V*20) / 20
			}
			if p.V > hi {
				hi = math.Ceil(p.V*20) / 20
			}
		}
		if valid(p.A) {
			if p.A > positive {
				positive = math.Ceil(p.A)
			}
			if -p.A > negative {
				negative = math.Ceil(-p.A)
			}
		}
	}
	if hi-lo < .001 {
		hi = lo + .05
	}
	return GraphAxes{lo, hi, math.Max(positive, negative), -negative, positive}
}

func (v View) axes() GraphAxes {
	if v.GraphAxes.VMax > v.GraphAxes.VMin && v.GraphAxes.AMax > 0 {
		return v.GraphAxes
	}
	return graphAxes(v.Points, Plan{}, v.Phases, -1)
}
