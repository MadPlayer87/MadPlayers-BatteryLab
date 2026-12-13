//go:build windows

package main

import (
	"fmt"
	"time"
)

func wifiLabel(s espStatus) string {
	if s.Link == "LAN" {
		return bilingual("LAN / PoE – kein WLAN-RSSI", "LAN / PoE – no Wi-Fi RSSI")
	}
	if !s.HasRSSI {
		return bilingual("WLAN-RSSI nicht verfügbar", "Wi-Fi RSSI unavailable")
	}
	return fmt.Sprintf("WLAN: %d dBm", s.RSSI)
}

// The update button occupies x=1001..1097 in the second header row.
// Keep Wi-Fi in the free first row, or reserve space in the diagnostics
// strip on narrow windows. Coordinates are shared with draw().
func drawWifi(dc uintptr, x, y int, s espStatus, now time.Time) {
	if s.fresh(now) && s.Detailed && s.Link == "LAN" {
		txtRaw(dc, x, y, "LAN / PoE", fontSmall, headerText)
		return
	}
	n := espWifiBars(s, now)
	col := rgb(137, 156, 177)
	if n >= 3 {
		col = rgb(87, 219, 158)
	}
	if n == 2 {
		col = rgb(255, 203, 85)
	}
	if n == 1 {
		col = rgb(255, 117, 117)
	}
	// Small Wi-Fi fan, drawn rather than relying on a system emoji font.
	for _, a := range []int{8, 5, 2} {
		line(dc, x+9-a, y+11-a/2, x+9, y+8-a/2, col, 1)
		line(dc, x+9, y+8-a/2, x+9+a, y+11-a/2, col, 1)
	}
	fill(dc, x+8, y+12, 2, 2, col)
	for i := 0; i < 4; i++ {
		c := rgb(61, 74, 89)
		if i < n {
			c = col
		}
		h := 4 + i*4
		fill(dc, x+23+5*i, y+16-h, 4, h, c)
	}
	label := "— dBm"
	if n > 0 {
		label = fmt.Sprintf("%d dBm", s.RSSI)
	}
	txtRaw(dc, x+48, y, label, fontSmall, col)
}

const ledLegendWidth = 474

func drawLEDLegend(dc uintptr, w int, now time.Time) {
	// Legend simulates the firmware patterns, not a sensor for the physical LED.
	x := w - ledLegendWidth
	fill(dc, x, 3, ledLegendWidth, 21, header)
	txtRaw(dc, x+4, 6, bilingual("ESP-RGB-LED-Legende:", "ESP RGB LED legend:"), fontSmall, headerText)
	ms := now.UnixMilli()
	names := []string{bilingual("Sync", "Sync"), bilingual("USB/Fehler", "USB/fault"), bilingual("Bereit", "Ready"), bilingual("Verbunden", "Connected")}
	cols := []uintptr{rgb(255, 203, 85), rgb(255, 80, 80), rgb(87, 219, 158), rgb(87, 219, 158)}
	offsets := []int{154, 206, 296, 360}
	for i := 0; i < 4; i++ {
		c := cols[i]
		if (i == 1 && ms%1000 >= 500) || (i == 3 && ms%500 >= 250) {
			c = rgb(55, 64, 74)
		}
		xx := x + offsets[i]
		fill(dc, xx, 9, 9, 9, c)
		txtRaw(dc, xx+12, 6, names[i], fontSmall, headerText)
	}
}
