package main

import "fmt"

func phaseLabel(p Phase, i int) string {
	return fmt.Sprintf("%02d | %s (Zyklus %d)", i+1, p.Name, p.Round)
}

// Select the complete series first. Controller sample slices are append-only:
// published elements are never mutated or reused, so a length-limited snapshot
// can be read after releasing the controller lock. Selected phases are copied.
func graphSource(points []Point, phases []Phase, phase int) ([]Point, float64, string) {
	label := "Gesamtübersicht"
	origin := 0.
	if phase >= 0 && phase < len(phases) {
		label = phaseLabel(phases[phase], phase)
		var filtered []Point
		for _, p := range points {
			if p.Phase == phase {
				filtered = append(filtered, p)
			}
		}
		points = filtered
		if len(points) > 0 {
			origin = points[0].T
		}
	}
	return points[:len(points):len(points)], origin, label
}

// Downsample only the drawing, not the mouse lookup. Rebase selected phases.
func sampleGraph(points []Point, origin float64, limit int, preserve ...bool) []Point {
	if len(points) == 0 {
		return nil
	}
	step := 1
	if limit > 1 && len(points) > limit {
		step = (len(points) + limit - 1) / limit
	}
	keep := map[int]bool{}
	if step > 1 && len(preserve) > 0 && preserve[0] {
		// Keep local extrema of voltage and signed current, not just evenly spaced samples.
		step *= 5
		for i := 0; i < len(points); i += step {
			j := i + step
			if j > len(points) {
				j = len(points)
			}
			vlo, vhi, alo, ahi := i, i, i, i
			for k := i + 1; k < j; k++ {
				if points[k].V < points[vlo].V {
					vlo = k
				}
				if points[k].V > points[vhi].V {
					vhi = k
				}
				if points[k].A < points[alo].A {
					alo = k
				}
				if points[k].A > points[ahi].A {
					ahi = k
				}
			}
			keep[vlo], keep[vhi], keep[alo], keep[ahi] = true, true, true, true
		}
	}
	out := make([]Point, 0, len(points)/step+1)
	for i, p := range points {
		if keep[i] || i%step == 0 || i == len(points)-1 || (i > 0 && p.Phase != points[i-1].Phase) || (i+1 < len(points) && p.Phase != points[i+1].Phase) {
			p.T -= origin
			out = append(out, p)
		}
	}
	return out
}

func graphPoints(points []Point, phases []Phase, phase, limit int) ([]Point, string) {
	source, origin, label := graphSource(points, phases, phase)
	return sampleGraph(source, origin, limit), label
}
