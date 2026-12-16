//go:build windows

package main

import (
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"unsafe"
)

type dialogChoice struct {
	id      int
	caption string
}
type dialogData struct {
	result             int
	closed             bool
	title, body        string
	choices            []dialogChoice
	primary            int
	visual             dialogVisual
	cardCols, cardRows int
	bodyWin            uintptr
	live               func() (string, dialogVisual)
	valid              func() bool
}

var dialogs = map[uintptr]*dialogData{}
var dialogClassRegistered bool
var dialogCallback = syscall.NewCallback(dialogWnd)

func bilingual(de, en string) string {
	if language() == "en" {
		return en
	}
	return de
}

func themeTitle(h uintptr) {
	dwm := syscall.NewLazyDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
	if dwm.Find() == nil {
		var b int32
		if dark {
			b = 1
		}
		ccall(dwm, h, 20, uintptr(unsafe.Pointer(&b)), 4)
	}
}
func themeChild(h uintptr) {
	p := syscall.NewLazyDLL("uxtheme.dll").NewProc("SetWindowTheme")
	if p.Find() == nil {
		name := "Explorer"
		if dark {
			name = "DarkMode_Explorer"
		}
		ccall(p, h, ptr(name), 0)
	}
}
func auxStyle(cl string, style uintptr) uintptr {
	if cl == "BUTTON" && style&15 == 0 {
		return style | 0xb
	}
	if cl == "COMBOBOX" && style&3 == 3 {
		return style | 0x210
	}
	return style
}
func readWindowText(h uintptr) string {
	n := ccall(getlen, h)
	b := make([]uint16, n+2)
	ccall(gettext, h, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
	return syscall.UTF16ToString(b)
}
func drawAuxButton(d *drawItem, primary bool) { drawStyledButton(d, primary, false, "") }
func drawStyledButton(d *drawItem, primary, danger bool, icon string) {
	r := d.R
	x, y, w, h := int(r.L), int(r.T), int(r.R-r.L), int(r.B-r.T)
	bg, fg := white, ink
	if primary {
		bg = rgb(24, 109, 84)
		fg = rgb(255, 255, 255)
	}
	if danger {
		bg = rgb(115, 45, 54)
		fg = rgb(255, 255, 255)
	}
	if d.State&4 != 0 {
		bg, fg = sidebar, muted
	}
	if d.State&1 != 0 {
		bg, fg = grid, ink
	}
	fill(d.DC, x, y, w, h, grid)
	fill(d.DC, x+1, y+1, w-2, h-2, bg)
	old := ccall(selectobj, d.DC, font)
	ccall(setcolor, d.DC, fg)
	ccall(setbk, d.DC, 1)
	if icon != "" {
		ix, iy := x+13, y+h/2
		if icon == "cross" {
			line(d.DC, ix-4, iy-4, ix+4, iy+4, fg, 2)
			line(d.DC, ix+4, iy-4, ix-4, iy+4, fg, 2)
		} else if icon == "next" {
			line(d.DC, ix-5, iy, ix+5, iy, fg, 2)
			line(d.DC, ix+1, iy-4, ix+5, iy, fg, 2)
			line(d.DC, ix+1, iy+4, ix+5, iy, fg, 2)
		} else {
			line(d.DC, ix-5, iy, ix-1, iy+4, fg, 2)
			line(d.DC, ix-1, iy+4, ix+5, iy-4, fg, 2)
		}
		r.L += 19
	}
	ccall(up("DrawTextW"), d.DC, ptr(readWindowText(d.H)), ^uintptr(0), uintptr(unsafe.Pointer(&r)), 0x25|0x800)
	ccall(selectobj, d.DC, old)
	if d.State&0x10 != 0 {
		r.L += 3
		r.R -= 3
		r.T += 3
		r.B -= 3
		ccall(up("DrawFocusRect"), d.DC, uintptr(unsafe.Pointer(&r)))
	}
}

// Shared painting for settings dialogs. Native checkboxes retain their checked behavior.
func auxPaint(h uintptr, m uint32, w, l uintptr, primary int) (uintptr, bool) {
	switch m {
	case 0x133, 0x134, 0x135, 0x138:
		bg, br := white, editBrush
		if m == 0x135 || m == 0x138 {
			bg, br = sidebar, controlBrush
		}
		ccall(setcolor, w, ink)
		ccall(gp("SetBkColor"), w, bg)
		return br, true
	case 0x2c:
		if l != 0 {
			d := (*measureItem)(unsafe.Pointer(l))
			if d.Type == 3 {
				d.Height = 23
				return 1, true
			}
		}
	case 0x2b:
		if l != 0 {
			d := (*drawItem)(unsafe.Pointer(l))
			if d.Type == 4 {
				drawAuxButton(d, int(d.ID) == primary)
				return 1, true
			}
			if d.Type == 3 {
				drawCombo(d)
				return 1, true
			}
		}
	case 0x14:
		var r rect
		ccall(getrect, h, uintptr(unsafe.Pointer(&r)))
		ccall(fillrect, w, uintptr(unsafe.Pointer(&r)), controlBrush)
		return 1, true
	}
	return 0, false
}

func themedMessage(owner uintptr, body, title string, flags uintptr) uintptr {
	if flags&0xf == 4 {
		return uintptr(showVisualChoice(owner, title, body, []dialogChoice{{6, bilingual("Ja", "Yes")}, {7, bilingual("Nein", "No")}}, 6, 7, dialogVisual{Kind: "confirm", Eyebrow: bilingual("SICHERHEITSFREIGABE", "SAFETY APPROVAL")}))
	}
	kind, eyebrow := "info", bilingual("INFORMATION", "INFORMATION")
	switch flags & 0xf0 {
	case 0x10:
		kind, eyebrow = "error", bilingual("FEHLER", "ERROR")
	case 0x30:
		kind, eyebrow = "warning", bilingual("HINWEIS / WARNUNG", "NOTICE / WARNING")
	case 0x40:
		kind, eyebrow = "info", bilingual("INFORMATION", "INFORMATION")
	}
	return uintptr(showVisualChoice(owner, title, body, []dialogChoice{{1, "OK"}}, 1, 1, dialogVisual{Kind: kind, Eyebrow: eyebrow}))
}
func clearChoice(owner uintptr, web bool) int {
	label := bilingual("CLEAR & Start", "CLEAR & start")
	if web {
		label = bilingual("CLEAR vorm Web-Start", "CLEAR before web start")
	}
	return showVisualChoice(owner, bilingual("Gerätezähler vor Teststart", "Device counters before test"),
		bilingual("Soll der YPSDZ vor diesem Test zurückgesetzt werden?\n\nCLEAR sendet den echten Gerätebefehl (08). Der Start erfolgt erst nach zwei frischen Stillstandsmeldungen mit Ah = 0 und Wh = 0. Vorherige Messungen werden archiviert.\n\nOhne CLEAR bleiben die Gerätezähler unverändert; die Software zählt die neue Phase separat ab null.", "Reset the YPSDZ before this test?\n\nCLEAR sends the actual device command (08). Start waits for two fresh idle frames with Ah = 0 and Wh = 0. Previous results are archived.\n\nWithout CLEAR, device counters are retained; the software counts the new phase separately from zero."),
		[]dialogChoice{{6, label}, {7, bilingual("Ohne CLEAR", "Without CLEAR")}, {2, bilingual("Abbrechen", "Cancel")}}, 6, 2, clearVisual(language()))
}
func showVisualChoice(owner uintptr, title, body string, choices []dialogChoice, primary, defaultID int, visual dialogVisual) int {
	return showDialog(owner, title, body, choices, primary, defaultID, visual, nil)
}

// Live diagnostics are modeless so the main STOP control stays accessible.
func showLiveVisual(owner uintptr, title string, live func() (string, dialogVisual)) {
	for h, d := range dialogs {
		if d.live != nil {
			ccall(up("ShowWindow"), h, 5)
			ccall(up("SetForegroundWindow"), h)
			return
		}
	}
	body, visual := live()
	showDialog(owner, title, body, []dialogChoice{{1, bilingual("Schließen", "Close")}}, 1, 1, visual, live)
}
func modalDialogOpen() bool {
	for _, d := range dialogs {
		if d.live == nil {
			return true
		}
	}
	return false
}
func showDialog(owner uintptr, title, body string, choices []dialogChoice, primary, defaultID int, visual dialogVisual, live func() (string, dialogVisual), guards ...func() bool) int {
	if !dialogClassRegistered {
		wc := wndclass{Size: uint32(unsafe.Sizeof(wndclass{})), Proc: dialogCallback, Instance: inst, Cursor: ccall(up("LoadCursorW"), 0, 32512), Class: ptr("BatteryLabThemedDialog")}
		if ccall(up("RegisterClassExW"), uintptr(unsafe.Pointer(&wc))) == 0 {
			return 2
		}
		dialogClassRegistered = true
	}
	var or rect
	ccall(up("GetWindowRect"), owner, uintptr(unsafe.Pointer(&or)))
	sw, sh := int(ccall(up("GetSystemMetrics"), 0)), int(ccall(up("GetSystemMetrics"), 1))
	width := 700
	if sw > 0 && width > sw-32 {
		width = sw - 32
	}
	cols := 2
	if width < 580 {
		cols = 1
	}
	if len(visual.Cards) == 1 {
		cols = 1
	}
	rows := (len(visual.Cards) + cols - 1) / cols
	cardsH := rows * 90
	bodyH := 90 + 20*(len([]rune(body))/78+strings.Count(body, "\n"))
	if live != nil {
		bodyH = 290
	}
	if bodyH > 365 {
		bodyH = 365
	}
	if sh > 0 && bodyH+cardsH+190 > sh {
		bodyH = sh - cardsH - 190
	}
	if bodyH < 110 && rows > 0 { // Keep the entire safety text accessible on very small screens.
		visual.Cards = nil
		rows = 0
		cardsH = 0
		bodyH = sh - 190
	}
	if bodyH < 110 {
		bodyH = 110
	}
	height := bodyH + cardsH + 158
	x, y := int(or.L+or.R)/2-width/2, int(or.T+or.B)/2-height/2
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	if sw > width && x+width > sw {
		x = sw - width
	}
	if sh > height && y+height > sh {
		y = sh - height
	}
	h := ccall(create, 0, ptr("BatteryLabThemedDialog"), ptr(title), 0x00c80000|0x02000000, uintptr(x), uintptr(y), uintptr(width), uintptr(height), owner, 0, inst, 0)
	if h == 0 {
		return 2
	}
	d := &dialogData{result: 2, title: title, body: body, choices: choices, primary: primary, visual: visual, cardCols: cols, cardRows: rows, live: live}
	if len(guards) > 0 {
		d.valid = guards[0]
	}
	dialogs[h] = d
	var cr rect
	ccall(getrect, h, uintptr(unsafe.Pointer(&cr)))
	cw, ch := int(cr.R), int(cr.B)
	if cw < 240 || ch < 170 {
		ccall(up("DestroyWindow"), h)
		delete(dialogs, h)
		return 2
	}
	bodyWin := ccall(create, 0, ptr("EDIT"), ptr(strings.ReplaceAll(body, "\n", "\r\n")), 0x50000000|0x10000|0x800|0x4|0x40|0x200000, 20, uintptr(82+cardsH), uintptr(cw-40), uintptr(ch-150-cardsH), h, 101, inst, 0)
	if bodyWin == 0 {
		ccall(up("DestroyWindow"), h)
		delete(dialogs, h)
		return 2
	}
	d.bodyWin = bodyWin
	ccall(sendmsg, bodyWin, 0x30, font, 1)
	ccall(sendmsg, bodyWin, 0xd3, 3, uintptr(8|8<<16)) // EM_SETMARGINS
	themeChild(bodyWin)
	bw := (cw - 40 - 10*(len(choices)-1)) / len(choices)
	var focus uintptr
	for i, b := range choices {
		bh := ccall(create, 0, ptr("BUTTON"), ptr(b.caption), 0x5001000b, uintptr(20+i*(bw+10)), uintptr(ch-52), uintptr(bw), 38, h, uintptr(b.id), inst, 0)
		if bh == 0 {
			ccall(up("DestroyWindow"), h)
			delete(dialogs, h)
			return 2
		}
		ccall(sendmsg, bh, 0x30, font, 1)
		if b.id == defaultID {
			focus = bh
		}
	}
	wasEnabled := live == nil && ccall(up("IsWindowEnabled"), owner) != 0
	if wasEnabled {
		ccall(enable, owner, 0)
	}
	themeTitle(h)
	ccall(up("ShowWindow"), h, 5)
	ccall(up("SetForegroundWindow"), h)
	if focus != 0 {
		ccall(up("SetFocus"), focus)
	}
	if live != nil {
		if ccall(up("SetTimer"), h, 1, 500, 0) == 0 {
			ccall(up("DestroyWindow"), h)
			return 2
		}
		return 1
	}
	if d.valid != nil {
		if !d.valid() || ccall(up("SetTimer"), h, 2, 250, 0) == 0 {
			d.result = -1
			ccall(up("DestroyWindow"), h)
		}
	}
	var m msg
	for !d.closed {
		n := int32(ccall(up("GetMessageW"), uintptr(unsafe.Pointer(&m)), 0, 0, 0))
		if n <= 0 {
			if n == 0 {
				ccall(up("PostQuitMessage"), m.W)
			}
			break
		}
		if m.Message == 0x100 && m.W == 27 && (m.H == h || ccall(up("IsChild"), h, m.H) != 0) {
			ccall(up("DestroyWindow"), h)
			break
		}
		if ccall(up("IsDialogMessageW"), h, uintptr(unsafe.Pointer(&m))) == 0 {
			ccall(up("TranslateMessage"), uintptr(unsafe.Pointer(&m)))
			ccall(up("DispatchMessageW"), uintptr(unsafe.Pointer(&m)))
		}
	}
	if !d.closed {
		ccall(up("DestroyWindow"), h)
	}
	delete(dialogs, h)
	if wasEnabled && ccall(up("IsWindow"), owner) != 0 {
		ccall(enable, owner, 1)
		ccall(up("SetForegroundWindow"), owner)
	}
	return d.result
}
func dialogWnd(h uintptr, m uint32, w, l uintptr) uintptr {
	d := dialogs[h]
	switch m {
	case 0x113:
		if d != nil && d.valid != nil && w == 2 {
			if !d.valid() {
				d.result = -1
				ccall(up("DestroyWindow"), h)
			}
			return 0
		}
		if d != nil && d.live != nil && w == 1 {
			body, visual := d.live()
			if d.cardRows == 0 {
				visual.Cards = nil
			}
			if body != d.body {
				d.body = body
				ccall(settext, d.bodyWin, ptr(strings.ReplaceAll(body, "\n", "\r\n")))
			}
			if !reflect.DeepEqual(d.visual, visual) {
				d.visual = visual
				var r rect
				ccall(getrect, h, uintptr(unsafe.Pointer(&r)))
				r.B = int32(82 + d.cardRows*90)
				ccall(invalidate, h, uintptr(unsafe.Pointer(&r)), 0)
			}
			return 0
		}
	case 0x100:
		if d != nil && d.live != nil && w == 27 {
			ccall(up("DestroyWindow"), h)
			return 0
		}
	case 0x111:
		if d != nil && d.valid != nil && !d.valid() {
			d.result = -1
			ccall(up("DestroyWindow"), h)
			return 0
		}
		if d != nil && w>>16 == 0 {
			for _, b := range d.choices {
				if int(w&0xffff) == b.id {
					d.result = b.id
					ccall(up("DestroyWindow"), h)
					return 0
				}
			}
		}
	case 0x10:
		ccall(up("DestroyWindow"), h)
		return 0
	case 0x2:
		if d != nil {
			d.closed = true
			if d.valid != nil {
				ccall(up("KillTimer"), h, 2)
			}
			if d.live != nil {
				ccall(up("KillTimer"), h, 1)
				delete(dialogs, h)
			}
		}
		return 0
	case 0xf:
		var p paint
		dc := ccall(up("BeginPaint"), h, uintptr(unsafe.Pointer(&p)))
		var r rect
		ccall(getrect, h, uintptr(unsafe.Pointer(&r)))
		fill(dc, 0, 0, int(r.R), int(r.B), paper)
		if d != nil {
			paintDialogVisual(dc, int(r.R), int(r.B), d)
		}
		ccall(up("EndPaint"), h, uintptr(unsafe.Pointer(&p)))
		return 0
	}
	primary := 0
	if d != nil {
		primary = d.primary
		if m == 0x2b && l != 0 {
			item := (*drawItem)(unsafe.Pointer(l))
			if item.Type == 4 {
				danger := d.visual.Kind == "warning" && int(item.ID) == 7 && len(d.choices) > 1
				symbol := "check"
				if int(item.ID) == 2 || int(item.ID) == 7 {
					symbol = "cross"
				}
				if len(d.choices) == 3 && int(item.ID) == 7 {
					symbol = "next"
				}
				drawStyledButton(item, int(item.ID) == primary && !danger, danger, symbol)
				return 1
			}
		}
	}
	if v, ok := auxPaint(h, m, w, l, primary); ok {
		return v
	}
	return ccall(defproc, h, uintptr(m), w, l)
}

func dialogTone(t string) uintptr {
	switch t {
	case "error":
		if dark {
			return rgb(255, 117, 117)
		}
		return rgb(172, 37, 48)
	case "warning":
		if dark {
			return rgb(255, 203, 85)
		}
		return rgb(154, 88, 16)
	case "blue", "info":
		return blue
	default:
		return green
	}
}
func dialogIcon(dc uintptr, x, y int, kind string, col uintptr) {
	// Geometric line art works without special fonts or emoji support.
	if kind == "warning" || kind == "error" {
		line(dc, x+17, y+2, x+2, y+29, col, 2)
		line(dc, x+2, y+29, x+32, y+29, col, 2)
		line(dc, x+32, y+29, x+17, y+2, col, 2)
		line(dc, x+17, y+11, x+17, y+20, col, 2)
		fill(dc, x+16, y+24, 3, 3, col)
		return
	}
	if kind == "info" {
		line(dc, x+17, y+11, x+17, y+27, col, 3)
		fill(dc, x+15, y+4, 4, 4, col)
		return
	}
	// Battery outline and checkmark.
	line(dc, x+2, y+6, x+28, y+6, col, 2)
	line(dc, x+28, y+6, x+28, y+26, col, 2)
	line(dc, x+28, y+26, x+2, y+26, col, 2)
	line(dc, x+2, y+26, x+2, y+6, col, 2)
	fill(dc, x+30, y+12, 3, 8, col)
	line(dc, x+8, y+16, x+13, y+21, col, 2)
	line(dc, x+13, y+21, x+22, y+11, col, 2)
}
func paintDialogVisual(dc uintptr, w, h int, d *dialogData) {
	col := dialogTone(d.visual.Kind)
	fill(dc, 0, 0, w, 70, header)
	fill(dc, 0, 70, w, 2, col)
	dialogIcon(dc, 19, 19, d.visual.Kind, col)
	txtRaw(dc, 66, 9, d.visual.Eyebrow, fontSmall, headerText)
	txtRaw(dc, 66, 30, short(d.title, (w-80)/11), fontTitle, headerText)
	cols := d.cardCols
	if cols < 1 {
		cols = 1
	}
	cw := (w - 40 - 10*(cols-1)) / cols
	for i, c := range d.visual.Cards {
		x, y := 20+(i%cols)*(cw+10), 82+(i/cols)*90
		color := dialogTone(c.Tone)
		fill(dc, x, y, cw, 80, grid)
		fill(dc, x+1, y+1, cw-2, 78, white)
		fill(dc, x+1, y+1, 3, 78, color)
		txtRaw(dc, x+12, y+7, short(c.Label, (cw-24)/7), fontSmall, muted)
		if d.visual.Wifi != nil && i == 3 {
			drawWifi(dc, x+12, y+28, *d.visual.Wifi, false)
		} else {
			txtRaw(dc, x+12, y+26, short(c.Value, (cw-24)/12), fontTitle, color)
		}
		txtRaw(dc, x+12, y+53, short(c.Detail, (cw-24)/7), fontSmall, ink)
		if c.Progress != nil && !(d.visual.Wifi != nil && i == 3) {
			fill(dc, x+12, y+71, cw-24, 4, grid)
			fill(dc, x+12, y+71, int(float64(cw-24)*(*c.Progress)), 4, color)
		}
	}
	fill(dc, 0, h-64, w, 1, grid)
}
func startApprovalChoice(owner uintptr, p Plan, mode, profile string, web bool) int {
	title := bilingual("Steuerung freigeben", "Enable control")
	if web {
		title = tr("Startfreigabe")
	}
	return showVisualChoice(owner, title, startApprovalText(p, mode, language(), profile, web), []dialogChoice{{6, bilingual("Ja", "Yes")}, {7, bilingual("Nein", "No")}}, 6, 7, startVisual(p, mode, language()))
}

func savedMessage(owner uintptr, title, path string) {
	showVisualChoice(owner, title, path, []dialogChoice{{1, "OK"}}, 1, 1, dialogVisual{Kind: "success", Eyebrow: bilingual("EXPORT ABGESCHLOSSEN", "EXPORT COMPLETE"), Cards: []dialogCard{{bilingual("Datei gespeichert", "File saved"), filepath.Base(path), bilingual("Im datierten Messordner", "In the dated measurement folder"), "green", nil}}})
}
