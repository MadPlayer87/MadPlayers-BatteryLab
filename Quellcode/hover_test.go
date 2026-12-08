package main

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
)

func hoverView(points []Point, phases []Phase, selected, limit int) View {
	raw, origin, label := graphSource(points, phases, selected)
	return View{Points: sampleGraph(raw, origin, limit), hoverPoints: raw, hoverOrigin: origin, GraphLabel: label, Phases: phases}
}
func TestHoverNearestSample(t *testing.T) {
	points := []Point{{T: 0, V: 3.2}, {T: 10, V: 3.3, A: -50}, {T: 20, V: 3.4}}
	for _, tt := range []struct{ at, want float64 }{{-1, 0}, {0, 0}, {4.9, 0}, {5, 0}, {5.1, 10}, {10, 10}, {15, 10}, {19, 20}, {25, 20}} {
		p, ok := nearestGraphPoint(points, 0, tt.at)
		if !ok || p.T != tt.want {
			t.Fatalf("at %v got %+v %v", tt.at, p, ok)
		}
	}
	if _, ok := nearestGraphPoint(nil, 0, 0); ok {
		t.Fatal("empty")
	}
	if _, ok := nearestGraphPoint(points, 0, math.NaN()); ok {
		t.Fatal("NaN")
	}
}
func TestHoverFullResolution(t *testing.T) {
	raw := make([]Point, 30001)
	for i := range raw {
		raw[i] = Point{T: float64(i), V: 3.2, A: -50, Phase: 0}
	}
	raw[15001].V = 2.777
	v := hoverView(raw, []Phase{{Name: "Entladen", Mode: "discharge", Round: 1}}, -1, 12000)
	for _, p := range v.Points {
		if p.T == 15001 {
			t.Fatal("expected sample skipped in drawing")
		}
	}
	p, ok := nearestGraphPoint(v.hoverPoints, v.hoverOrigin, 15001)
	if !ok || p.V != 2.777 {
		t.Fatalf("raw sample lost: %+v", p)
	}
	b, _ := json.Marshal(v)
	if strings.Contains(string(b), "2.777") || strings.Contains(string(b), "hoverPoints") {
		t.Fatal("raw points leaked into mobile JSON")
	}
}
func TestHoverPhaseOriginAndIsolation(t *testing.T) {
	raw := []Point{{T: 0, Phase: 0, V: 3.2}, {T: 9, Phase: 0, V: 3.65}, {T: 10, Phase: -1}, {T: 20, Phase: 1, V: 3.4, A: -50}, {T: 25, Phase: 1, V: 3.3, A: -50}, {T: 30, Phase: 1, V: 2.5, A: -50}, {T: 31, Phase: 2}}
	phases := []Phase{{Name: "Laden", Round: 1}, {Name: "Entladen", Round: 1}, {Name: "Wiederaufladen", Round: 1}}
	v := hoverView(raw, phases, 1, 2)
	if v.hoverOrigin != 20 || len(v.hoverPoints) != 3 || v.Points[0].T != 0 || v.Points[len(v.Points)-1].T != 10 {
		t.Fatalf("bad phase: %+v", v)
	}
	p, ok := nearestGraphPoint(v.hoverPoints, v.hoverOrigin, 5)
	if !ok || p.Phase != 1 || p.T != 5 || p.V != 3.3 {
		t.Fatalf("bad phase point %+v", p)
	}
	if raw[3].T != 20 {
		t.Fatal("mutated source")
	}
}
func TestHoverPanelHitTesting(t *testing.T) {
	v := hoverView([]Point{{T: 0, Phase: -1}, {T: 50, V: 3.3, A: -50, Phase: -1}, {T: 100, Phase: -1}}, nil, -1, 12000)
	for _, combined := range []bool{true, false} {
		panels := screenPanels(1400, 950, combined)
		for _, panel := range panels {
			b, valid := panel.plot(combined)
			if !valid {
				t.Fatal("invalid plot")
			}
			x, y := b.at(50, 100), (b.top+b.bottom)/2
			p, ok := hoverAt(v, panels, combined, x, y)
			if !ok || p.T != 50 || p.V != 3.3 {
				t.Fatalf("miss %v %+v", combined, p)
			}
			if _, ok := hoverAt(v, panels, combined, b.left-1, y); ok {
				t.Fatal("left axis should not hover")
			}
			if _, ok := hoverAt(v, panels, combined, x, b.top-1); ok {
				t.Fatal("header should not hover")
			}
		}
		if _, ok := hoverAt(View{}, panels, combined, 500, 500); ok {
			t.Fatal("empty data")
		}
	}
}
func TestHoverUnrecordedRange(t *testing.T) {
	v := hoverView([]Point{{T: 50}, {T: 100}}, nil, -1, 12000)
	panels := screenPanels(1400, 950, true)
	b, _ := panels[0].plot(true)
	if _, ok := hoverAt(v, panels, true, b.at(20, 100), b.top+5); ok {
		t.Fatal("blank range should not hover")
	}
	v = hoverView([]Point{{T: 0}}, nil, -1, 12000)
	if _, ok := hoverAt(v, panels, true, b.left+10, b.top+5); ok {
		t.Fatal("single point blank area")
	}
	if _, ok := hoverAt(v, panels, true, b.left, b.top+5); !ok {
		t.Fatal("single point should be accessible")
	}
}
func TestHoverBoxEdges(t *testing.T) {
	area := graphPanel{310, 211, 800, 400}
	for _, xy := range [][2]int{{310, 211}, {1110, 611}, {1100, 220}, {320, 610}, {710, 411}} {
		b := hoverBox(area, xy[0], xy[1], 280, 165)
		if b.x < area.x || b.y < area.y || b.x+b.w > area.x+area.w || b.y+b.h > area.y+area.h {
			t.Fatalf("box outside: %+v", b)
		}
	}
}
func TestHoverFormatting(t *testing.T) {
	p := Point{T: 3661.125, V: 3.18, A: -50.01, Ah: 194.61, Wh: 637.78, Phase: 0}
	lines := strings.Join(hoverLines(p, []Phase{{Name: "Entladen", Round: 1}}), "\n")
	for _, want := range []string{"01:01:01,125", "Entladen (Zyklus 1)", "3,180 V", "-50,01 A", "-159,03 W", "194,610 Ah", "637,780 Wh"} {
		if !strings.Contains(lines, want) {
			t.Fatalf("missing %s in %s", want, lines)
		}
	}
	if hoverTime(90061.9999) != "25:01:02,000" {
		t.Fatal(hoverTime(90061.9999))
	}
	if !strings.Contains(hoverLines(Point{Phase: -1}, nil)[1], "nicht erfasst") {
		t.Fatal("unknown phase")
	}
	if !strings.Contains(hoverLines(Point{Phase: -1}, []Phase{{Name: "Laden"}})[1], "Pause") {
		t.Fatal("pause")
	}
}
func TestHoverControllerSnapshot(t *testing.T) {
	var c Controller
	c.e.Points = make([]Point, 0, 4)
	c.e.Points = append(c.e.Points, Point{T: 0, V: 3.1}, Point{T: 1, V: 3.2})
	c.demo = true
	first := c.view(true)
	c.e.Points = append(c.e.Points, Point{T: 2, V: 3.3})
	second := c.view(true)
	if len(first.hoverPoints) != 2 || len(second.hoverPoints) != 3 {
		t.Fatal("snapshot changed")
	}
	p, ok := nearestGraphPoint(first.hoverPoints, first.hoverOrigin, 2)
	if !ok || p.T != 1 || p.V != 3.2 {
		t.Fatal("snapshot not stable")
	}
}
