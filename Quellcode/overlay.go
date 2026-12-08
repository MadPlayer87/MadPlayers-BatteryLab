package main

import "math"

// Original-style current axis displays magnitude; signed values remain in CSV
// and the four-panel view. The axes are independently scaled from zero.
func overlayCurrent(p Point) float64 { return math.Abs(p.A) }

func overlayAxis(maximum, fallback float64) float64 {
	if maximum <= 0 || math.IsNaN(maximum) || math.IsInf(maximum, 0) {
		return fallback
	}
	// Leave 5% headroom; choose five evenly spaced, readable major divisions.
	raw := maximum * 1.05 / 5
	exp := math.Pow(10, math.Floor(math.Log10(raw)))
	for _, s := range []float64{1, 1.2, 1.5, 2, 2.5, 3, 4, 5, 6, 8, 10} {
		if s*exp >= raw {
			return 5 * s * exp
		}
	}
	return maximum * 1.1
}
func overlayLimits(points []Point) (float64, float64) {
	v, a := 0., 0.
	for _, p := range points {
		v = math.Max(v, p.V)
		a = math.Max(a, overlayCurrent(p))
	}
	return overlayAxis(v, 5), overlayAxis(a, 50)
}
