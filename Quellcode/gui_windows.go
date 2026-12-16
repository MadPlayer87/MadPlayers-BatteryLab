//go:build windows

package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var u = syscall.NewLazyDLL("user32.dll")
var g = syscall.NewLazyDLL("gdi32.dll")

func up(n string) *syscall.LazyProc { return u.NewProc(n) }
func gp(n string) *syscall.LazyProc { return g.NewProc(n) }

var create = up("CreateWindowExW")
var sendmsg = up("SendMessageW")
var settext = up("SetWindowTextW")
var gettext = up("GetWindowTextW")
var getlen = up("GetWindowTextLengthW")
var defproc = up("DefWindowProcW")
var invalidate = up("InvalidateRect")
var move = up("MoveWindow")
var enable = up("EnableWindow")
var msgbox = up("MessageBoxW")
var getrect = up("GetClientRect")
var textout = gp("TextOutW")
var selectobj = gp("SelectObject")
var deleteobj = gp("DeleteObject")
var fillrect = up("FillRect")
var makebrush = gp("CreateSolidBrush")
var makepen = gp("CreatePen")
var moveto = gp("MoveToEx")
var lineto = gp("LineTo")
var setcolor = gp("SetTextColor")
var setbk = gp("SetBkMode")

var strKeep [256]*uint16
var strPos int

func ptr(s string) uintptr {
	p, _ := syscall.UTF16PtrFromString(s)
	strKeep[strPos%len(strKeep)] = p
	strPos++
	return uintptr(unsafe.Pointer(p))
}

//go:uintptrescapes
func ccall(p *syscall.LazyProc, a ...uintptr) uintptr { r, _, _ := p.Call(a...); return r }
func rgb(r, g, b int) uintptr                         { return uintptr(r | g<<8 | b<<16) }

var ink = rgb(25, 40, 58)
var muted = rgb(89, 105, 124)
var paper = rgb(246, 248, 251)
var white = rgb(255, 255, 255)
var grid = rgb(222, 229, 237)
var green = rgb(17, 130, 91)
var orange = rgb(201, 99, 36)
var blue = rgb(33, 111, 186)
var purple = rgb(120, 79, 172)

type rect struct{ L, T, R, B int32 }
type pt struct{ X, Y int32 }
type msg struct {
	H       uintptr
	Message uint32
	W, L    uintptr
	Time    uint32
	P       pt
	Private uint32
}
type wndclass struct {
	Size, Style                                                uint32
	Proc                                                       uintptr
	ClsExtra, WndExtra                                         int32
	Instance, Icon, Cursor, Background, Menu, Class, IconSmall uintptr
}
type paint struct {
	DC                 uintptr
	Erase              int32
	R                  rect
	Restore, IncUpdate int32
	Reserved           [32]byte
}
type minmax struct{ Reserved, MaxSize, MaxPos, MinTrack, MaxTrack pt }

const (
	idPort       = 100
	idRefresh    = 101
	idConnect    = 102
	idStop       = 103
	idCycle      = 104
	idCharge     = 105
	idDischarge  = 106
	idDemo       = 107
	idOrig       = 108
	idExport     = 109
	idFolder     = 110
	idImport     = 111
	idPNG        = 112
	idChargeA    = 120
	idChargeV    = 121
	idEnd        = 122
	idDisA       = 123
	idDisV       = 124
	idRest       = 125
	idCycles     = 126
	idLimit      = 127
	idResult     = 130
	idTransport  = 131
	idAddress    = 132
	idDark       = 133
	idPhase      = 134
	idPrev       = 135
	idNext       = 136
	idGraph      = 137
	idMobile     = 138
	idReset      = 139
	idESP        = 143
	idCode       = 144
	idCodeLabel  = 145
	idLanguage   = 147
	idSupport    = 148
	idESPRestart = 149
	idESPDetails = 150
	idNetDiag    = 151
	idESPAddress = 152
	idSkipRest   = 153
	idApp        = 154
	idUpdate     = 155
)

var ctrl Controller
var mobile mobileServer
var hwnd, inst, font, fontSmall, fontBig, fontTitle uintptr
var controls = map[int]uintptr{}
var mainCaptions = map[int]string{}
var dims rect
var current View
var resultText string
var lastNote string
var dark bool
var sidebar, chargeBG, dischargeBG, pauseBG, header, headerText uintptr
var controlBrush, editBrush uintptr
var phaseSelected = -1
var phaseSignature string
var fullView View
var combined = true
var espDevices []espDevice
var espScanNote string
var lastESP espDevice
var scanBusy bool
var restartTarget espDevice
var restartStarted, nextRestartScan time.Time

func restartPending() bool { return !restartStarted.IsZero() }
func beginRestartWait(d espDevice) {
	restartTarget = d
	restartStarted = time.Now()
	nextRestartScan = restartStarted.Add(3 * time.Second)
	liveESP = espStatus{}
	espScanNote = "ESP32 startet neu – automatische Suche läuft …"
	if comboIndex(idTransport) == 1 {
		espDevices = []espDevice{{Name: d.Name, Address: d.Address, State: "UNVERIFIED"}}
		ccall(sendmsg, controls[idESP], 0x14b, 0, 0)
		comboAdd(idESP, espDevices[0].label())
		comboSelect(idESP, 0)
	}
}
func updateRestartWait() {
	if !restartPending() {
		return
	}
	now := time.Now()
	if now.Sub(restartStarted) >= 60*time.Second {
		restartStarted = time.Time{}
		espScanNote = "ESP32 nach Neustart nicht bereit – Netzwerkdiagnose / IP prüfen"
		return
	}
	if !scanBusy && !now.Before(nextRestartScan) {
		nextRestartScan = now.Add(4 * time.Second)
		startESPScan(false)
	}
}

var scanResults = make(chan espScanResult, 1)

type espScanResult struct {
	report     discoveryReport
	diagnostic bool
	mode       int
	direct     string
	started    time.Time
}

func isESPMode(m int) bool          { return m == 1 || m == 4 }
func codeForESP(d espDevice) string { return companionSavedCode(d) }

var liveESP espStatus
var pollBusy bool
var nextESPPoll time.Time

type espPollResult struct {
	target espDevice
	status espStatus
	err    error
}

var espPollResults = make(chan espPollResult, 1)

func selectedESP() (espDevice, bool) {
	m := comboIndex(idTransport)
	if m == 4 {
		a, e := normalizeESPAddress(get(idESPAddress))
		if e != nil {
			return espDevice{}, false
		}
		d := espDevice{Address: a, State: "UNVERIFIED"}
		if a == lastESP.Address {
			d.Name = lastESP.Name
		}
		return d, true
	}
	if m != 1 {
		return espDevice{}, false
	}
	i := comboIndex(idESP)
	if i < 0 || i >= len(espDevices) {
		return espDevice{}, false
	}
	return espDevices[i], true
}
func statusESP() (espDevice, bool) {
	ctrl.mu.Lock()
	if ctrl.p != nil {
		if p, ok := ctrl.p.(*tcpPort); ok && p.authenticated {
			a := ctrl.name
			ctrl.mu.Unlock()
			return espDevice{Address: a, State: "UNVERIFIED"}, true
		}
		ctrl.mu.Unlock()
		return espDevice{}, false
	}
	ctrl.mu.Unlock()
	return selectedESP()
}
func pollESP() {
	d, ok := statusESP()
	select {
	case r := <-espPollResults:
		pollBusy = false
		if !restartPending() && ok && sameESP(r.target, d) && r.err == nil && espStatusMatches(r.status, d) {
			liveESP = r.status
		}
	default:
	}
	if !ok {
		liveESP = espStatus{}
		return
	}
	if liveESP.Name != "" && !espStatusMatches(liveESP, d) {
		liveESP = espStatus{}
	}
	if restartPending() || pollBusy || time.Now().Before(nextESPPoll) {
		return
	}
	pollBusy = true
	nextESPPoll = time.Now().Add(2 * time.Second)
	go func(d espDevice) { s, e := queryESPStatus(d); espPollResults <- espPollResult{d, s, e} }(d)
}
func restartAllowed(v View) bool {
	d, ok := statusESP()
	return ok && espStatusMatches(liveESP, d) && liveESP.fresh(time.Now()) && liveESP.Detailed && liveESP.State == "CONNECTED" && liveESP.Idle && v.Connected && v.Name == d.Address && !v.Running && !v.StopUnconfirmed && !v.ResetPending && v.Last != nil && idleSample(*v.Last) && time.Since(v.Last.At) <= 3*time.Second
}
func showESPDetails() {
	if _, ok := statusESP(); !ok {
		alert("Kein ESP32 ausgewählt")
		return
	}
	showLiveVisual(hwnd, bilingual("ESP32-Status", "ESP32 status"), func() (string, dialogVisual) {
		d, ok := statusESP()
		return liveESPDetails(d, ok, liveESP, fullView.Connected, restartPending(), time.Now(), language())
	})
}

func comboIndex(id int) int     { return int(int32(ccall(sendmsg, controls[id], 0x147, 0, 0))) }
func comboAdd(id int, s string) { ccall(sendmsg, controls[id], 0x143, 0, ptr(display(s))) }
func comboSelect(id, n int)     { ccall(sendmsg, controls[id], 0x14e, uintptr(n), 0) }
func theme(d bool) {
	dark = d
	if dark {
		ink = rgb(228, 235, 244)
		muted = rgb(158, 174, 195)
		paper = rgb(17, 23, 33)
		white = rgb(28, 37, 50)
		grid = rgb(54, 68, 85)
		green = rgb(87, 219, 158)
		orange = rgb(255, 169, 96)
		blue = rgb(95, 173, 255)
		purple = rgb(191, 155, 250)
		sidebar = rgb(23, 31, 43)
		chargeBG = rgb(25, 57, 48)
		dischargeBG = rgb(64, 43, 32)
		pauseBG = rgb(34, 44, 58)
		header = rgb(12, 18, 27)
		headerText = ink
	} else {
		ink = rgb(25, 40, 58)
		muted = rgb(89, 105, 124)
		paper = rgb(246, 248, 251)
		white = rgb(255, 255, 255)
		grid = rgb(222, 229, 237)
		green = rgb(17, 130, 91)
		orange = rgb(201, 99, 36)
		blue = rgb(33, 111, 186)
		purple = rgb(120, 79, 172)
		sidebar = rgb(236, 241, 247)
		chargeBG = rgb(232, 246, 239)
		dischargeBG = rgb(253, 240, 229)
		pauseBG = rgb(244, 247, 250)
		header = rgb(24, 43, 65)
		headerText = rgb(255, 255, 255)
	}
	if controlBrush != 0 {
		ccall(deleteobj, controlBrush)
	}
	if editBrush != 0 {
		ccall(deleteobj, editBrush)
	}
	controlBrush = ccall(makebrush, sidebar)
	editBrush = ccall(makebrush, white)
	if hwnd != 0 {
		dwm := syscall.NewLazyDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
		if dwm.Find() == nil {
			b := int32(0)
			if dark {
				b = 1
			}
			ccall(dwm, hwnd, 20, uintptr(unsafe.Pointer(&b)), 4)
		}
		for id, h := range controls {
			if id == idPort || id == idTransport || id == idPhase || id == idLanguage || (id >= idChargeA && id <= idLimit) {
				p := syscall.NewLazyDLL("uxtheme.dll").NewProc("SetWindowTheme")
				if p.Find() == nil {
					name := "Explorer"
					if dark {
						name = "DarkMode_Explorer"
					}
					ccall(p, h, ptr(name), 0)
				}
			}
			ccall(invalidate, h, 0, 1)
		}
		ccall(invalidate, hwnd, 0, 1)
	}
}
func graphFile() string { return filepath.Join(dataDir(), "graph-layout.txt") }
func saveGraphLayout() {
	_ = os.MkdirAll(dataDir(), 0700)
	_ = os.WriteFile(graphFile(), []byte(strconv.FormatBool(combined)), 0600)
}
func themeFile() string { return filepath.Join(dataDir(), "theme.txt") }
func saveTheme() {
	_ = os.MkdirAll(dataDir(), 0700)
	_ = os.WriteFile(themeFile(), []byte(strconv.FormatBool(dark)), 0600)
}
func syncMode() {
	m := comboIndex(idTransport)
	v := ctrl.view(false)
	ccall(up("ShowWindow"), controls[idPort], boolnum(m == 0)*5)
	ccall(up("ShowWindow"), controls[idRefresh], boolnum(m == 0 || m == 1)*5)
	ccall(up("ShowWindow"), controls[idAddress], boolnum(m == 2 || m == 3)*5)
	ccall(up("ShowWindow"), controls[idESP], boolnum(m == 1)*5)
	ccall(up("ShowWindow"), controls[idESPAddress], boolnum(m == 4)*5)
	ccall(up("ShowWindow"), controls[idCode], boolnum(isESPMode(m))*5)
	ccall(up("ShowWindow"), controls[idCodeLabel], boolnum(isESPMode(m))*5)
	ccall(enable, controls[idESP], boolnum(!v.Connected))
	ccall(enable, controls[idCode], boolnum(!v.Connected))
	ccall(enable, controls[idTransport], boolnum(!v.Connected))
	ccall(enable, controls[idAddress], boolnum(!v.Connected))
	ccall(enable, controls[idESPAddress], boolnum(!v.Connected))
}
func updatePhasePicker(v View) {
	var b strings.Builder
	for i, p := range v.Phases {
		fmt.Fprintln(&b, phaseLabel(p, i))
	}
	sig := language() + b.String()
	if sig != phaseSignature {
		phaseSignature = sig
		if phaseSelected >= len(v.Phases) {
			phaseSelected = -1
		}
		ccall(sendmsg, controls[idPhase], 0x14b, 0, 0)
		comboAdd(idPhase, "Gesamtübersicht")
		for i, p := range v.Phases {
			comboAdd(idPhase, phaseLabel(p, i))
		}
		comboSelect(idPhase, phaseSelected+1)
	}
}
func resetGraph() { phaseSelected = -1; comboSelect(idPhase, 0) }

func fontMake(height, weight int) uintptr {
	return ccall(gp("CreateFontW"), uintptr(-height), 0, 0, 0, uintptr(weight), 0, 0, 0, 1, 0, 0, 5, 0, ptr("Segoe UI"))
}
func child(id int, cl, txt string, x, y, w, h int, style uintptr) uintptr {
	if cl == "BUTTON" || cl == "STATIC" {
		mainCaptions[id] = txt
		txt = tr(txt)
	}
	hnd := ccall(create, 0, ptr(cl), ptr(txt), 0x50000000|style, uintptr(x), uintptr(y), uintptr(w), uintptr(h), hwnd, uintptr(id), inst, 0)
	ccall(sendmsg, hnd, 0x30, font, 1)
	controls[id] = hnd
	return hnd
}
func label(id int, txt string, x, y, w, h int)  { child(id, "STATIC", txt, x, y, w, h, 0) }
func button(id int, txt string, x, y, w, h int) { child(id, "BUTTON", txt, x, y, w, h, 0x10000|0x000b) }
func edit(id int, txt string, x, y, w, h int) {
	child(id, "EDIT", txt, x, y, w, h, 0x00800000|0x10000|0x80)
}
func get(id int) string {
	h := controls[id]
	n := ccall(getlen, h)
	buf := make([]uint16, n+2)
	ccall(gettext, h, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return syscall.UTF16ToString(buf)
}
func set(id int, s string) {
	if _, ok := mainCaptions[id]; ok {
		s = tr(s)
	}
	ccall(settext, controls[id], ptr(s))
}
func alert(s string) { themedMessage(hwnd, display(s), "BatteryLab", 0x30) }
func confirm(s string) bool {
	return themedMessage(hwnd, display(s), tr("BatteryLab – Freigabe"), 0x34|0x100) == 6
}
func refreshPorts() {
	prev := get(idPort)
	ccall(sendmsg, controls[idPort], 0x14b, 0, 0)
	ps := ports()
	for i, p := range ps {
		ccall(sendmsg, controls[idPort], 0x143, 0, ptr(p))
		if p == prev {
			ccall(sendmsg, controls[idPort], 0x14e, uintptr(i), 0)
		}
	}
	if prev != "" {
		set(idPort, prev)
	} else if len(ps) > 0 {
		ccall(sendmsg, controls[idPort], 0x14e, 0, 0)
	}
}
func refreshESP() { startESPScan(false) }
func startESPScan(diagnostic bool) {
	if scanBusy {
		return
	}
	if !diagnostic && ctrl.view(false).Connected {
		return
	}
	m := comboIndex(idTransport)
	direct := lastESP.Address
	if d, ok := selectedESP(); ok {
		direct = d.Address
	}
	scanBusy = true
	set(idRefresh, "Suche …")
	if !diagnostic && !restartPending() {
		espScanNote = "ESP32-Netzwerksuche läuft …"
	}
	started := time.Now()
	go func() { scanResults <- espScanResult{scanESP(direct), diagnostic, m, direct, started} }()
}
func finishESPScan() {
	select {
	case r := <-scanResults:
		scanBusy = false
		set(idRefresh, "Suchen")
		if restartPending() && !r.diagnostic {
			if !r.started.Before(restartStarted.Add(3 * time.Second)) {
				if d, ok := restartCandidate(r.report.Devices, restartTarget); ok {
					if comboIndex(idTransport) == 1 {
						espDevices = []espDevice{d}
						ccall(sendmsg, controls[idESP], 0x14b, 0, 0)
						comboAdd(idESP, d.label())
						comboSelect(idESP, 0)
					} else if comboIndex(idTransport) == 4 {
						set(idESPAddress, d.Address)
					}
					espScanNote = "ESP32 Neustart: " + d.label()
					if d.State == "READY" {
						restartStarted = time.Time{}
						liveESP = espStatus{}
						nextESPPoll = time.Time{}
						espScanNote = "ESP32 wieder bereit – Verbinden auswählen"
					}
				}
			}
		} else if !restartPending() && !ctrl.view(false).Connected && comboIndex(idTransport) == 1 && r.mode == 1 {
			prev, had := selectedESP()
			oldCode := get(idCode)
			espDevices = mergeLastESP(r.report.Devices, lastESP)
			ccall(sendmsg, controls[idESP], 0x14b, 0, 0)
			selected := 0
			// Prefer the previous selection, then the last authenticated device.
			preferred := lastESP
			if had {
				preferred = prev
			}
			for i, d := range espDevices {
				comboAdd(idESP, d.label())
				if preferred.Name != "" && d.Name == preferred.Name || d.Address == preferred.Address {
					selected = i
				}
			}
			if len(espDevices) > 0 {
				comboSelect(idESP, selected)
				d := espDevices[selected]
				if had && sameESP(prev, d) && oldCode != "" {
					set(idCode, oldCode)
				} else {
					set(idCode, codeForESP(d))
				}
				espScanNote = fmt.Sprintf("%d ESP32 gefunden – %s", len(r.report.Devices), d.label())
				if d.State == "UNVERIFIED" {
					espScanNote = "Keine UDP-Antwort – letzte IP gespeichert; Verbinden versucht authentifizierten Direktzugriff."
				}
			} else {
				comboAdd(idESP, "Kein ESP32 gefunden")
				comboSelect(idESP, 0)
				espScanNote = "Kein ESP32 gefunden – Netzwerkdiagnose oder IP manuell verwenden"
			}
		}
		if r.diagnostic {
			var b strings.Builder
			fmt.Fprintf(&b, "%s\nUDP 5001 | TCP 5000\n", tr("Netzwerkdiagnose (nur lesend)"))
			for _, line := range r.report.Lines {
				fmt.Fprintln(&b, line)
			}
			fmt.Fprintf(&b, "\n%s: %d\n", tr("Gefundene ESP32"), len(r.report.Devices))
			for _, d := range r.report.Devices {
				fmt.Fprintln(&b, d.label())
			}
			if r.direct != "" {
				fmt.Fprintf(&b, "\n%s: %s\n", tr("Direktziel"), r.direct)
			}
			fmt.Fprintln(&b, "\n"+tr("TX bedeutet gesendet, nicht zugestellt. Ohne RX: Firewall, WLAN-Isolation, VLAN oder IP prüfen. Keine TCP-Steuersitzung geöffnet."))
			text := b.String()
			path, err := measurementFile("_Netzwerkdiagnose.txt")
			if err == nil {
				err = os.WriteFile(path, []byte(text), 0600)
			}
			if err == nil {
				text += "\n" + path
			} else {
				text += "\n" + err.Error()
			}
			alert(text)
		}
	default:
	}
}
func initControls() {
	font = fontMake(16, 400)
	fontSmall = fontMake(14, 400)
	fontBig = fontMake(25, 600)
	fontTitle = fontMake(22, 600)
	label(200, "GERÄTEVERBINDUNG", 18, 100, 250, 22)
	child(idTransport, "COMBOBOX", "", 18, 124, 262, 180, 0x10000|0x200000|3|0x210)
	for _, m := range []string{"USB / COM", "ESP32-S3 · automatisch", "TCP Monitor · manuell", "TCP Watchdog · ältere Bridge", "ESP32-S3 · IP manuell"} {
		comboAdd(idTransport, m)
	}
	comboSelect(idTransport, 0)
	child(idPort, "COMBOBOX", "", 18, 156, 158, 180, 0x10000|0x200000|2)
	button(idRefresh, "Suchen", 182, 156, 98, 28)
	edit(idAddress, "192.168.1.50:5000", 18, 156, 262, 28)
	edit(idESPAddress, lastESP.Address, 18, 156, 262, 28)
	child(idESP, "COMBOBOX", "", 18, 156, 158, 260, 0x10000|0x200000|3|0x210)
	ccall(sendmsg, controls[idESP], 0x160, 360, 0)
	label(idCodeLabel, "Code", 18, 192, 50, 24)
	child(idCode, "EDIT", "", 74, 188, 206, 28, 0x00800000|0x10000|0x80|0x20)
	ccall(sendmsg, controls[idCode], 0xc5, 64, 0)
	button(idConnect, "Verbinden", 18, 220, 262, 32)
	label(201, "ZYKLUSPARAMETER", 18, 261, 250, 24)
	for i, field := range parameterFields {
		y := 289 + i*31
		label(210+i, field.label, 18, y+4, 165, 24)
		numericCombo(idChargeA+i, i, 185, y, 95)
	}
	button(idCycle, "Zyklus starten", 18, 546, 262, 36)
	button(idCharge, "Nur laden", 18, 589, 127, 30)
	button(idDischarge, "Nur entladen", 153, 589, 127, 30)
	button(idStop, "STOPP", 18, 626, 127, 38)
	button(idReset, "CLEAR", 153, 626, 127, 38)
	button(idDemo, "Zyklus-Demo", 18, 675, 127, 30)
	button(idOrig, "Original-Log", 153, 675, 127, 30)
	button(idSkipRest, "Ruhepause überspringen", 18, 675, 262, 30)
	ccall(up("ShowWindow"), controls[idSkipRest], 0)
	button(idExport, "CSV exportieren", 18, 712, 262, 30)
	button(idFolder, "Messordner öffnen", 18, 749, 262, 30)
	button(idImport, "CSV öffnen", 18, 786, 127, 29)
	button(idPNG, "PNG exportieren", 153, 786, 127, 29)
	button(idDark, "Dark / Light", 480, 30, 105, 32)
	button(idMobile, "Web-Interface", 590, 30, 120, 32)
	button(idFlasher, "ESP32 Firmware", 715, 30, 138, 32)
	button(idApp, "App-Einstellungen", 858, 30, 138, 32)
	button(idSupport, "Projekt unterstützen", 480, 65, 200, 24)
	button(idUpdate, "Updates", 1001, 65, 96, 24)
	button(idESPDetails, "ESP32 Status", 690, 65, 136, 24)
	button(idESPRestart, "ESP32 Neustart", 836, 65, 160, 24)
	child(idLanguage, "COMBOBOX", "", 1001, 30, 96, 150, 0x10000|0x200000|3|0x210)
	comboAdd(idLanguage, "Deutsch")
	comboAdd(idLanguage, "English")
	comboSelect(idLanguage, int(boolnum(language() == "en")))
	button(idPrev, "‹", 310, phaseNavY, 35, 27)
	child(idPhase, "COMBOBOX", "", 351, phaseNavY, 310, 320, 0x10000|0x200000|3|0x210)
	comboAdd(idPhase, "Gesamtübersicht")
	comboSelect(idPhase, 0)
	button(idNext, "›", 667, phaseNavY, 35, 27)
	button(idGraph, "4 Einzelgrafen", 710, phaseNavY, 180, 27)
	button(idCell, "Zellprofil", 18, 822, 127, 30)
	button(idPDF, "PDF-Bericht", 153, 822, 127, 30)
	button(idNetDiag, "Netzwerkdiagnose", 18, 859, 262, 28)
	child(idResult, "EDIT", "", 310, 620, 600, 100, 0x00800000|0x800|0x4|0x40|0x200000)
	ccall(sendmsg, controls[idResult], 0x30, fontSmall, 1)
	syncMode()
	refreshPorts()
}
func plan() (Plan, error) {
	a := make([]float64, 8)
	for i := range a {
		v, e := numericValue(get(idChargeA+i), parameterFields[i].integer)
		if e != nil || math.IsNaN(v) || math.IsInf(v, 0) {
			return Plan{}, fmt.Errorf("%s: ungültiger Zahlenwert", parameterFields[i].label)
		}
		a[i] = v
	}
	if a[6] != math.Trunc(a[6]) || a[6] < 1 || a[6] > 20 {
		return Plan{}, fmt.Errorf("Zyklen: ganze Zahl 1–20")
	}
	return Plan{a[0], a[1], a[2], a[3], a[4], a[5], a[7], int(a[6])}, nil
}
func command(id int) {
	hideGraphHover(hwnd)
	var err error
	switch id {
	case idLanguage:
		lang := "de"
		if comboIndex(idLanguage) == 1 {
			lang = "en"
		}
		if lang != language() {
			if e := saveLanguage(lang); e != nil {
				alert(e.Error())
				comboSelect(idLanguage, int(boolnum(language() == "en")))
				break
			}
			applyMainLanguage()
		}
	case idUpdate:
		openUpdate()
	case idSupport:
		r := ccall(syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW"), hwnd, ptr("open"), ptr(supportURL), 0, 0, 1)
		if r <= 32 {
			alert(tr("Unterstützungsseite konnte nicht geöffnet werden.") + "\n" + supportURL)
		}
	case idESPDetails:
		showESPDetails()
	case idNetDiag:
		startESPScan(true)
	case idESPRestart:
		if !restartAllowed(ctrl.view(false)) {
			err = fmt.Errorf("ESP32-Neustart nur bei bestätigtem Stillstand und aktiver ESP32-Verbindung")
			break
		}
		if confirm("ESP32 jetzt neu starten? Verbindung wird getrennt; kein automatischer Teststart.") {
			d := espDevice{Name: liveESP.Name, Address: liveESP.Address, State: "UNVERIFIED"}
			err = ctrl.restartESP()
			if err == nil {
				beginRestartWait(d)
			}
		}
	case idFlasher:
		showFlasher()
	case idCell:
		showCells()
	case idPDF:
		var r CellReport
		r, err = ctrl.report()
		if err == nil {
			err = exportReport(r, hwnd)
		}
	case idMobile:
		showWeb()
	case idApp:
		showAppSettings()
	case idGraph:
		combined = !combined
		saveGraphLayout()
	case idDark:
		theme(!dark)
		saveTheme()
	case idESP:
		i := comboIndex(idESP)
		if i >= 0 && i < len(espDevices) {
			set(idCode, codeForESP(espDevices[i]))
			espScanNote = espDevices[i].label()
		}
	case idTransport:
		restartStarted = time.Time{}
		syncMode()
		if comboIndex(idTransport) == 1 {
			refreshESP()
		} else if comboIndex(idTransport) == 4 {
			if d, ok := selectedESP(); ok {
				set(idCode, codeForESP(d))
			} else {
				set(idCode, "")
			}
		}
	case idPhase:
		phaseSelected = comboIndex(idPhase) - 1
	case idPrev:
		if phaseSelected >= 0 {
			phaseSelected--
			comboSelect(idPhase, phaseSelected+1)
		}
	case idNext:
		if phaseSelected+1 < len(fullView.Phases) {
			phaseSelected++
			comboSelect(idPhase, phaseSelected+1)
		}
	case idRefresh:
		if comboIndex(idTransport) == 1 {
			refreshESP()
		} else {
			refreshPorts()
		}
	case idConnect:
		if restartPending() {
			break
		}
		if ctrl.view(false).Connected {
			if !ctrl.view(false).Running || confirm("Laufenden Test abbrechen und Verbindung trennen?") {
				ctrl.disconnect()
			}
		} else {
			m := comboIndex(idTransport)
			name := get(idPort)
			if isESPMode(m) {
				d, ok := selectedESP()
				if !ok {
					err = fmt.Errorf("Kein ESP32 ausgewählt oder ungültige IP-Adresse")
					break
				}
				code := strings.TrimSpace(get(idCode))
				if !validPairCode(code) {
					err = fmt.Errorf("Bitte den 64-stelligen ESP32-Verbindungscode eingeben")
					break
				}
				// Fresh discovery is advisory; direct access is always authenticated.
				if espStatusMatches(liveESP, d) && liveESP.fresh(time.Now()) {
					if err = discoveryStatusError(liveESP.State); err != nil {
						break
					}
					if d.Name == "" {
						d.Name = liveESP.Name
					}
				}
				err = ctrl.connectWithCode(d.Address, 1, code)
				if err != nil && tcpDialTimeout(err) {
					liveESP = espStatus{}
					if m == 1 {
						startESPScan(false)
					}
					err = fmt.Errorf("ESP32 TCP-Port 5000 nicht erreichbar (%s). IP-Adresse, Neustartstatus und Netzwerk prüfen. %w", d.Address, err)
				}
				if err == nil {
					lastESP = d
					lastESP.State = "UNVERIFIED"
					if e := saveLastESP(lastESP); e != nil {
						alert("ESP32-Adresse konnte nicht gespeichert werden: " + e.Error())
					}
					set(idESPAddress, d.Address)
					key := espCodeKey(d)
					if key != "" && storedCode(key) != code && confirm("ESP32-Verbindungscode verschlüsselt für dieses Windows-Benutzerkonto speichern?\nDann wird er bei der nächsten Auswahl automatisch geladen.") {
						if e := storeCode(key, code); e != nil {
							alert("Code konnte nicht gespeichert werden: " + e.Error())
						}
					}
				}
			} else {
				if m != 0 {
					name = get(idAddress)
				}
				if m == 3 {
					m = 1
				}
				err = ctrl.connectMode(name, m)
			}
			if err == nil {
				resetGraph()
			}
		}
	case idCycle, idCharge, idDischarge:
		p, e := plan()
		if e != nil {
			err = e
			break
		}
		v := ctrl.view(false)
		if !v.Connected || v.Last == nil {
			err = fmt.Errorf("Zuerst Gerät verbinden und Messdaten abwarten")
			break
		}
		if e = p.validate(v.Last.Product); e != nil {
			err = e
			break
		}
		mode := "cycle"
		if id == idCharge {
			mode = "charge"
		}
		if id == idDischarge {
			mode = "discharge"
		}
		profileInfo := tr("Kein Zellprofil gewählt")
		if v.NextCell.Profile.valid() {
			profileInfo = fmt.Sprintf(bilingual("Zellprofil: %s / %.3g Ah / %s", "Cell profile: %s / %.3g Ah / %s"), v.NextCell.Profile.Name, v.NextCell.Profile.Ah, v.NextCell.CellID)
		}
		if startApprovalChoice(hwnd, p, mode, profileInfo, false) == 6 {
			choice := clearChoice(hwnd, false)
			if choice == 6 || choice == 7 {
				err = ctrl.startWithClear(p, mode, choice == 6)
				if err == nil && choice == 7 {
					resetGraph()
				}
			}
		}
	case idSkipRest:
		v := ctrl.view(false)
		if confirm("Ruhepause vorzeitig beenden und nächste Phase starten? Nur bei geprüftem Zellzustand und unter Aufsicht.") {
			err = ctrl.skipRest(v.Index, v.RestSince)
		}
	case idStop:
		err = ctrl.stop()
	case idReset:
		if confirm("CLEAR: Gerätezähler und Messansicht löschen?\nNur im Stillstand. Kurven und Ergebnisse werden vorher als CSV archiviert. Sollwerte bleiben erhalten.") {
			err = ctrl.reset()
		}
	case idDemo:
		n, e := strconv.Atoi(strings.TrimSpace(get(idCycles)))
		if e != nil {
			err = fmt.Errorf("Demo: ganze Zahl 1–20")
			break
		}
		err = ctrl.demoCycleN(n)
		if err == nil {
			resetGraph()
		}
	case idOrig:
		err = ctrl.demoOriginal()
		if err == nil {
			resetGraph()
		}
	case idExport:
		var path string
		path, err = measurementFile("_Export.csv")
		if err == nil {
			err = ctrl.export(path)
			if err == nil {
				savedMessage(hwnd, tr("CSV gespeichert:"), path)
			}
		}
	case idImport:
		path := chooseFile()
		if path != "" {
			err = ctrl.importFile(path)
			if err == nil {
				resetGraph()
			}
		}
	case idPNG:
		var path string
		path, err = measurementFile("_Kurven.png")
		if err == nil {
			err = savePNG(path, ctrl.viewPhase(true, phaseSelected))
			if err == nil {
				savedMessage(hwnd, tr("PNG gespeichert:"), path)
			}
		}
	case idFolder:
		var dir string
		dir, err = ensureMeasurementDir()
		if err == nil {
			r := ccall(syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW"), hwnd, ptr("open"), ptr(dir), 0, 0, 1)
			if r <= 32 {
				err = fmt.Errorf("Ordner konnte nicht geöffnet werden")
			}
		}
	}
	if err != nil {
		alert(err.Error())
	}
	update()
}
func applyMainLanguage() {
	for id, caption := range mainCaptions {
		set(id, caption)
	}
	transport := comboIndex(idTransport)
	ccall(sendmsg, controls[idTransport], 0x14b, 0, 0)
	for _, m := range []string{"USB / COM", "ESP32-S3 · automatisch", "TCP Monitor · manuell", "TCP Watchdog · ältere Bridge", "ESP32-S3 · IP manuell"} {
		comboAdd(idTransport, m)
	}
	comboSelect(idTransport, transport)
	// Keep COM, address, pairing code, all numeric inputs, current test and phase selection.
	phaseSignature = ""
	resultText = ""
	if mobile.running() {
		set(idMobile, "Web aktiv")
	}
	if companion.running() {
		set(idApp, companion.caption())
	}
	updatePhasePicker(fullView)
	syncMode()
	update()
}
func layout() {
	ccall(getrect, hwnd, uintptr(unsafe.Pointer(&dims)))
	w, h := int(dims.R), int(dims.B)
	rw := w - 322
	if rw < 100 {
		rw = 100
	}
	rh := resultPanelHeight(h)
	ccall(move, controls[idResult], 310, uintptr(h-rh-25), uintptr(rw), uintptr(rh), 1)
}

var earlyDialogOpen bool

func checkEarlyDialog() {
	// The modal dialog pumps messages, including timers; guard against re-entry.
	if earlyDialogOpen || modalDialogOpen() {
		return
	}
	v := ctrl.view(false)
	if v.EarlyStop == nil {
		return
	}
	d := *v.EarlyStop
	earlyDialogOpen = true
	defer func() { earlyDialogOpen = false }()
	body := fmt.Sprintf(bilingual(
		"Der YPSDZ hat die erste Ladephase nahe der Ladeschlussspannung beendet. Der Sollstrom kann dabei bereits erreicht worden sein. Das reguläre Ladeende per Endstrom wurde nicht bestätigt.\n\nSpannung: %.3f V (Soll %.2f V)\nBisheriger Spitzenstrom: %.2f A (Soll %.1f A)\nEndstrom: %.1f A – reguläres Ladeende nicht bestätigt.\n\nDie Zelle könnte bereits voll sein. Auch Zellwiderstand, Kontaktprobleme oder ein Gerätefehler sind möglich. Stillstand wurde bestätigt. Zellzustand und Anschlüsse prüfen.\n\nMit der Ruhepause und anschließend Entladen fortfahren?",
		"The YPSDZ stopped the initial charge near the charge voltage limit. The target current may already have been reached. Normal end-current completion was not confirmed.\n\nVoltage: %.3f V (target %.2f V)\nPeak current so far: %.2f A (target %.1f A)\nEnd current: %.1f A – normal charge completion not confirmed.\n\nThe cell may already be full. Cell resistance, poor contacts or a device fault are also possible. Idle has been confirmed. Check the cell and connections.\n\nContinue with the rest period and then discharge?"), d.PeakV, d.TargetV, d.PeakA, d.TargetA, d.EndA)
	if d.PeakV > d.TargetV+.020001 {
		body = bilingual("WARNUNG: Die gemessene Spannung lag über dem eingestellten Grenzwert. Ladegerät, Spannungsmessung und Zelle prüfen. Nicht als reguläre Vollladung werten.\n\n", "WARNING: The measured voltage exceeded the programmed limit. Check the tester, voltage measurement and cell. Do not treat this as a normal full charge.\n\n") + body
	}
	choice := showDialog(hwnd, bilingual("Ladeende ohne bestätigten Endstrom", "Charge stopped without confirmed end current"), body, []dialogChoice{{6, bilingual("Zyklus fortsetzen", "Continue cycle")}, {7, bilingual("Zyklus abbrechen", "Abort cycle")}}, 6, 7, earlyVisual(language(), d.PeakV, d.TargetV, d.PeakA, d.TargetA, d.EndA), nil, func() bool { return ctrl.earlyDecisionPending(d.DecisionAt) })
	if choice == -1 {
		return
	}
	if err := ctrl.reviewEarly(d.DecisionAt, choice == 6); err != nil && err != errEarlyDecisionChanged {
		alert(err.Error())
	}
}

var lastAppScan time.Time

func applyAppScan() {
	if scanBusy || restartPending() || fullView.Connected || comboIndex(idTransport) != 1 {
		return
	}
	ctrl.mu.Lock()
	stamp := ctrl.companionDiscoveredAt
	ds := append([]espDevice(nil), ctrl.companionDiscovered...)
	local := ctrl.companionLocalTarget
	ctrl.mu.Unlock()
	if stamp.IsZero() || !stamp.After(lastAppScan) {
		return
	}
	lastAppScan = stamp
	prev, had := selectedESP()
	oldCode := get(idCode)
	espDevices = mergeLastESP(mergeLastESP(ds, lastESP), local)
	ccall(sendmsg, controls[idESP], 0x14b, 0, 0)
	selected := 0
	for i, d := range espDevices {
		comboAdd(idESP, d.label())
		if had && sameESP(prev, d) || !had && sameESP(lastESP, d) {
			selected = i
		}
	}
	if len(espDevices) == 0 {
		comboAdd(idESP, "Kein ESP32 gefunden")
		comboSelect(idESP, 0)
		set(idCode, "")
	} else {
		comboSelect(idESP, selected)
		d := espDevices[selected]
		if had && sameESP(prev, d) && oldCode != "" {
			set(idCode, oldCode)
		} else {
			set(idCode, codeForESP(d))
		}
	}
	espScanNote = fmt.Sprintf("App: %d ESP32 gefunden", len(ds))
}

// Only the GUI thread updates controls; the HTTP worker records the successful selection.
var lastAppSelectionEpoch uint64

func applyAppSelection() {
	ctrl.mu.Lock()
	epoch, mode, name, code := ctrl.companionSelectionEpoch, ctrl.companionSelectionMode, ctrl.name, ctrl.companionCode
	valid := ctrl.p != nil && epoch != 0 && epoch == ctrl.connectionEpoch && epoch != lastAppSelectionEpoch
	devices := append([]espDevice(nil), ctrl.companionDiscovered...)
	ctrl.mu.Unlock()
	if !valid {
		return
	}
	lastAppSelectionEpoch = epoch
	switch mode {
	case "usb":
		comboSelect(idTransport, 0)
		refreshPorts()
		set(idPort, name)
	case "monitor":
		comboSelect(idTransport, 2)
		set(idAddress, name)
	case "watchdog":
		comboSelect(idTransport, 3)
		set(idAddress, name)
	case "manual", "esp":
		d := espDevice{Address: name, State: "UNVERIFIED"}
		for _, candidate := range devices {
			if candidate.Address == name {
				d = candidate
				break
			}
		}
		if d.Name == "" && lastESP.Address == name {
			d.Name = lastESP.Name
		}
		lastESP = d
		_ = saveLastESP(d)
		set(idESPAddress, name)
		if mode == "manual" {
			comboSelect(idTransport, 4)
		} else {
			comboSelect(idTransport, 1)
			espDevices = mergeLastESP(devices, d)
			ccall(sendmsg, controls[idESP], 0x14b, 0, 0)
			selected := 0
			for i, x := range espDevices {
				comboAdd(idESP, x.label())
				if x.Address == name {
					selected = i
				}
			}
			comboSelect(idESP, selected)
		}
		set(idCode, code)
	}
	resetGraph()
	syncMode()
}

func update() {
	appCaption := companion.caption()
	if get(idApp) != appCaption {
		set(idApp, appCaption)
		ccall(invalidate, controls[idApp], 0, 1)
	}
	webCaption := tr("Web-Interface")
	if mobile.running() {
		webCaption = tr("Web aktiv")
	}
	if get(idMobile) != webCaption {
		set(idMobile, webCaption)
		ccall(invalidate, controls[idMobile], 0, 1)
	}
	wasRunning := fullView.Running
	fullView = ctrl.view(false)
	finishESPScan()
	applyAppSelection()
	applyAppScan()
	// Remote selection reuses the exact locally entered Windows code, not a
	// potentially stale DPAPI entry. Never read Win32 controls on HTTP workers.
	if d, ok := selectedESP(); ok {
		ctrl.setCompanionLocalSelection(d, strings.TrimSpace(get(idCode)))
	} else {
		ctrl.setCompanionLocalSelection(espDevice{}, "")
	}
	updateRestartWait()
	pollESP()
	_, hasESP := selectedESP()
	ccall(enable, controls[idESPDetails], boolnum(hasESP))
	ccall(enable, controls[idNetDiag], boolnum(!scanBusy))
	ccall(enable, controls[idESPRestart], boolnum(restartAllowed(fullView)))
	if fullView.Running && !wasRunning {
		resetGraph()
	}
	updatePhasePicker(fullView)
	current = ctrl.viewPhase(true, phaseSelected)
	if len(current.Phases) == 0 && !current.Demo {
		if p, err := plan(); err == nil {
			current.GraphAxes = graphAxes(current.hoverPoints, p, nil, -1)
		}
	}
	v := current
	if combined {
		set(idGraph, "4 Einzelgrafen")
	} else {
		set(idGraph, "V/A kombiniert")
	}
	syncMode()
	ccall(enable, controls[idPrev], boolnum(phaseSelected >= 0))
	ccall(enable, controls[idNext], boolnum(phaseSelected+1 < len(v.Phases)))
	if v.Connected {
		set(idConnect, "Trennen")
	} else {
		set(idConnect, "Verbinden")
	}
	for _, id := range []int{idCycle, idCharge, idDischarge} {
		allow := v.RemoteMode != 2 && v.Connected && !v.Running && !v.StopUnconfirmed && !v.ResetPending && v.Last != nil && v.Last.Mode <= 2 && v.Last.A <= .05 && time.Since(v.Last.At) <= 5*time.Second
		ccall(enable, controls[id], boolnum(allow))
	}
	for i := idChargeA; i <= idLimit; i++ {
		ccall(enable, controls[i], boolnum(!v.Running && !v.ResetPending))
	}
	for _, id := range []int{idPort, idDemo, idOrig, idImport} {
		ccall(enable, controls[id], boolnum(!v.Connected))
	}
	pause := fullView.Running && fullView.State == "Ruhepause"
	ccall(up("ShowWindow"), controls[idSkipRest], boolnum(pause)*5)
	for _, id := range []int{idDemo, idOrig} {
		ccall(up("ShowWindow"), controls[id], boolnum(!pause)*5)
	}
	ccall(enable, controls[idSkipRest], boolnum(pause && fullView.Connected && !fullView.StopUnconfirmed && fullView.Last != nil && idleSample(*fullView.Last) && time.Since(fullView.Last.At) <= 5*time.Second))
	ccall(enable, controls[idRefresh], boolnum(!v.Connected && !scanBusy))
	ccall(enable, controls[idConnect], boolnum(v.Connected || (!scanBusy && !restartPending())))
	ccall(enable, controls[idStop], boolnum(v.Connected && (v.ResetPending || v.Running || v.StopUnconfirmed || v.Last == nil || !idleSample(*v.Last))))
	ccall(enable, controls[idReset], boolnum(v.Connected && !v.Running && !v.StopUnconfirmed && !v.ResetPending && v.Last != nil && idleSample(*v.Last) && time.Since(v.Last.At) <= 5*time.Second))
	if v.ResetPending {
		set(idReset, "Warte …")
	} else {
		set(idReset, "CLEAR")
	}
	ccall(enable, controls[idExport], boolnum(v.HasPoints))
	ccall(enable, controls[idPNG], boolnum(len(v.Points) > 0))
	ccall(enable, controls[idFlasher], boolnum(!v.Connected && !v.Running && !v.ResetPending))
	ccall(enable, controls[idCell], boolnum(!v.Running && !v.ResetPending))
	ccall(enable, controls[idPDF], boolnum(v.HasPoints && !v.Running && !v.ResetPending))
	var b strings.Builder
	fmt.Fprintln(&b, display("ZYKLUSPROTOKOLL  |  Start (vor Last) → Ende (letzter Aktivwert)"))
	if v.Cell.Profile.valid() {
		fmt.Fprintf(&b, display("Messprofil: %s | %s | %.3g Ah / %.1f Wh Nennwert\n"), v.Cell.Profile.Name, v.Cell.CellID, v.Cell.Profile.Ah, v.Cell.Profile.Ah*v.Cell.Profile.V)
	}
	if v.NextCell.Profile.valid() {
		fmt.Fprintf(&b, display("Nächster Test: %s | %s | %.3g Ah / %.1f Wh\n"), v.NextCell.Profile.Name, v.NextCell.CellID, v.NextCell.Profile.Ah, v.NextCell.Profile.Ah*v.NextCell.Profile.V)
		if p, e := plan(); e == nil && p.DischargeA > 0 {
			fmt.Fprintf(&b, display("     Theoretische CC-Entladezeit bei %.1f A: %.2f h\n"), p.DischargeA, v.NextCell.Profile.Ah/p.DischargeA)
		}
	}
	if v.RemoteMode == 2 && v.Connected {
		fmt.Fprintln(&b, display("Raw TCP: Monitor / STOPP; Start gesperrt."))
	}
	if phaseSelected >= 0 {
		fmt.Fprintln(&b, display("Diagramm: ")+display(v.GraphLabel)+display(" | Digitalanzeigen: letzte Live-/Messwerte"))
		if len(v.Points) > 0 {
			p := v.Points[len(v.Points)-1]
			fmt.Fprintf(&b, display("Ausgewählte Phase: %.3f Ah / %.3f Wh / %.1f min\n"), p.Ah, p.Wh, p.T/60)
			if phaseSelected < len(v.Results) {
				r := v.Results[phaseSelected]
				fmt.Fprintf(&b, display("Start: %s  |  Ende: %s  |  %s\n"), voltageLabel(r.StartV), voltageLabel(r.EndV), display(r.Status))
			} else if v.Running && phaseSelected == v.Index && v.State != "Ruhepause" {
				fmt.Fprintf(&b, display("Start: %s  |  zuletzt: %s\n"), voltageLabel(v.PhaseStartV), voltageLabel(v.PhaseEndV))
			}
		} else {
			fmt.Fprintln(&b, display("Für diese Phase liegen noch keine Daten vor."))
		}
	}
	b.WriteString(cycleProtocol(v, language()))
	s := strings.ReplaceAll(strings.TrimRight(b.String(), "\n"), "\n", "\r\n")
	if s != resultText {
		set(idResult, s)
		// EM_SETSEL: caret at end; EM_SCROLLCARET: reveal last line.
		end := uintptr(len(syscall.StringToUTF16(s)) - 1)
		ccall(sendmsg, controls[idResult], 0x00b1, end, end)
		ccall(sendmsg, controls[idResult], 0x00b7, 0, 0)
		resultText = s
	}
	ccall(invalidate, hwnd, 0, 0)
}
func boolnum(b bool) uintptr {
	if b {
		return 1
	}
	return 0
}
func fill(dc uintptr, x, y, w, h int, col uintptr) {
	if w <= 0 || h <= 0 {
		return
	}
	r := rect{int32(x), int32(y), int32(x + w), int32(y + h)}
	b := ccall(makebrush, col)
	ccall(fillrect, dc, uintptr(unsafe.Pointer(&r)), b)
	ccall(deleteobj, b)
}
func txt(dc uintptr, x, y int, s string, f, col uintptr) { txtRaw(dc, x, y, display(s), f, col) }
func txtRaw(dc uintptr, x, y int, s string, f, col uintptr) {
	p, _ := syscall.UTF16FromString(s)
	old := ccall(selectobj, dc, f)
	ccall(setcolor, dc, col)
	ccall(setbk, dc, 1)
	ccall(textout, dc, uintptr(x), uintptr(y), uintptr(unsafe.Pointer(&p[0])), uintptr(len(p)-1))
	ccall(selectobj, dc, old)
}
func line(dc uintptr, x, y, x2, y2 int, col uintptr, width int) {
	p := ccall(makepen, 0, uintptr(width), col)
	old := ccall(selectobj, dc, p)
	ccall(moveto, dc, uintptr(x), uintptr(y), 0)
	ccall(lineto, dc, uintptr(x2), uintptr(y2))
	ccall(selectobj, dc, old)
	ccall(deleteobj, p)
}
func short(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return s
}
func phaseColor(v View, index int) uintptr {
	if index < 0 || index >= len(v.Phases) {
		return muted
	}
	if v.Phases[index].Mode == "discharge" {
		return orange
	}
	return green
}
func chart(dc uintptr, x, y, w, h int, v View, idx int, xmax float64) {
	names := []string{"SPANNUNG · V", "STROM · A (+ Laden / − Entladen)", "KAPAZITÄT PRO PHASE · Ah", "ENERGIE PRO PHASE · Wh"}
	cols := []uintptr{blue, green, purple, orange}
	fill(dc, x, y, w, h, white)
	txt(dc, x+10, y+5, names[idx], fontSmall, muted)
	bounds, valid := (graphPanel{x, y, w, h}).plot(false)
	left, right, top, bottom := bounds.left, bounds.right, bounds.top, bounds.bottom
	if !valid {
		return
	}
	val := func(p Point) float64 {
		switch idx {
		case 0:
			return p.V
		case 1:
			return p.A
		case 2:
			return p.Ah
		default:
			return p.Wh
		}
	}
	lo, hi := 0., 1.
	if len(v.Points) > 0 {
		lo, hi = val(v.Points[0]), val(v.Points[0])
		for _, p := range v.Points {
			z := val(p)
			lo = math.Min(lo, z)
			hi = math.Max(hi, z)
		}
		if idx != 0 {
			lo = math.Min(lo, 0)
			hi = math.Max(hi, 0)
		}
		if hi-lo < .001 {
			hi += .5
			lo -= .1
		}
		if idx == 0 {
			pad := (hi - lo) * .1
			hi += pad
			lo = math.Max(0, lo-pad)
		} else {
			hi += math.Max(.01, (hi-lo)*.08)
		}
	}
	if idx >= 2 {
		lo = 0
	} else if idx == 0 {
		a := v.axes()
		lo, hi = a.VMin, a.VMax
	} else if idx == 1 {
		a := v.axes()
		lo, hi = a.SignedMin, a.SignedMax
	}
	if hi <= lo {
		hi = lo + 1
	}
	xp := func(t float64) int { return bounds.at(t, xmax) }
	yp := func(z float64) int { return bottom - int((z-lo)/(hi-lo)*float64(bottom-top)) }
	if len(v.Points) > 0 {
		for i := 0; i < len(v.Points); {
			j := i + 1
			for j < len(v.Points) && v.Points[j].Phase == v.Points[i].Phase {
				j++
			}
			end := right
			if j < len(v.Points) {
				end = xp(v.Points[j].T)
			} else {
				end = xp(v.Points[j-1].T)
			}
			bg := pauseBG
			if v.Points[i].Phase >= 0 && v.Points[i].Phase < len(v.Phases) {
				if v.Phases[v.Points[i].Phase].Mode == "charge" {
					bg = chargeBG
				} else {
					bg = dischargeBG
				}
			}
			a := xp(v.Points[i].T)
			fill(dc, a, top, end-a, bottom-top, bg)
			i = j
		}
	}
	for j := 0; j <= 2; j++ {
		z := lo + (hi-lo)*float64(j)/2
		yy := yp(z)
		line(dc, left, yy, right, yy, grid, 1)
		txt(dc, x+5, yy-8, fmt.Sprintf("%.2f", z), fontSmall, muted)
	}
	for j := 0; j <= 4; j++ {
		xx := left + (right-left)*j/4
		line(dc, xx, top, xx, bottom, grid, 1)
		t := xmax * float64(j) / 4
		s := fmt.Sprintf("%.0f s", t)
		if xmax >= 3600 {
			s = fmt.Sprintf("%.2f h", t/3600)
		} else if xmax >= 120 {
			s = fmt.Sprintf("%.1f min", t/60)
		}
		tx := xx - 15
		if j == 4 {
			tx = xx - 48
		}
		txt(dc, tx, bottom+3, s, fontSmall, muted)
	}
	if len(v.Points) == 0 {
		txt(dc, left+20, top+3, "Keine Messdaten – Gerät verbinden oder Demo starten", fontSmall, muted)
		return
	}
	// Native GDI Polyline per phase rather than one pen per sample.
	for i := 0; i < len(v.Points); {
		j := i + 1
		for j < len(v.Points) && v.Points[j].Phase == v.Points[i].Phase {
			j++
		}
		k := i
		if idx < 2 && i > 0 {
			k--
		}
		pts := make([]pt, 0, j-k)
		for _, p := range v.Points[k:j] {
			pts = append(pts, pt{int32(xp(p.T)), int32(yp(val(p)))})
		}
		if len(pts) > 1 {
			col := cols[idx]
			if idx != 0 && v.Points[i].Phase >= 0 {
				col = phaseColor(v, v.Points[i].Phase)
			}
			pen := ccall(makepen, 0, 2, col)
			old := ccall(selectobj, dc, pen)
			ccall(gp("Polyline"), dc, uintptr(unsafe.Pointer(&pts[0])), uintptr(len(pts)))
			ccall(selectobj, dc, old)
			ccall(deleteobj, pen)
		}
		i = j
	}

}
func drawHeaderConnection(dc uintptr, w int, now time.Time) {
	if w-ledLegendWidth <= 480 {
		return
	}
	fill(dc, 480, 3, w-ledLegendWidth-480, 22, header)
	v := current
	status := "NICHT VERBUNDEN"
	if v.Connected {
		status = v.Name + "  |  LIVE"
	}
	if v.Demo {
		status = "DEMO / KEIN GERÄT"
	}
	if v.Running {
		status += "  |  TEST LÄUFT"
	}
	if d, ok := statusESP(); ok {
		ds := liveESP
		if !espStatusMatches(ds, d) {
			ds = espStatus{}
		}
		col := rgb(255, 117, 117)
		if ds.fresh(now) {
			switch ds.State {
			case "READY", "CONNECTED":
				col = rgb(87, 219, 158)
			case "BUSY", "SYNC", "RECOVERING":
				col = rgb(255, 203, 85)
			}
			if ds.State == "CONNECTED" && !v.Connected {
				col = rgb(255, 203, 85)
			}
		}
		line := ds.shortText(v.Connected, now)
		if ds.fresh(now) && ds.Detailed {
			line = strings.SplitN(line, " | ", 2)[0]
		}
		if !ds.fresh(now) && v.Connected && v.Name == d.Address {
			col = rgb(255, 203, 85)
			line = "ESP32 · " + tr("UDP-Status fehlt") + " | TCP LIVE"
			if fullView.Last == nil || now.Sub(fullView.Last.At) > 5*time.Second {
				line = "ESP32 · " + tr("UDP-Status fehlt") + " | " + tr("Messdaten fehlen")
			}
		}
		if v.Running {
			line += " | " + tr("TEST LÄUFT")
		}

		if restartPending() {
			col = rgb(255, 203, 85)
			line = "ESP32 · " + tr("NEUSTART / SUCHE") + fmt.Sprintf(" %ds", int(now.Sub(restartStarted).Seconds()))
		}
		if espHeaderLightOn(ds, v.Connected, restartPending(), now) {
			fill(dc, 480, 12, 9, 9, col)
		} else {
			fill(dc, 480, 12, 9, 9, rgb(55, 64, 74))
		}
		txtRaw(dc, 496, 8, short(line, int(math.Max(8, float64(w-ledLegendWidth-496)/7))), fontSmall, col)
	} else {
		if isESPMode(comboIndex(idTransport)) {
			status = "ESP32 · " + tr("Kein ESP32 ausgewählt")
		}
		txtRaw(dc, 480, 8, short(display(status), int(math.Max(8, float64(w-ledLegendWidth-480)/7))), fontSmall, headerText)
	}
}

func draw(dc uintptr, w, h int) {
	fill(dc, 0, 0, w, h, paper)
	fill(dc, 0, 0, w, 92, header)
	if !drawBrand(dc, 8, 2) {
		txt(dc, 18, 10, "MadPlayer’s BatteryLab", fontTitle, headerText)
	} else {
		txt(dc, 288, 22, "Version "+appVersion, fontTitle, headerText)
	}
	txt(dc, 288, 51, "NATIVE  •  YPSDZ", fontSmall, rgb(191, 210, 231))
	v := current
	now := time.Now()
	drawHeaderConnection(dc, w, now)
	if d, ok := statusESP(); ok {
		ds := liveESP
		if !espStatusMatches(ds, d) {
			ds = espStatus{}
		}
		if restartPending() {
			ds = espStatus{}
		}
		wx, wy, diagnosticWidth := wifiHeaderPosition(w)
		diagnostic := ds.diagnosticsText(now, language())
		if wy == 92 {
			diagnostic = short(diagnostic, int(math.Max(8, float64(diagnosticWidth)/7)))
		}
		txtRaw(dc, 310, 93, diagnostic, fontSmall, colorForESPDiagnostics(ds, now))
		drawWifi(dc, wx, wy, espWifiPresentation(ds, now, language()), wy < 92)
		if w > 1340 {
			txtRaw(dc, 1140, 68, short(ds.Name+" · "+d.Address, (w-1150)/7), fontSmall, headerText)
		}
	}
	drawLEDLegend(dc, w, time.Now())
	fill(dc, 0, 92, 298, h-92, sidebar)
	x := 310
	ww := w - x - 12
	note := v.Note
	if note == "" {
		note = "USB/COM oder ESP32-S3 wählen; alternativ Zyklus-Demo öffnen."
	}
	color := ink
	if v.State == "Abbruch" || v.StopUnconfirmed {
		color = orange
	}
	if !v.Connected && (comboIndex(idTransport) == 1 || restartPending()) && espScanNote != "" {
		note = espScanNote
	}
	noteY := 100
	if _, ok := selectedESP(); ok {
		noteY = 110
	}
	txtRaw(dc, x, noteY, short(display(note), int(float64(ww)/7.6)), font, color)
	names := []string{"SPANNUNG", "STROM", "LEISTUNG", "PHASE Ah", "PHASE Wh"}
	values := []string{"—", "—", "—", "—", "—"}
	if s := v.Last; s != nil {
		a := s.A
		if s.Mode == 10 {
			a = -a
		}
		values[0] = fmt.Sprintf("%.3f V", s.V)
		values[1] = fmt.Sprintf("%+.2f A", a)
		values[2] = fmt.Sprintf("%+.1f W", s.V*a)
	}
	if v.Last != nil || len(v.Results) > 0 {
		values[3] = fmt.Sprintf("%.3f Ah", v.Ah)
		values[4] = fmt.Sprintf("%.3f Wh", v.Wh)
	}
	cw := (ww - 32) / 5
	for i := 0; i < 5; i++ {
		xx := x + i*(cw+8)
		fill(dc, xx, 128, cw, 69, white)
		txt(dc, xx+9, 136, names[i], fontSmall, muted)
		f := fontBig
		if cw < 150 {
			f = fontTitle
		}
		txt(dc, xx+9, 160, values[i], f, ink)
	}

	// ETA is always for the active phase, independent of the selected graph page.
	etaX := x + 3*(cw+8)
	etaW := ww - (etaX - x)
	leftW := etaX - x - 8
	fill(dc, x, 204, leftW, 42, white)
	phase := v.ETA.Phase
	if phase == "" {
		phase = "Keine aktive Phase"
	}
	txtRaw(dc, x+9, 208, short(display(phase), (leftW-18)/7), fontSmall, muted)
	txtRaw(dc, x+9, 226, short(display(v.ETA.Method), (leftW-18)/7), fontSmall, ink)
	fill(dc, etaX, 204, etaW, 42, white)
	txt(dc, etaX+9, 208, "GESCHÄTZTE ENDZEIT · AKTIVE PHASE", fontSmall, muted)
	txtRaw(dc, etaX+9, 226, short(display(etaSummary(v.ETA)), (etaW-18)/8), font, green)

	panels := screenPanels(w, h, combined)
	xm := graphXMax(v)
	for i, p := range panels {
		if combined {
			overlayChart(dc, p.x, p.y, p.w, p.h, v, xm)
		} else {
			chart(dc, p.x, p.y, p.w, p.h, v, i, xm)
		}
	}
	// Mouse interaction is drawn only on screen; exported PNGs remain clean.
	drawHover(dc, v, panels, combined)
	pathText := "CSV: " + v.Path
	if v.Path == "" {
		if dir, err := measurementDir(); err == nil {
			pathText = tr("Messordner:") + " " + dir
		} else {
			pathText = err.Error()
		}
	}
	txtRaw(dc, x, h-23, short(pathText, int(float64(ww)/7.5)), fontSmall, muted)
}
func wnd(h uintptr, m uint32, w, l uintptr) uintptr {
	switch m {
	case 0x0200: // WM_MOUSEMOVE
		mouseGraphMove(h, l)
		return 0
	case 0x02a3: // WM_MOUSELEAVE
		graphMouse.tracking = false
		hideGraphHover(h)
		return 0
	case 0x001f: // WM_CANCELMODE
		hideGraphHover(h)
	case 0x0005:
		hideGraphHover(h)
		if controls[idResult] != 0 {
			layout()
			ccall(invalidate, h, 0, 1)
		}
		return 0
	case 0x0024:
		if l != 0 {
			p := (*minmax)(unsafe.Pointer(l))
			p.MinTrack = pt{1120, 930}
		}
		return 0
	case 0x0111:
		if id := int(w & 0xffff); id >= idChargeA && id <= idLimit && (w>>16 == 1 || w>>16 == 5) {
			ctrl.disarmWeb()
		}
		if w>>16 == 1 && (int(w&0xffff) == idPhase || int(w&0xffff) == idTransport || int(w&0xffff) == idESP || int(w&0xffff) == idLanguage) {
			command(int(w & 0xffff))
			return 0
		}
		if w>>16 == 0 {
			command(int(w & 0xffff))
		}
		return 0
	case 0x0113:
		if w == 2 {
			var r rect
			ccall(getrect, h, uintptr(unsafe.Pointer(&r)))
			r.L = 480
			r.B = 25
			ccall(invalidate, h, uintptr(unsafe.Pointer(&r)), 0)
			return 0
		}
		update()
		checkEarlyDialog()
		updateTick()
		return 0
	case 0x0133, 0x0134, 0x0138: // edit, listbox, static (including read-only edits)
		ccall(setcolor, w, ink)
		bg := sidebar
		brush := controlBrush
		if m != 0x0138 || l == controls[idResult] {
			bg = white
			brush = editBrush
		}
		ccall(gp("SetBkColor"), w, bg)
		return brush
	case 0x002c: // WM_MEASUREITEM for owner-drawn combo rows
		if l != 0 {
			mi := (*measureItem)(unsafe.Pointer(l))
			if mi.Type == 3 {
				mi.Height = 23
				return 1
			}
		}
	case 0x002b: // WM_DRAWITEM, owner-drawn controls
		d := (*drawItem)(unsafe.Pointer(l))
		if d != nil && d.Type == 4 {
			drawButton(d)
			return 1
		}
		if d != nil && d.Type == 3 {
			drawCombo(d)
			return 1
		}
	case 0x0014:
		return 1
	case 0x000f:
		var p paint
		dc := ccall(up("BeginPaint"), h, uintptr(unsafe.Pointer(&p)))
		var r rect
		ccall(getrect, h, uintptr(unsafe.Pointer(&r)))
		if p.R.T >= 0 && p.R.B <= 25 && p.R.L >= 480 && p.R.R > p.R.L && font != 0 {
			now := time.Now()
			drawHeaderConnection(dc, int(r.R), now)
			drawLEDLegend(dc, int(r.R), now)
			ccall(up("EndPaint"), h, uintptr(unsafe.Pointer(&p)))
			return 0
		}
		if r.R > 0 && r.B > 0 && font != 0 {
			mem := ccall(gp("CreateCompatibleDC"), dc)
			bmp := ccall(gp("CreateCompatibleBitmap"), dc, uintptr(r.R), uintptr(r.B))
			old := ccall(selectobj, mem, bmp)
			draw(mem, int(r.R), int(r.B))
			ccall(gp("BitBlt"), dc, 0, 0, uintptr(r.R), uintptr(r.B), mem, 0, 0, 0xcc0020)
			ccall(selectobj, mem, old)
			ccall(deleteobj, bmp)
			ccall(gp("DeleteDC"), mem)
		}
		ccall(up("EndPaint"), h, uintptr(unsafe.Pointer(&p)))
		return 0
	case 0x0010:
		if (ctrl.view(false).Running || ctrl.view(false).ResetPending) && !confirm("Test abbrechen und Programm schließen?\nSTOPP wird versucht; Gerätezustand vor Ort kontrollieren.") {
			return 0
		}
		mobile.close()
		companion.close()
		ctrl.disconnect()
		ccall(up("DestroyWindow"), h)
		return 0
	case 0x0002:
		if controlBrush != 0 {
			ccall(deleteobj, controlBrush)
		}
		if editBrush != 0 {
			ccall(deleteobj, editBrush)
		}
		ccall(up("PostQuitMessage"), 0)
		return 0
	}
	return ccall(defproc, h, uintptr(m), w, l)
}
func main() {
	runtime.LockOSThread()
	if !waitUpdateParent() {
		return
	}
	loadLanguage()
	inst = ccall(kernel.NewProc("GetModuleHandleW"), 0)
	class := "MadPlayerBatteryLabNative"
	wc := wndclass{Size: uint32(unsafe.Sizeof(wndclass{})), Style: 3, Proc: syscall.NewCallback(wnd), Instance: inst, Cursor: ccall(up("LoadCursorW"), 0, 32512), Class: ptr(class)}
	wc.Icon = ccall(up("LoadImageW"), inst, 101, 1, 32, 32, 0)
	wc.IconSmall = ccall(up("LoadImageW"), inst, 101, 1, 16, 16, 0)
	if ccall(up("RegisterClassExW"), uintptr(unsafe.Pointer(&wc))) == 0 {
		return
	}
	hwnd = ccall(create, 0, ptr(class), ptr("MadPlayer’s BatteryLab "+appVersion+" – Battery Tester Suite"), 0x00cf0000|0x02000000, 0x80000000, 0x80000000, 1400, 950, 0, 0, inst, 0)
	if hwnd == 0 {
		return
	}
	b, _ := os.ReadFile(themeFile())
	theme(strings.TrimSpace(string(b)) != "false")
	b, _ = os.ReadFile(graphFile())
	combined = strings.TrimSpace(string(b)) != "false"
	cellSettings = loadCells()
	_ = ctrl.selectCell(cellSettings.Selected)
	lastESP = loadLastESP()
	if lastESP.Address != "" {
		ctrl.restoreCompanionTarget(lastESP.Address, codeForESP(lastESP))
	}
	initControls()
	if lastESP.Address != "" {
		comboSelect(idTransport, 1)
		syncMode()
		refreshESP()
	}
	theme(dark)
	layout()
	update()
	ccall(up("SetTimer"), hwnd, 1, 500, 0)
	ccall(up("SetTimer"), hwnd, 2, 125, 0)
	ccall(up("ShowWindow"), hwnd, 5)
	ccall(up("UpdateWindow"), hwnd)
	if _, err := ensureMeasurementDir(); err != nil {
		alert(err.Error())
	}
	restoreAccess()
	update()
	var m msg
	for {
		r := int32(ccall(up("GetMessageW"), uintptr(unsafe.Pointer(&m)), 0, 0, 0))
		if r <= 0 {
			break
		}
		ccall(up("TranslateMessage"), uintptr(unsafe.Pointer(&m)))
		ccall(up("DispatchMessageW"), uintptr(unsafe.Pointer(&m)))
	}
}

type drawItem struct {
	Type, ID, Item, Action, State uint32
	H, DC                         uintptr
	R                             rect
	Data                          uintptr
}

func drawButton(d *drawItem) {
	r := d.R
	x, y, w, h := int(r.L), int(r.T), int(r.R-r.L), int(r.B-r.T)
	bg := white
	fg := ink
	if d.ID == idStop {
		bg = rgb(152, 46, 46)
		fg = rgb(255, 255, 255)
	} else if d.ID == idApp && companion.running() && companion.clientCount() > 0 {
		bg = rgb(24, 109, 84)
		fg = rgb(255, 255, 255)
	} else if d.ID == idUpdate && updaterLatest != nil && !updaterBusy {
		bg = rgb(24, 109, 84)
		fg = rgb(255, 255, 255)
	} else if d.ID == idCycle {
		bg = rgb(24, 109, 84)
		fg = rgb(255, 255, 255)
	}
	if d.State&4 != 0 {
		bg = sidebar
		fg = muted
	}
	if d.State&1 != 0 {
		bg = grid
		fg = ink
	}
	fill(d.DC, x, y, w, h, grid)
	fill(d.DC, x+1, y+1, w-2, h-2, bg)
	old := ccall(selectobj, d.DC, font)
	ccall(setcolor, d.DC, fg)
	ccall(setbk, d.DC, 1)
	t := get(int(d.ID))
	ccall(up("DrawTextW"), d.DC, ptr(t), ^uintptr(0), uintptr(unsafe.Pointer(&r)), 0x25|0x800)
	ccall(selectobj, d.DC, old)
	if d.State&0x10 != 0 {
		r.L += 3
		r.T += 3
		r.R -= 3
		r.B -= 3
		ccall(up("DrawFocusRect"), d.DC, uintptr(unsafe.Pointer(&r)))
	}
}

type measureItem struct {
	Type, ID, Item, Width, Height uint32
	Data                          uintptr
}

func drawCombo(d *drawItem) {
	r := d.R
	bg, fg := white, ink
	if d.State&1 != 0 {
		bg = grid
	}
	if d.State&4 != 0 {
		fg = muted
	}
	fill(d.DC, int(r.L), int(r.T), int(r.R-r.L), int(r.B-r.T), bg)
	if d.Item == 0xffffffff {
		return
	}
	n := ccall(sendmsg, d.H, 0x149, uintptr(d.Item), 0)
	if n > 1024 {
		return
	}
	b := make([]uint16, n+2)
	ccall(sendmsg, d.H, 0x148, uintptr(d.Item), uintptr(unsafe.Pointer(&b[0])))
	txtRaw(d.DC, int(r.L)+5, int(r.T)+3, syscall.UTF16ToString(b), font, fg)
}

func colorForESPDiagnostics(s espStatus, now time.Time) uintptr {
	if !s.fresh(now) || s.Firmware != bundledFirmwareVersion {
		return orange
	}
	return ink
}
