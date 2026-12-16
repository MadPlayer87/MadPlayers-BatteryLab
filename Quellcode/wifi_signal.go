package main

import (
	"fmt"
	"time"
)

// Four approximate quality bands for visual orientation, not a link guarantee.
func wifiBars(rssi int) int {
	switch {
	case rssi >= -55:
		return 4
	case rssi >= -67:
		return 3
	case rssi >= -75:
		return 2
	default:
		return 1
	}
}

// Only a fresh, detailed ESP Wi-Fi measurement can light the bars.
func espWifiBars(s espStatus, now time.Time) int {
	if !s.fresh(now) || !s.Detailed || s.Link != "WLAN" || !s.HasRSSI || s.RSSI < -127 || s.RSSI >= 0 {
		return 0
	}
	return wifiBars(s.RSSI)
}

// The same four bands and labels are used by the header and live status window.
type wifiPresentation struct {
	Bars  int
	Label string
	LAN   bool
}

func espWifiPresentation(s espStatus, now time.Time, lang string) wifiPresentation {
	if s.fresh(now) && s.Detailed && s.Link == "LAN" {
		return wifiPresentation{Label: "LAN / PoE", LAN: true}
	}
	n := espWifiBars(s, now)
	prefix := dialogLanguage(lang, "WLAN ", "Wi-Fi ")
	if n == 0 {
		return wifiPresentation{Label: prefix + "— dBm"}
	}
	quality := []string{"", dialogLanguage(lang, "Schwach", "Weak"), dialogLanguage(lang, "Mittel", "Fair"), dialogLanguage(lang, "Gut", "Good"), dialogLanguage(lang, "Sehr gut", "Excellent")}[n]
	return wifiPresentation{Bars: n, Label: fmt.Sprintf("%s%d dBm · %s", prefix, s.RSSI, quality)}
}

// Header controls end at x=1097. Reserve a full-width signal field.
const wifiHeaderWidth = 250

func wifiHeaderPosition(w int) (x, y, diagnosticWidth int) {
	if w >= 1110+wifiHeaderWidth+10 {
		return 1110, 39, w - 322
	}
	return w - wifiHeaderWidth - 8, 92, w - wifiHeaderWidth - 8 - 310 - 12
}
