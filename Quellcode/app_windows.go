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

var companion companionServer

type appLogin struct{ User, Password string }

var appLastLogin appLogin
var appWin uintptr

func appLoginPath() string { return filepath.Join(dataDir(), "Companion-login.dpapi") }
func appStoredLogin() (appLogin, bool) {
	b, e := os.ReadFile(appLoginPath())
	if e != nil {
		return appLogin{}, false
	}
	raw, e := cryptCode(b, false)
	if e != nil {
		return appLogin{}, false
	}
	var cfg appLogin
	if json.Unmarshal(raw, &cfg) != nil || (webConfig{User: cfg.User, Password: cfg.Password}).validate() != nil {
		return appLogin{}, false
	}
	return cfg, true
}
func appStoreLogin(cfg appLogin, remember bool) error {
	if !remember {
		e := os.Remove(appLoginPath())
		if os.IsNotExist(e) {
			return nil
		}
		return e
	}
	if !filepath.IsAbs(dataDir()) {
		return fmt.Errorf("Private config directory required")
	}
	b, e := json.Marshal(cfg)
	if e != nil {
		return e
	}
	b, e = cryptCode(b, true)
	if e != nil {
		return e
	}
	if e = os.MkdirAll(dataDir(), 0700); e != nil {
		return e
	}
	return os.WriteFile(appLoginPath(), b, 0600)
}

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
	for _, id := range []int{2, 3, 10} {
		ccall(enable, appControls[id], boolnum(!on))
	}
	ccall(enable, appControls[4], boolnum(on))
	if on {
		ccall(sendmsg, appControls[9], 0xf1, boolnum(companion.control), 0)
	}
	for _, id := range []int{1, 8} {
		ccall(sendmsg, appControls[id], 0xcf, boolnum(on), 0)
	}
	appSet(5, strings.ReplaceAll(companion.info(), "\n", "\r\n"))
	set(idApp, companion.caption())
	ccall(invalidate, controls[idApp], 0, 1)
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
			cfg := appLogin{User: appGet(8), Password: appGet(1)}
			control := ccall(sendmsg, appControls[9], 0xf0, 0, 0) == 1
			remember := ccall(sendmsg, appControls[10], 0xf0, 0, 0) == 1
			if control && themedMessage(h, bilingual("Fernsteuerung bis zum Widerruf aktivieren? Das Handy kann Messungen starten, stoppen, CLEAR und Ruhepausen auslösen. Zelltyp, Grenzwerte, Verkabelung und unabhängige Schutzabschaltung vor Ort prüfen. Gerät beaufsichtigen. Keine Portfreigabe.", "Enable remote control until revoked? The phone can start/stop tests, CLEAR and skip rests. Check cell, limits, wiring and independent protective cutoff on site. Supervise the device. No port forwarding."), "BatteryLab App", 0x134) != 6 {
				return 0
			}
			if e := companion.startConfig(&ctrl, cfg.User, cfg.Password, control); e != nil {
				themedMessage(h, e.Error(), "BatteryLab App", 0x30)
				return 0
			}
			appLastLogin = cfg
			if e := setAccessEnabled("Companion-control", false); e != nil {
				themedMessage(h, e.Error(), "BatteryLab App", 0x30)
			}
			if e := setAccessEnabled("Companion", false); e != nil {
				themedMessage(h, e.Error(), "BatteryLab App", 0x30)
			}
			if e := appStoreLogin(cfg, remember); e != nil {
				themedMessage(h, bilingual("Zugang aktiv; Passwortspeicher konnte nicht geändert werden.", "Access active; password storage could not be changed."), "BatteryLab App", 0x30)
			} else if e := setAccessEnabled("Companion-control", remember && control); e != nil {
				themedMessage(h, e.Error(), "BatteryLab App", 0x30)
			} else if e := setAccessEnabled("Companion", remember); e != nil {
				themedMessage(h, e.Error(), "BatteryLab App", 0x30)
			}
		case 9:
			if companion.running() {
				control := ccall(sendmsg, appControls[9], 0xf0, 0, 0) == 1
				if control && themedMessage(h, bilingual("Fernsteuerung bis zum Widerruf aktivieren? Auch bei späteren Verbindungen gelten die Start- und Sicherheitsprüfungen. Gerät beaufsichtigen. Keine Portfreigabe.", "Enable remote control until revoked? Start and safety checks still apply to later connections. Supervise the device. No port forwarding."), "BatteryLab App", 0x134) != 6 {
					appRefresh()
					return 0
				}
				if !control {
					companion.setControl(false)
				}
				if e := setAccessEnabled("Companion-control", control && accessEnabled("Companion")); e != nil {
					companion.setControl(false)
					_ = setAccessEnabled("Companion", false)
					themedMessage(h, e.Error(), "BatteryLab App", 0x30)
				} else {
					companion.setControl(control)
				}
			}
		case 4:
			companion.close()
			if e := setAccessEnabled("Companion-control", false); e != nil {
				themedMessage(h, e.Error(), "BatteryLab App", 0x30)
			}
			if e := setAccessEnabled("Companion", false); e != nil {
				themedMessage(h, e.Error(), "BatteryLab App", 0x30)
			}
			ccall(sendmsg, appControls[9], 0xf1, 0, 0)
		case 11:
			if e := setAccessEnabled("Companion-control", false); e != nil {
				themedMessage(h, e.Error(), "BatteryLab App", 0x30)
				return 0
			}
			if companion.running() {
				companion.setControl(false)
			}
			if e := setAccessEnabled("Companion", false); e != nil {
				themedMessage(h, e.Error(), "BatteryLab App", 0x30)
				return 0
			}
			if e := appStoreLogin(appLogin{}, false); e != nil {
				themedMessage(h, e.Error(), "BatteryLab App", 0x30)
			} else {
				ccall(sendmsg, appControls[10], 0xf1, 0, 0)
				if !companion.running() {
					appLastLogin = appLogin{}
					appSet(1, randomPassword())
					appSet(8, "battery")
				}
			}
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
	case 0x113:
		if appWin != 0 {
			info := strings.ReplaceAll(companion.info(), "\n", "\r\n")
			if appGet(5) != info {
				appSet(5, info)
			}
		}
		return 0
	case 0x10:
		ccall(up("DestroyWindow"), h)
		return 0
	case 0x2:
		ccall(up("KillTimer"), h, 1)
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
	appWin = ccall(create, 0, ptr(class), ptr(bilingual("BatteryLab – App-Einstellungen", "BatteryLab – App settings")), 0x00c80000, 0x80000000, 0x80000000, 740, 565, hwnd, 0, inst, 0)
	if appWin == 0 {
		return
	}
	ccall(enable, hwnd, 0)
	appChild(100, "STATIC", bilingual("Android Companion · HTTPS · Anzeige / Fernsteuerung", "Android Companion · HTTPS · monitoring / remote control"), 18, 12, 680, 28, 0)
	cfg, remembered := appStoredLogin()
	if appLastLogin.User != "" {
		cfg = appLastLogin
	}
	if companion.running() {
		cfg = appLogin{companion.user, companion.password}
	}
	if cfg.User == "" {
		cfg = appLogin{"battery", randomPassword()}
	}
	appChild(101, "STATIC", bilingual("Benutzername", "Username"), 18, 48, 140, 26, 0)
	appChild(8, "EDIT", cfg.User, 160, 45, 520, 28, 0x00810080)
	appChild(103, "STATIC", bilingual("Passwort (12–128 Bytes)", "Password (12–128 bytes)"), 18, 83, 680, 23, 0)
	appChild(1, "EDIT", cfg.Password, 18, 109, 460, 28, 0x008100a0)
	appChild(2, "BUTTON", bilingual("Neu erzeugen", "Generate"), 490, 109, 190, 28, 0x10000)
	appChild(7, "BUTTON", bilingual("Passwort anzeigen", "Show password"), 18, 145, 250, 27, 0x10003)
	appChild(10, "BUTTON", bilingual("Passwort merken + Autostart (DPAPI)", "Remember + autostart (DPAPI)"), 280, 145, 400, 27, 0x10003)
	if remembered || appLastLogin.User == "" {
		ccall(sendmsg, appControls[10], 0xf1, 1, 0)
	}
	appChild(9, "BUTTON", bilingual("Fernsteuerung bis zum Widerruf erlauben", "Allow remote control until revoked"), 18, 178, 662, 28, 0x10003)
	if companion.running() && companion.control {
		ccall(sendmsg, appControls[9], 0xf1, 1, 0)
	}
	appChild(3, "BUTTON", bilingual("App-Zugang starten", "Start app access"), 18, 216, 320, 36, 0x10000)
	appChild(4, "BUTTON", bilingual("App-Zugang beenden", "Stop app access"), 355, 216, 325, 36, 0x10000)
	appChild(5, "EDIT", "", 18, 262, 662, 120, 0x00810844|0x200000)
	appChild(102, "STATIC", bilingual("Adresse, Benutzer und SHA-256-Fingerabdruck in der App eingeben. Nur LAN/VPN. Zum Ändern der Zugangsdaten App-Zugang beenden und neu starten. Der laufende Test bleibt davon unberührt.", "Enter address, user and SHA-256 fingerprint in the app. LAN/VPN only. Stop and restart app access to change credentials. This does not stop a running test."), 18, 395, 662, 66, 0)
	appChild(11, "BUTTON", bilingual("Gespeichertes Passwort löschen", "Forget saved password"), 18, 474, 320, 30, 0x10000)
	appChild(6, "BUTTON", bilingual("Schließen", "Close"), 355, 474, 325, 30, 0x10000)
	appRefresh()
	ccall(up("SetTimer"), appWin, 1, 1000, 0)
	themeTitle(appWin)
	ccall(up("ShowWindow"), appWin, 5)
	ccall(up("UpdateWindow"), appWin)
}
