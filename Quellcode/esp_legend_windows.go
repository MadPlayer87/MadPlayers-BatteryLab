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
func drawWifi(dc uintptr, w int, s espStatus, now time.Time) {
	x := 1006
	if w-x < 80 {
		return
	}
	if !s.fresh(now) || !s.Detailed {
		txtRaw(dc, x, 68, "RSSI —", fontSmall, headerText)
		return
	}
	if s.Link == "LAN" {
		txtRaw(dc, x, 68, "LAN / PoE", fontSmall, headerText)
		return
	}
	if !s.HasRSSI {
		txtRaw(dc, x, 68, "WLAN —", fontSmall, headerText)
		return
	}
	n := wifiBars(s.RSSI)
	col := rgb(87, 219, 158)
	if n <= 2 {
		col = rgb(255, 203, 85)
	}
	if n == 1 {
		col = rgb(255, 117, 117)
	}
	for i := 0; i < 4; i++ {
		c := rgb(61, 74, 89)
		if i < n {
			c = col
		}
		h := 4 + i*4
		fill(dc, x+5*i, 82-h, 4, h, c)
	}
	txtRaw(dc, x+25, 68, fmt.Sprintf("%d dBm", s.RSSI), fontSmall, col)
}

const ledLegendWidth = 406

func drawLEDLegend(dc uintptr, w int, now time.Time) {
	// Legend simulates the firmware patterns, not a sensor for the physical LED.
	x := w - ledLegendWidth
	fill(dc, x, 3, ledLegendWidth, 21, header)
	txtRaw(dc, x+4, 6, "ESP-RGB-LED:", fontSmall, headerText)
	ms := now.UnixMilli()
	names := []string{bilingual("Sync", "Sync"), bilingual("USB/Fehler", "USB/fault"), bilingual("Bereit", "Ready"), bilingual("Verbunden", "Connected")}
	cols := []uintptr{rgb(255, 203, 85), rgb(255, 80, 80), rgb(87, 219, 158), rgb(87, 219, 158)}
	offsets := []int{100, 152, 242, 306}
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
