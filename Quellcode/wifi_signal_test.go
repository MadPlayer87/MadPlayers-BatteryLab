package main

import (
	"testing"
	"time"
)

func TestESPWifiBars(t *testing.T) {
	now := time.Now()
	s := espStatus{Received: now, Detailed: true, HasRSSI: true, Link: "WLAN"}
	for _, c := range []struct{ r, n int }{{-55, 4}, {-56, 3}, {-67, 3}, {-68, 2}, {-75, 2}, {-76, 1}, {-127, 1}, {-128, 0}, {0, 0}} {
		s.RSSI = c.r
		if got := espWifiBars(s, now); got != c.n {
			t.Fatalf("RSSI %d: %d != %d", c.r, got, c.n)
		}
	}
	s.RSSI = -54
	if espWifiBars(s, now.Add(6*time.Second)) != 0 {
		t.Fatal("stale reading")
	}
	s.Link = "LAN"
	if espWifiBars(s, now) != 0 {
		t.Fatal("LAN reading")
	}
	s.Link = "WLAN"
	s.HasRSSI = false
	if espWifiBars(s, now) != 0 {
		t.Fatal("missing reading")
	}
}
func TestWifiHeaderPosition(t *testing.T) {
	for _, w := range []int{1100, 1120, 1200, 1259, 1260, 1369, 1370, 1920} {
		x, y, d := wifiHeaderPosition(w)
		if x+wifiHeaderWidth > w || d <= 0 {
			t.Fatalf("outside window %d", w)
		}
		if y == 39 && x < 1097 {
			t.Fatal("header control overlap")
		}
		if y == 92 && 310+d >= x {
			t.Fatal("diagnostic overlap")
		}
	}
}

func TestWifiPresentation(t *testing.T) {
	now := time.Now()
	s := espStatus{Received: now, Detailed: true, HasRSSI: true, Link: "WLAN", RSSI: -54}
	if v := espWifiPresentation(s, now, "de"); v.Bars != 4 || v.Label != "WLAN -54 dBm · Sehr gut" {
		t.Fatal(v)
	}
	s.RSSI = -75
	if v := espWifiPresentation(s, now, "en"); v.Bars != 2 || v.Label != "Wi-Fi -75 dBm · Fair" {
		t.Fatal(v)
	}
	if v := espWifiPresentation(s, now.Add(time.Minute), "de"); v.Bars != 0 || v.Label != "WLAN — dBm" {
		t.Fatal(v)
	}
	s.Link = "LAN"
	if v := espWifiPresentation(s, now, "en"); !v.LAN || v.Bars != 0 {
		t.Fatal(v)
	}
}
