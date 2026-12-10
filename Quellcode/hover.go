package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Geometry shared by drawing, hit testing and the PNG renderer.
type graphPanel struct{ x, y, w, h int }
type plotBounds struct{ left, top, right, bottom int }

const phaseNavY = 252
const screenGraphTop = 287

// Reserve more log space on tall screens, while retaining graph space on tablets.
func resultPanelHeight(h int) int {
	if h >= 950 {
		return 170
	}
	if h >= 820 {
		return 145
	}
	return 118
}

func screenPanels(w, h int, combined bool) []graphPanel {
	x, start, end := 310, screenGraphTop, h-resultPanelHeight(h)-35
	ww := w - x - 12
	if combined {
		return []graphPanel{{x, start, ww, end - start}}
	}
	ch := (end - start - 18) / 4
	if ch < 55 {
		ch = 55
	}
	panels := make([]graphPanel, 4)
	for i := range panels {
		panels[i] = graphPanel{x, start + i*(ch+6), ww, ch}
	}
	return panels
}

func (p graphPanel) plot(combined bool) (plotBounds, bool) {
	if combined {
		return plotBounds{p.x + 72, p.y + 43, p.x + p.w - 72, p.y + p.h - 37}, p.w >= 300 && p.h >= 110
	}
	b := plotBounds{p.x + 65, p.y + 26, p.x + p.w - 14, p.y + p.h - 22}
	return b, b.right-b.left >= 10 && b.bottom-b.top >= 10
}

func (b plotBounds) contains(x, y int) bool {
	return x >= b.left && x <= b.right && y >= b.top && y <= b.bottom
}
func (b plotBounds) at(t, xmax float64) int {
	return b.left + int(math.Max(0, math.Min(1, t/xmax))*float64(b.right-b.left))
}

// Returns an actual sample, not an interpolation or a decimated plot vertex.
// Time in the returned Point uses the displayed phase-relative axis.
func nearestGraphPoint(points []Point, origin, t float64) (Point, bool) {
	if len(points) == 0 || math.IsNaN(t) || math.IsInf(t, 0) {
		return Point{}, false
	}
	absolute := t + origin
	i := sort.Search(len(points), func(i int) bool { return points[i].T >= absolute })
	if i == len(points) || (i > 0 && absolute-points[i-1].T <= points[i].T-absolute) {
		i--
	}
	p := points[i]
	p.T -= origin
	return p, true
}

func graphXMax(v View) float64 {
	if len(v.Points) == 0 {
		return 1
	}
	return math.Max(1, v.Points[len(v.Points)-1].T)
}

// Only the plotted data area is interactive; empty leading/trailing regions
// do not invent values. Two pixels of tolerance cover rounding at the ends.
func hoverAt(v View, panels []graphPanel, combined bool, mx, my int) (Point, bool) {
	if len(v.Points) == 0 || len(v.hoverPoints) == 0 {
		return Point{}, false
	}
	xmax := graphXMax(v)
	for _, panel := range panels {
		b, ok := panel.plot(combined)
		if !ok || !b.contains(mx, my) {
			continue
		}
		first, last := v.hoverPoints[0].T-v.hoverOrigin, v.hoverPoints[len(v.hoverPoints)-1].T-v.hoverOrigin
		if mx < b.at(first, xmax)-2 || mx > b.at(last, xmax)+2 {
			return Point{}, false
		}
		t := float64(mx-b.left) / float64(b.right-b.left) * xmax
		return nearestGraphPoint(v.hoverPoints, v.hoverOrigin, t)
	}
	return Point{}, false
}

func hoverTime(t float64) string {
	// Use floating-point hours rather than converting untrusted CSV timestamps
	// to a duration that could overflow. Values normally span seconds to days.
	t = math.Max(0, t)
	ms := math.Round(t * 1000)
	h := math.Floor(ms / 3600000)
	m := math.Floor(math.Mod(ms, 3600000) / 60000)
	s := math.Floor(math.Mod(ms, 60000) / 1000)
	return fmt.Sprintf("%02.0f:%02.0f:%02.0f,%03.0f", h, m, s, math.Mod(ms, 1000))
}
func hoverNumber(f string, value float64) string {
	return strings.ReplaceAll(fmt.Sprintf(f, value), ".", ",")
}
func hoverLines(p Point, phases []Phase) []string {
	phase := "Messung · Phase nicht erfasst"
	if p.Phase >= 0 && p.Phase < len(phases) {
		phase = phaseLabel(phases[p.Phase], p.Phase)
	} else if len(phases) > 0 {
		phase = "Pause / außerhalb der Messphase"
	}
	return []string{
		"Messpunkt · " + hoverTime(p.T), phase,
		"Spannung    " + hoverNumber("%.3f V", p.V),
		"Strom          " + hoverNumber("%+.2f A", p.A),
		"Leistung      " + hoverNumber("%+.2f W", p.V*p.A),
		"Kapazität     " + hoverNumber("%.3f Ah", p.Ah),
		"Energie        " + hoverNumber("%.3f Wh", p.Wh),
	}
}

// Position next to cursor, flip left/up at the edges, and keep the tooltip
// within the diagram area even when hovering over the bottom panel.
func hoverBox(area graphPanel, mx, my, w, h int) graphPanel {
	x, y := mx+18, my+18
	if x+w > area.x+area.w {
		x = mx - w - 18
	}
	if y+h > area.y+area.h {
		y = my - h - 18
	}
	if x < area.x {
		x = area.x
	}
	if y < area.y {
		y = area.y
	}
	if x+w > area.x+area.w {
		x = area.x + area.w - w
	}
	if y+h > area.y+area.h {
		y = area.y + area.h - h
	}
	return graphPanel{x, y, w, h}
}
