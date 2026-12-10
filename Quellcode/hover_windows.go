//go:build windows

package main

import (
	"unicode/utf16"
	"unsafe"
)

var graphMouse struct {
	x, y             int
	active, tracking bool
}

type trackMouseEvent struct {
	Size, Flags uint32
	Hwnd        uintptr
	HoverTime   uint32
}

func mouseGraphMove(h, l uintptr) {
	x, y := int(int16(l&0xffff)), int(int16((l>>16)&0xffff))
	if !graphMouse.tracking {
		t := trackMouseEvent{Size: uint32(unsafe.Sizeof(trackMouseEvent{})), Flags: 2, Hwnd: h} // TME_LEAVE
		graphMouse.tracking = ccall(up("TrackMouseEvent"), uintptr(unsafe.Pointer(&t))) != 0
	}
	var r rect
	ccall(getrect, h, uintptr(unsafe.Pointer(&r)))
	panels := screenPanels(int(r.R), int(r.B), combined)
	_, active := hoverAt(current, panels, combined, x, y)
	if graphMouse.active != active || (active && (graphMouse.x != x || graphMouse.y != y)) {
		graphMouse.x, graphMouse.y, graphMouse.active = x, y, active
		invalidateGraph(h, r)
	}
}

func invalidateGraph(h uintptr, r rect) {
	// Use the full graph area, because the tooltip can extend across panels.
	r.L = 310
	r.T = screenGraphTop
	r.R -= 12
	r.B -= int32(resultPanelHeight(int(r.B)) + 35)
	if r.R > r.L && r.B > r.T {
		ccall(invalidate, h, uintptr(unsafe.Pointer(&r)), 0)
	}
}
func hideGraphHover(h uintptr) {
	if !graphMouse.active {
		return
	}
	graphMouse.active = false
	var r rect
	ccall(getrect, h, uintptr(unsafe.Pointer(&r)))
	invalidateGraph(h, r)
}

func drawHover(dc uintptr, v View, panels []graphPanel, combined bool) {
	if !graphMouse.active || len(panels) == 0 {
		return
	}
	mx, my := graphMouse.x, graphMouse.y
	p, ok := hoverAt(v, panels, combined, mx, my)
	if !ok {
		return
	}
	xmax := graphXMax(v)
	for _, panel := range panels {
		if b, valid := panel.plot(combined); valid {
			x := b.at(p.T, xmax)
			line(dc, x, b.top, x, b.bottom, ink, 1)
		}
	}
	lines := hoverLines(p, v.Phases)
	for i := range lines {
		lines[i] = display(lines[i])
	}
	// Size to actual text, with ellipsis for exceptionally long imported labels.
	width := 248
	old := ccall(selectobj, dc, font)
	for _, s := range lines {
		var size pt
		ccall(gp("GetTextExtentPoint32W"), dc, ptr(s), uintptr(len(utf16.Encode([]rune(s)))), uintptr(unsafe.Pointer(&size)))
		if int(size.X)+24 > width {
			width = int(size.X) + 24
		}
	}
	ccall(selectobj, dc, old)
	if width > 380 {
		width = 380
	}
	area := panels[0]
	area.h = panels[len(panels)-1].y + panels[len(panels)-1].h - area.y
	height := len(lines)*21 + 18
	if width > area.w || height > area.h {
		return
	}
	box := hoverBox(area, mx, my, width, height)
	bg, border := rgb(255, 255, 255), rgb(113, 131, 150)
	if dark {
		bg, border = rgb(15, 22, 32), rgb(104, 127, 150)
	}
	fill(dc, box.x, box.y, box.w, box.h, border)
	fill(dc, box.x+1, box.y+1, box.w-2, box.h-2, bg)
	for i, s := range lines {
		color := ink
		if i == 1 {
			color = muted
		}
		if i == 2 {
			color = green
		}
		if i == 3 {
			color = rgb(204, 40, 47)
			if dark {
				color = rgb(255, 104, 112)
			}
		}
		y := box.y + 9 + i*21
		r := rect{int32(box.x + 11), int32(y), int32(box.x + box.w - 11), int32(y + 21)}
		old := ccall(selectobj, dc, font)
		ccall(setcolor, dc, color)
		ccall(setbk, dc, 1)
		// Single line, vertical center, ellipsis, no ampersand mnemonic.
		ccall(up("DrawTextW"), dc, ptr(s), ^uintptr(0), uintptr(unsafe.Pointer(&r)), 0x20|0x4|0x8000|0x800)
		ccall(selectobj, dc, old)
	}
}
