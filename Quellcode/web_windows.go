//go:build windows

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

var webWin uintptr
var webControls map[int]uintptr
var webCallback = syscall.NewCallback(webWnd)

func webFile() string { return filepath.Join(dataDir(), "Web-Zugang.dpapi") }
func storedWebConfig() (webConfig, bool) {
	b, e := os.ReadFile(webFile())
	if e == nil {
		p, e := cryptCode(b, false)
		var cfg webConfig
		if e == nil && json.Unmarshal(p, &cfg) == nil && cfg.validate() == nil {
			return cfg, true
		}
	}
	return webConfig{}, false
}
func loadWebConfig() webConfig {
	if cfg, ok := storedWebConfig(); ok {
		return cfg
	}
	return webConfig{User: "battery", Password: randomPassword()}
}
func saveWebConfig(cfg webConfig) error {
	if e := cfg.validate(); e != nil {
		return e
	}
	b, e := json.Marshal(cfg)
	if e != nil {
		return e
	}
	p, e := cryptCode(b, true)
	if e != nil {
		return e
	}
	if e = os.MkdirAll(dataDir(), 0700); e != nil {
		return e
	}
	return os.WriteFile(webFile(), p, 0600)
}
func webChild(id int, cl, s string, x, y, w, h int, style uintptr) {
	if cl == "STATIC" || cl == "BUTTON" {
		s = tr(s)
	}
	a := ccall(create, 0, ptr(cl), ptr(s), 0x50000000|auxStyle(cl, style), uintptr(x), uintptr(y), uintptr(w), uintptr(h), webWin, uintptr(id), inst, 0)
	webControls[id] = a
	ccall(sendmsg, a, 0x30, font, 1)
	themeChild(a)
}
func webSet(id int, s string) { ccall(settext, webControls[id], ptr(s)) }
func webGet(id int) string {
	h := webControls[id]
	n := ccall(getlen, h)
	b := make([]uint16, n+2)
	ccall(gettext, h, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
	return syscall.UTF16ToString(b)
}
func webAlert(s string) {
	themedMessage(webWin, display(s), tr("BatteryLab – Web-Interface"), 0x30)
}
func webRefresh() {
	on := mobile.running()
	for _, id := range []int{1, 2, 3, 7} {
		ccall(enable, webControls[id], boolnum(!on))
	}
	ccall(enable, webControls[4], boolnum(!on))
	ccall(enable, webControls[5], boolnum(on))
	for _, id := range []int{8, 9, 10, 11} {
		ccall(enable, webControls[id], boolnum(on && mobile.config.Control))
	}
	text := "Web-Interface ausgeschaltet. Nur im vertrauenswürdigen LAN / VPN verwenden; HTTP unverschlüsselt, keine Router-Portfreigabe."
	if on {
		text = mobile.info()
		s := ctrl.webStatus()
		if s.Control {
			text += "\nFernsteuerung aktiv"
			if s.Armed {
				text += " | Start freigegeben bis " + s.Until.Format("15:04") + " (" + s.Mode + ")"
			} else {
				text += " | Start nicht freigegeben"
			}
		} else {
			text += "\nNur Anzeige"
		}
	}
	statusText := strings.ReplaceAll(display(text), "\n", "\r\n")
	if webGet(12) != statusText {
		webSet(12, statusText)
	}
	if on {
		set(idMobile, "Web aktiv")
	} else {
		set(idMobile, "Web-Interface")
	}
}
func webWnd(h uintptr, m uint32, w, l uintptr) uintptr {
	if v, ok := auxPaint(h, m, w, l, 4); ok {
		return v
	}
	switch m {
	case 0x111:
		if w>>16 != 0 {
			return 0
		}
		var err error
		switch int(w & 0xffff) {
		case 4:
			cfg := webConfig{webGet(1), webGet(2), ccall(sendmsg, webControls[3], 0xf0, 0, 0) == 1}
			if cfg.Control && themedMessage(h, tr("Fernsteuerung aktivieren? STOPP und CLEAR sind dann aus dem LAN möglich. Start nur nach einmaliger lokaler Freigabe. HTTP überträgt Zugangsdaten unverschlüsselt; ausschließlich in vertrauenswürdigem LAN oder VPN verwenden. Keine Portfreigabe!"), tr("Web-Freigabe"), 0x34|0x100) != 6 {
				return 0
			}
			err = saveWebConfig(cfg)
			if err == nil {
				err = mobile.start(&ctrl, cfg)
			}
			if err == nil {
				err = setAccessEnabled("Web", true)
			}
		case 5:
			mobile.close()
			err = setAccessEnabled("Web", false)
		case 7:
			webSet(2, randomPassword())
		case 13:
			var ch uintptr = 0x2022
			if ccall(sendmsg, webControls[13], 0xf0, 0, 0) == 1 {
				ch = 0
			}
			ccall(sendmsg, webControls[2], 0xcc, ch, 0)
			ccall(invalidate, webControls[2], 0, 1)
		case 8, 9, 10:
			p, e := plan()
			if e != nil {
				err = e
				break
			}
			mode := map[int]string{8: "cycle", 9: "charge", 10: "discharge"}[int(w&0xffff)]
			v := ctrl.view(false)
			profile := tr("Kein Zellprofil gewählt")
			if v.NextCell.Profile.valid() {
				profile = fmt.Sprintf(bilingual("Zellprofil: %s / %.3g Ah / %s", "Cell profile: %s / %.3g Ah / %s"), v.NextCell.Profile.Name, v.NextCell.Profile.Ah, v.NextCell.CellID)
			}
			if startApprovalChoice(h, p, mode, profile, true) == 6 {
				choice := clearChoice(h, true)
				if choice == 6 || choice == 7 {
					err = ctrl.armWebClear(p, mode, choice == 6)
				}
			}
		case 11:
			ctrl.disarmWeb()
		case 6:
			ccall(up("DestroyWindow"), h)
			return 0
		}
		if err != nil {
			webAlert(err.Error())
		}
		webRefresh()
		return 0
	case 0x113:
		webRefresh()
		return 0
	case 0x10:
		ccall(up("DestroyWindow"), h)
		return 0
	case 0x2:
		ccall(up("KillTimer"), h, 1)
		webWin = 0
		ccall(enable, hwnd, 1)
		ccall(up("SetForegroundWindow"), hwnd)
		update()
		return 0
	}
	return ccall(defproc, h, uintptr(m), w, l)
}
func showWeb() {
	if webWin != 0 {
		return
	}
	class := "BatteryLabWebSettings"
	wc := wndclass{Size: uint32(unsafe.Sizeof(wndclass{})), Proc: webCallback, Instance: inst, Cursor: ccall(up("LoadCursorW"), 0, 32512), Background: 16, Class: ptr(class)}
	ccall(up("RegisterClassExW"), uintptr(unsafe.Pointer(&wc)))
	webControls = map[int]uintptr{}
	webWin = ccall(create, 0, ptr(class), ptr(tr("MadPlayer’s BatteryLab – Web-Interface")), 0x00c80000, 0x80000000, 0x80000000, 720, 540, hwnd, 0, inst, 0)
	if webWin == 0 {
		alert("Web-Dialog konnte nicht geöffnet werden")
		return
	}
	ccall(enable, hwnd, 0)
	cfg := loadWebConfig()
	if mobile.running() {
		cfg = mobile.config
	}
	webChild(100, "STATIC", "Zugangsdaten (verschlüsselt im Windows-Benutzerkonto gespeichert)", 18, 12, 660, 24, 0)
	webChild(101, "STATIC", "Benutzername", 18, 49, 135, 24, 0)
	webChild(1, "EDIT", cfg.User, 165, 44, 505, 28, 0x00810080)
	webChild(102, "STATIC", "Passwort", 18, 87, 135, 24, 0)
	webChild(2, "EDIT", cfg.Password, 165, 82, 340, 28, 0x008100a0)
	webChild(7, "BUTTON", "Neu erzeugen", 515, 82, 155, 28, 0x10000)
	webChild(3, "BUTTON", "Fernsteuerung erlauben (sonst nur Anzeige)", 18, 122, 440, 28, 0x10003)
	webChild(13, "BUTTON", "Passwort anzeigen", 465, 122, 205, 28, 0x10003)
	ccall(sendmsg, webControls[3], 0xf1, boolnum(cfg.Control), 0)
	webChild(4, "BUTTON", "Speichern und starten", 18, 162, 315, 34, 0x10000)
	webChild(5, "BUTTON", "Web-Interface stoppen", 345, 162, 325, 34, 0x10000)
	webChild(12, "EDIT", "", 18, 210, 652, 126, 0x00810844|0x200000)
	webChild(103, "STATIC", "Einmalige Startfreigabe mit den aktuellen Windows-Parametern (15 min)", 18, 345, 660, 24, 0)
	webChild(8, "BUTTON", "Zyklus freigeben", 18, 375, 210, 32, 0x10000)
	webChild(9, "BUTTON", "Laden freigeben", 238, 375, 210, 32, 0x10000)
	webChild(10, "BUTTON", "Entladen freigeben", 458, 375, 212, 32, 0x10000)
	webChild(11, "BUTTON", "Startfreigabe widerrufen", 18, 420, 315, 32, 0x10000)
	webChild(6, "BUTTON", "Schließen", 345, 420, 325, 32, 0x10000)
	webRefresh()
	ccall(up("SetTimer"), webWin, 1, 1000, 0)
	themeTitle(webWin)
	ccall(up("ShowWindow"), webWin, 5)
	ccall(up("UpdateWindow"), webWin)
}
