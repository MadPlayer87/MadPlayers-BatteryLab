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
	s.Link = "WLAN"
	v = espVisual(s, now, "en")
	if v.Cards[3].Progress == nil || *v.Cards[3].Progress != .75 {
		t.Fatal(v)
	}
	v = espVisual(s, now.Add(time.Hour), "en")
	if len(v.Cards) != 0 {
		t.Fatal(v)
	}
}

func TestLiveESPDetailsChangesAndExpires(t *testing.T) {
	now := time.Now()
	d := espDevice{Name: "BatteryLab-123456", Address: "192.168.1.4:5000"}
	s := espStatus{Name: d.Name, Address: d.Address, State: "CONNECTED", Received: now, Detailed: true, Link: "WLAN", HasRSSI: true, RSSI: -62, Uptime: 10, Beat: 300, Losses: 1, Reopens: 2}
	body, a := liveESPDetails(d, true, s, true, false, now, "de")
	if len(a.Cards) != 4 || a.Cards[0].Value != "10s" || a.Cards[3].Value != "-62 dBm" || !strings.Contains(body, "Letzte Statusmeldung") {
		t.Fatal(body, a)
	}
	s.Uptime = 12
	s.RSSI = -78
	s.Losses = 3
	s.Received = now.Add(2 * time.Second)
	_, b := liveESPDetails(d, true, s, true, false, now.Add(2*time.Second), "de")
	if b.Cards[0].Value != "12s" || b.Cards[2].Value != "3" || b.Cards[3].Value != "-78 dBm" {
		t.Fatal(b)
	}
	for _, tc := range []struct {
		d                    espDevice
		selected, restarting bool
		at                   time.Time
	}{{d, true, false, now.Add(8 * time.Second)}, {d, true, true, now.Add(2 * time.Second)}, {espDevice{Address: "192.168.1.9:5000"}, true, false, now.Add(2 * time.Second)}, {d, false, false, now.Add(2 * time.Second)}} {
		body, v := liveESPDetails(tc.d, tc.selected, s, true, tc.restarting, tc.at, "en")
		if len(v.Cards) != 4 || v.Kind != "warning" || strings.Contains(body, "-78 dBm") {
			t.Fatal(body, v)
		}
		for _, c := range v.Cards {
			if c.Value != "—" || c.Progress != nil {
				t.Fatal(v)
			}
		}
	}
}
