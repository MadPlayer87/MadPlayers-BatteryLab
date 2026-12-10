//go:build windows

package main

import (
	"strings"
	"syscall"
	"unsafe"
)

var companion companionServer
var appWin uintptr
var appControls map[int]uintptr
var appCallback = syscall.NewCallback(appWnd)

func appChild(id int, cl, s string, x, y, w, h int, style uintptr) {
	if cl == "STATIC" || cl == "BUTTON" {
		s = tr(s)
	}
	a := ccall(create, 0, ptr(cl), ptr(s), 0x50000000|auxStyle(cl, style), uintptr(x), uintptr(y), uintptr(w), uintptr(h), appWin, uintptr(id), inst, 0)
	appControls[id] = a
	ccall(sendmsg, a, 0x30, font, 1)
	themeChild(a)
}
func appGet(id int) string {
	h := appControls[id]
	n := ccall(getlen, h)
	b := make([]uint16, n+2)
	ccall(gettext, h, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
	return syscall.UTF16ToString(b)
}
func appSet(id int, s string) { ccall(settext, appControls[id], ptr(s)) }
func appRefresh() {
	on := companion.running()
	for _, id := range []int{1, 2, 3} {
		ccall(enable, appControls[id], boolnum(!on))
	}
	ccall(enable, appControls[4], boolnum(on))
	appSet(5, strings.ReplaceAll(companion.info(), "\n", "\r\n"))
	if on {
		set(idApp, "App aktiv")
	} else {
		set(idApp, "App-Einstellungen")
	}
}
func appWnd(h uintptr, m uint32, w, l uintptr) uintptr {
	if v, ok := auxPaint(h, m, w, l, 3); ok {
		return v
	}
	switch m {
	case 0x111:
		if w>>16 != 0 {
			return 0
		}
		switch int(w & 0xffff) {
		case 2:
			appSet(1, randomPassword())
		case 3:
			if e := companion.start(&ctrl, appGet(1)); e != nil {
				themedMessage(h, e.Error(), "BatteryLab App", 0x30)
			}
		case 4:
			companion.close()
		case 6:
			ccall(up("DestroyWindow"), h)
			return 0
		case 7:
			var ch uintptr = 0x2022
			if ccall(sendmsg, appControls[7], 0xf0, 0, 0) == 1 {
				ch = 0
			}
			ccall(sendmsg, appControls[1], 0xcc, ch, 0)
			ccall(invalidate, appControls[1], 0, 1)
		}
		appRefresh()
		return 0
	case 0x10:
		ccall(up("DestroyWindow"), h)
		return 0
	case 0x2:
		appWin = 0
		ccall(enable, hwnd, 1)
		ccall(up("SetForegroundWindow"), hwnd)
		return 0
	}
	return ccall(defproc, h, uintptr(m), w, l)
}
func showAppSettings() {
	if appWin != 0 {
		return
	}
	class := "BatteryLabAppSettings"
	wc := wndclass{Size: uint32(unsafe.Sizeof(wndclass{})), Proc: appCallback, Instance: inst, Cursor: ccall(up("LoadCursorW"), 0, 32512), Background: 16, Class: ptr(class)}
	ccall(up("RegisterClassExW"), uintptr(unsafe.Pointer(&wc)))
	appControls = map[int]uintptr{}
	appWin = ccall(create, 0, ptr(class), ptr(bilingual("BatteryLab – App-Einstellungen", "BatteryLab – App settings")), 0x00c80000, 0x80000000, 0x80000000, 740, 475, hwnd, 0, inst, 0)
	if appWin == 0 {
		return
	}
	ccall(enable, hwnd, 0)
	appChild(100, "STATIC", bilingual("Android Companion · HTTPS · ausschließlich Messwertanzeige", "Android Companion · HTTPS · read-only monitoring"), 18, 12, 680, 28, 0)
	appChild(101, "STATIC", bilingual("Passwort (mind. 12 Zeichen; vor dem Schließen merken)", "Password (min. 12 characters; remember before closing)"), 18, 48, 680, 25, 0)
	pw := randomPassword()
	if companion.running() {
		pw = ""
	}
	appChild(1, "EDIT", pw, 18, 77, 460, 28, 0x008100a0)
	appChild(2, "BUTTON", bilingual("Neu erzeugen", "Generate"), 490, 77, 190, 28, 0x10000)
	appChild(7, "BUTTON", bilingual("Passwort anzeigen", "Show password"), 18, 114, 260, 28, 0x10003)
	appChild(3, "BUTTON", bilingual("App-Zugang starten", "Start app access"), 18, 150, 320, 36, 0x10000)
	appChild(4, "BUTTON", bilingual("App-Zugang beenden", "Stop app access"), 355, 150, 325, 36, 0x10000)
	appChild(5, "EDIT", "", 18, 198, 662, 114, 0x00810844|0x200000)
	appChild(102, "STATIC", bilingual("Adresse und vollständigen SHA-256-Fingerabdruck in der App eingeben. Nur LAN/VPN, keine Portfreigabe. Kein Start/STOPP über die App.", "Enter address and full SHA-256 fingerprint in the app. LAN/VPN only, no port forwarding. No start/STOP from app."), 18, 326, 662, 52, 0)
	appChild(6, "BUTTON", bilingual("Schließen", "Close"), 355, 380, 325, 30, 0x10000)
	appRefresh()
	themeTitle(appWin)
	ccall(up("ShowWindow"), appWin, 5)
	ccall(up("UpdateWindow"), appWin)
}
