package main

import (
	"strings"
	"testing"
	"time"
)

func TestEarlyVisualUsesActualMeasurements(t *testing.T) {
	v := earlyVisual("de", 3.66, 3.65, 21, 50, 5)
	if len(v.Cards) != 4 || v.Cards[0].Value != "3.660 V" || v.Cards[1].Progress == nil || *v.Cards[1].Progress != .42 || !strings.Contains(v.Cards[1].Detail, "42 %") {
		t.Fatal(v)
	}
	if earlyVisual("en", 3.66, 3.65, 21, 0, 5).Cards[1].Progress != nil {
		t.Fatal("undefined fraction")
	}
}
func TestApprovalCardsRespectMode(t *testing.T) {
	p := Plan{50, 3.65, 5, 50, 2.5, 5, 48, 1}
	for _, lang := range []string{"de", "en"} {
		for _, mode := range []string{"charge", "discharge", "cycle"} {
			v := startVisual(p, mode, lang)
			if mode == "cycle" && len(v.Cards) != 3 || mode != "cycle" && len(v.Cards) != 1 {
				t.Fatal(mode, v)
			}
			if mode == "discharge" && strings.Contains(v.Cards[0].Value, "3.650") {
				t.Fatal(v)
			}
		}
	}
}
func TestESPVisualNoInventedRSSI(t *testing.T) {
	now := time.Now()
	s := espStatus{Received: now, Detailed: true, Link: "LAN", HasRSSI: true, RSSI: -62}
	v := espVisual(s, now, "de")
	if len(v.Cards) != 4 || v.Cards[3].Progress != nil || v.Cards[3].Value != "LAN / PoE" {
		t.Fatal(v)
	}
	s.Link = "WIFI"
	v = espVisual(s, now, "en")
	if v.Cards[3].Progress == nil || *v.Cards[3].Progress != .75 {
		t.Fatal(v)
	}
	v = espVisual(s, now.Add(time.Hour), "en")
	if len(v.Cards) != 0 {
		t.Fatal(v)
	}
}
