//go:build windows

package main

import (
	"fmt"
	"math"
	"unsafe"
)

func overlayChart(dc uintptr, x, y, w, h int, v View, xmax float64) {
	fill(dc, x, y, w, h, white)
	bounds, valid := (graphPanel{x, y, w, h}).plot(true)
	if !valid {
		return
	}
	axes := v.axes()
	volts, amps := axes.VMax, axes.AMax
	currentColor := rgb(204, 40, 47)
	if dark {
		currentColor = rgb(255, 104, 112)
	}
	left, right, top, bottom := bounds.left, bounds.right, bounds.top, bounds.bottom
	xp := func(t float64) int { return bounds.at(t, xmax) }
	yp := func(z, min, max float64) int {
		return bottom - int(math.Max(0, math.Min(1, (z-min)/(max-min)))*float64(bottom-top))
	}
	txt(dc, x+12, y+7, "SPANNUNG (V)", font, green)
	txt(dc, x+w-150, y+7, "STROM |A|", font, currentColor)
	txt(dc, x+200, y+7, "Laden / Entladen / Pause: farbiger Hintergrund", fontSmall, muted)
	// Same shared time axis and independent left/right value axes.
	for i := 0; i < len(v.Points); {
		j := i + 1
		for j < len(v.Points) && v.Points[j].Phase == v.Points[i].Phase {
			j++
		}
		phase := v.Points[i].Phase
		bg := white
		if phase >= 0 && phase < len(v.Phases) {
			if v.Phases[phase].Mode == "charge" {
				bg = chargeBG
			} else {
				bg = dischargeBG
			}
		} else if len(v.Phases) > 0 {
			bg = pauseBG
		}
		end := xp(v.Points[j-1].T)
		if j < len(v.Points) {
			end = xp(v.Points[j].T)
		}
		a := xp(v.Points[i].T)
		fill(dc, a, top, end-a, bottom-top, bg)
		if i > 0 {
			line(dc, a, top, a, bottom, muted, 1)
		}
		i = j
	}
	// Minor grid and five labeled major intervals; no mixed unit scaling.
	for i := 0; i <= 20; i++ {
		yy := top + (bottom-top)*i/20
		xx := left + (right-left)*i/20
		line(dc, left, yy, right, yy, grid, 1)
		line(dc, xx, top, xx, bottom, grid, 1)
	}
	for i := 0; i <= 5; i++ {
		yy := bottom - (bottom-top)*i/5
		txt(dc, x+8, yy-8, fmt.Sprintf("%.2f", axes.VMin+(volts-axes.VMin)*float64(i)/5), fontSmall, green)
		txt(dc, right+8, yy-8, fmt.Sprintf("%.3g", amps*float64(i)/5), fontSmall, currentColor)
		line(dc, left-4, yy, left, yy, green, 1)
		line(dc, right, yy, right+4, yy, currentColor, 1)
	}
	for i := 0; i <= 5; i++ {
		xx := left + (right-left)*i/5
		t := xmax * float64(i) / 5
		label := fmt.Sprintf("%.0f s", t)
		if xmax >= 3600 {
			label = fmt.Sprintf("%.2f h", t/3600)
		} else if xmax >= 120 {
			label = fmt.Sprintf("%.1f min", t/60)
		}
		txt(dc, xx-22, bottom+9, label, fontSmall, muted)
	}
	line(dc, left, top, left, bottom, green, 1)
	line(dc, right, top, right, bottom, currentColor, 1)
	line(dc, left, bottom, right, bottom, muted, 1)
	if len(v.Points) == 0 {
		txt(dc, left+20, top+12, "Keine Messdaten – Gerät verbinden oder Demo starten", font, muted)
		return
	}
	for i, col := range []uintptr{green, currentColor} {
		pts := make([]pt, 0, len(v.Points))
		for _, p := range v.Points {
			z, min, max := p.V, axes.VMin, volts
			if i == 1 {
				z, min, max = overlayCurrent(p), 0, amps
			}
			pts = append(pts, pt{int32(xp(p.T)), int32(yp(z, min, max))})
		}
		pen := ccall(makepen, 0, 2, col)
		old := ccall(selectobj, dc, pen)
		if len(pts) > 1 {
			ccall(gp("Polyline"), dc, uintptr(unsafe.Pointer(&pts[0])), uintptr(len(pts)))
		} else {
			ccall(moveto, dc, uintptr(pts[0].X), uintptr(pts[0].Y), 0)
			ccall(lineto, dc, uintptr(pts[0].X+1), uintptr(pts[0].Y))
		}
		ccall(selectobj, dc, old)
		ccall(deleteobj, pen)
	}
}
