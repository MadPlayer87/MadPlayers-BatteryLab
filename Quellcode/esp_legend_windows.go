//go:build windows

package main

import (
	"math"
	"time"
	"unsafe"
)

var wifiPolyline = gp("Polyline")
var wifiEllipse = gp("Ellipse")
var wifiStock = gp("GetStockObject")

// Draw three smooth circular arcs, a round dot, and four ascending bars.
// This mirrors the Android signal graphic without depending on emoji fonts.
func drawWifi(dc uintptr, x, y int, signal wifiPresentation, onHeader bool) {
	col := rgb(137, 156, 177)
	inactive := rgb(61, 74, 89)
	if signal.Bars >= 3 {
		col = rgb(87, 219, 158)
	}
	if signal.Bars == 2 {
		col = rgb(255, 203, 85)
	}
	if signal.Bars == 1 {
		col = rgb(255, 117, 117)
	}
	if !dark && !onHeader {
		inactive = grid
		switch signal.Bars {
		case 0:
			col = muted
		case 1:
			col = rgb(185, 42, 52)
		case 2:
			col = rgb(151, 96, 0)
		default:
			col = green
		}
	}
	if signal.LAN {
		if onHeader {
			col = headerText
		} else {
			col = ink
		}
		txtRaw(dc, x, y+1, signal.Label, fontSmall, col)
		return
	}
	pen := ccall(makepen, 0, 2, col)
	old := ccall(selectobj, dc, pen)
	for _, radius := range []float64{5, 10, 15} {
		var points [17]pt
		for i := range points {
			angle := (225 + 90*float64(i)/16) * math.Pi / 180
			points[i] = pt{int32(x + 14 + int(math.Round(radius*math.Cos(angle)))), int32(y + 16 + int(math.Round(radius*math.Sin(angle))))}
		}
		ccall(wifiPolyline, dc, uintptr(unsafe.Pointer(&points[0])), uintptr(len(points)))
	}
	ccall(selectobj, dc, old)
	ccall(deleteobj, pen)
	brush := ccall(makebrush, col)
	oldBrush := ccall(selectobj, dc, brush)
	oldPen := ccall(selectobj, dc, ccall(wifiStock, 8)) // NULL_PEN
	ccall(wifiEllipse, dc, uintptr(x+12), uintptr(y+14), uintptr(x+17), uintptr(y+18))
	ccall(selectobj, dc, oldPen)
	ccall(selectobj, dc, oldBrush)
	ccall(deleteobj, brush)
	for i := 0; i < 4; i++ {
		c := inactive
		if i < signal.Bars {
			c = col
		}
		h := 4 + i*4
		fill(dc, x+30+7*i, y+18-h, 5, h, c)
	}
	txtRaw(dc, x+61, y+1, signal.Label, fontSmall, col)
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
