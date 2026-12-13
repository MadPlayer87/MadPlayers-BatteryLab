package main

import "time"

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

// Header controls end at x=1097. Narrow windows use the diagnostic row.
func wifiHeaderPosition(w int) (x, y, diagnosticWidth int) {
	if w >= 1260 {
		return 1110, 39, w - 322
	}
	return w - 140, 93, w - 140 - 310 - 12
}
