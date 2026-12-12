//go:build linux

package main

import (
	"bytes"
	"context"
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image/png"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

//go:embed linux_ui.html
var linuxUI []byte

//go:embed branding/logo.png
var linuxLogo []byte

type linuxApp struct {
	c                    Controller
	m                    mobileServer
	companion            companionServer
	appUser, appPassword string
	mu                   sync.Mutex
	target               espDevice
	restartUntil         time.Time
	diag                 []string
	flashMu              sync.Mutex
	flashBusy            bool
	flashLog, flashCode  string
	done                 chan struct{}
	host, token          string
}
type linuxReq struct {
	Action, Mode, Address, Port, Code, Name, IDF, SSID, Password, RGBOrder, User, Lang string
	Plan                                                                               Plan
	Cell                                                                               CellSetup
	Clear, Proceed, Control, Waveshare, Confirm                                        bool
	NetworkMode, RGBGPIO, Index                                                        int
	DecisionAt, RestSince                                                              time.Time
}

func (a *linuxApp) busy() bool { a.flashMu.Lock(); defer a.flashMu.Unlock(); return a.flashBusy }
func (a *linuxApp) flashInfo() map[string]any {
	a.flashMu.Lock()
	defer a.flashMu.Unlock()
	return map[string]any{"Busy": a.flashBusy, "Log": a.flashLog, "Code": a.flashCode}
}
func (a *linuxApp) appendFlash(b []byte, secrets []string) {
	a.flashMu.Lock()
	defer a.flashMu.Unlock()
	a.flashLog += string(b)
	if len(a.flashLog) > 300000 {
		a.flashLog = a.flashLog[len(a.flashLog)-300000:]
	}
	// Redact full snapshots as well so secrets split across writes are hidden.
	for _, s := range secrets {
		if s != "" {
			a.flashLog = strings.ReplaceAll(a.flashLog, s, "[redacted]")
		}
	}
}

type flashWriterLinux struct {
	a       *linuxApp
	secrets []string
}

func (w flashWriterLinux) Write(b []byte) (int, error) {
	w.a.appendFlash(b, w.secrets)
	return len(b), nil
}
func (a *linuxApp) startFlash(q linuxReq) error {
	if a.c.view(false).Connected || a.c.view(false).Running {
		return fmt.Errorf("Tester zuerst sicher stoppen und Verbindung trennen")
	}
	if !q.Confirm {
		return fmt.Errorf("Flash-Freigabe erforderlich")
	}
	if !validLinuxPort(q.Port) || strings.HasPrefix(q.Port, "/dev/pts/") {
		return fmt.Errorf("USB-Programmierport auswählen")
	}
	found := false
	for _, p := range ports() {
		if p == q.Port {
			found = true
		}
	}
	if !found {
		return fmt.Errorf("Programmierport nicht gefunden")
	}
	if !filepath.IsAbs(q.IDF) {
		return fmt.Errorf("Absoluten ESP-IDF-5.5-Pfad eingeben")
	}
	if _, e := os.Stat(filepath.Join(q.IDF, "export.sh")); e != nil {
		return fmt.Errorf("ESP-IDF export.sh fehlt")
	}
	code, e := newFlashCode()
	if e != nil {
		return e
	}
	s := flashSettings{Port: "COM1", SSID: q.SSID, Password: q.Password, Code: code, RGBGPIO: q.RGBGPIO, Waveshare: q.Waveshare, NetworkMode: q.NetworkMode, RGBOrder: q.RGBOrder}
	if e = s.validate(); e != nil {
		return e
	}
	if !a.c.beginMaintenance() {
		return fmt.Errorf("Tester inzwischen verbunden – zuerst trennen")
	}
	a.flashMu.Lock()
	if a.flashBusy {
		a.flashMu.Unlock()
		a.c.endMaintenance()
		return fmt.Errorf("Flash läuft bereits")
	}
	a.flashBusy = true
	a.flashLog = "ESP32-S3: preflight / build / flash\n"
	a.flashCode = code
	a.flashMu.Unlock()
	go func() {
		var err error
		defer func() {
			a.c.endMaintenance()
			a.flashMu.Lock()
			a.flashBusy = false
			if err != nil {
				a.flashLog += "\nFehler / Error: " + err.Error() + "\n"
			} else {
				a.flashLog += "\nFlash abgeschlossen / Flash completed\n"
			}
			a.flashMu.Unlock()
		}()
		var d string
		d, err = os.MkdirTemp("", "batterylab-idf-")
		if err != nil {
			return
		}
		defer os.RemoveAll(d)
		if err = extractFirmware(d); err != nil {
			return
		}
		if err = os.WriteFile(filepath.Join(d, "sdkconfig.local"), []byte(flashDefaults(s)), 0600); err != nil {
			return
		}
		// Fixed shell program, paths passed positionally, no credentials interpolated.
		cmd := exec.Command("bash", "-c", `set -e
source "$1/export.sh"
cd "$2"
idf.py --version | grep -E 'v?5\.5([.]|$)'
python -m esptool --chip esp32s3 --port "$3" --baud 115200 --before default_reset --after hard_reset read_mac
idf.py -D 'SDKCONFIG_DEFAULTS=sdkconfig.defaults;sdkconfig.local' set-target esp32s3
idf.py -D 'SDKCONFIG_DEFAULTS=sdkconfig.defaults;sdkconfig.local' build
cd build
test -f flash_args
python -m esptool --chip esp32s3 --port "$3" --baud 115200 --before default_reset --after hard_reset write_flash '@flash_args'
`, "batterylab-flash", q.IDF, d, q.Port)
		w := flashWriterLinux{a, []string{q.Password, code}}
		cmd.Stdout = w
		cmd.Stderr = w
		err = cmd.Run()
	}()
	return nil
}
func (a *linuxApp) statusTarget() espDevice { a.mu.Lock(); defer a.mu.Unlock(); return a.target }
func (a *linuxApp) discover() discoveryReport {
	t := a.target
	d := scanESP(t.Address)
	if !a.restartUntil.IsZero() {
		if match, ok := restartCandidate(d.Devices, t); ok {
			a.target = match
			if match.State == "READY" {
				a.restartUntil = time.Time{}
			}
		}
	}
	d.Devices = mergeLastESP(d.Devices, a.target)
	a.diag = d.Lines
	return d
}
func (a *linuxApp) action(q linuxReq) (any, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	c := &a.c
	if a.busy() && q.Action != "flashstatus" && q.Action != "stop" && q.Action != "ports" {
		return nil, fmt.Errorf("Firmware-Flash läuft")
	}
	switch q.Action {
	case "ports":
		return ports(), nil
	case "scan", "diagnose":
		d := a.discover()
		if q.Action == "diagnose" {
			p, e := measurementFile("_Netzwerkdiagnose.txt")
			if e != nil {
				return nil, e
			}
			if e = os.WriteFile(p, []byte(strings.Join(d.Lines, "\n")), 0600); e != nil {
				return nil, e
			}
		}
		return d, nil
	case "connect":
		if !a.restartUntil.IsZero() && time.Now().Before(a.restartUntil) {
			return nil, fmt.Errorf("ESP32-Neustart: Suche abwarten")
		}
		if q.Mode == "usb" {
			if !validLinuxPort(q.Port) {
				return nil, fmt.Errorf("USB-Port ungültig")
			}
			return nil, c.connectWithCode(q.Port, 0, "")
		}
		ep, e := normalizeESPAddress(q.Address)
		if e != nil {
			return nil, e
		}
		if !validPairCode(q.Code) {
			return nil, fmt.Errorf("64-stelligen ESP32-Code eingeben")
		}
		if e = c.connectWithCode(ep, 1, q.Code); e != nil {
			return nil, e
		}
		a.target = espDevice{q.Name, ep, "UNVERIFIED"}
		_ = saveLastESP(a.target)
		return nil, nil
	case "disconnect":
		c.disconnect()
		return nil, nil
	case "start", "arm":
		if !q.Confirm {
			return nil, fmt.Errorf("Steuerungsfreigabe erforderlich")
		}
		if q.Action == "arm" {
			return nil, c.armWebClear(q.Plan, q.Mode, q.Clear)
		}
		return nil, c.startWithClear(q.Plan, q.Mode, q.Clear)
	case "stop":
		return nil, c.stop()
	case "clear":
		if !q.Confirm {
			return nil, fmt.Errorf("CLEAR bestätigen")
		}
		return nil, c.reset()
	case "early":
		return nil, c.reviewEarly(q.DecisionAt, q.Proceed)
	case "skip":
		if !q.Confirm {
			return nil, fmt.Errorf("Bestätigung erforderlich")
		}
		return nil, c.skipRest(q.Index, q.RestSince)
	case "demo":
		return nil, c.demoCycleN(q.Plan.Cycles)
	case "original":
		return nil, c.demoOriginal()
	case "restart":
		if !q.Confirm {
			return nil, fmt.Errorf("Neustart bestätigen")
		}
		if e := c.restartESP(); e != nil {
			return nil, e
		}
		a.restartUntil = time.Now().Add(60 * time.Second)
		return nil, nil
	case "target":
		ep, e := normalizeESPAddress(q.Address)
		if e != nil {
			return nil, e
		}
		if c.view(false).Connected {
			return nil, fmt.Errorf("Zuerst Verbindung trennen")
		}
		if q.Name != "" && !validESPName(q.Name) {
			return nil, fmt.Errorf("Ungültiger Gerätename")
		}
		a.target = espDevice{q.Name, ep, "UNVERIFIED"}
		return nil, nil
	case "cells":
		s := loadCells()
		return map[string]any{"Catalog": append(cellCatalog(), s.Custom...), "Selected": s.Selected}, nil
	case "cell":
		if e := c.selectCell(q.Cell); e != nil {
			return nil, e
		}
		s := loadCells()
		s.Selected = q.Cell
		found := false
		for _, p := range append(cellCatalog(), s.Custom...) {
			if p.Name == q.Cell.Profile.Name && p.Ah == q.Cell.Profile.Ah && p.V == q.Cell.Profile.V {
				found = true
			}
		}
		if !found {
			s.Custom = append(s.Custom, q.Cell.Profile)
		}
		return nil, saveCells(s)
	case "csv":
		p, e := measurementFile("_Export.csv")
		if e != nil {
			return nil, e
		}
		return p, c.export(p)
	case "pdf":
		r, e := c.report()
		if e != nil {
			return nil, e
		}
		p, e := measurementFile("_Pruefbericht.pdf")
		if e != nil {
			return nil, e
		}
		if e = saveReportPDF(p, r); e != nil {
			return nil, e
		}
		return p, writeJSON(strings.TrimSuffix(p, ".pdf")+".json", r)
	case "history":
		p, e := measurementFile("_Zellhistorie.csv")
		if e != nil {
			return nil, e
		}
		d, e := measurementRoot()
		if e != nil {
			return nil, e
		}
		_, _, e = exportHistory(d, p)
		return p, e
	case "folder":
		p, e := ensureMeasurementDir()
		if e != nil {
			return nil, e
		}
		e = exec.Command("xdg-open", p).Start()
		return p, e
	case "appstart":
		if q.Control && !q.Confirm {
			return nil, fmt.Errorf("Lokale Fernsteuerungsfreigabe erforderlich")
		}
		if e := a.companion.startConfig(c, q.User, q.Password, q.Control); e != nil {
			return nil, e
		}
		a.appUser, a.appPassword = q.User, q.Password
		return a.companion.info(), nil
	case "appcontrol":
		if !a.companion.running() || (q.Control && !q.Confirm) {
			return nil, fmt.Errorf("Lokale Fernsteuerungsfreigabe erforderlich")
		}
		a.companion.setControl(q.Control)
		return nil, nil
	case "appstop":
		a.companion.close()
		return nil, nil
	case "appinfo":
		user := a.appUser
		if user == "" {
			user = "battery"
		}
		return map[string]any{"Info": a.companion.info(), "User": user, "Running": a.companion.running(), "Control": a.companion.control}, nil
	case "apppassword":
		return a.appPassword, nil // loopback-only local UI; never companion API
	case "appforget":
		if a.companion.running() {
			return nil, fmt.Errorf("App-Zugang zuerst beenden")
		}
		a.appPassword = ""
		a.appUser = ""
		return nil, nil
	case "web":
		if a.m.running() {
			return nil, fmt.Errorf("Web-Interface bereits aktiv")
		}
		e := a.m.start(c, webConfig{q.User, q.Password, q.Control})
		if e != nil {
			return nil, e
		}
		return a.m.info(), nil
	case "webstop":
		a.m.close()
		return nil, nil
	case "disarm":
		c.disarmWeb()
		return nil, nil
	case "lang":
		if q.Lang != "de" && q.Lang != "en" {
			return nil, fmt.Errorf("Language")
		}
		setLanguage(q.Lang)
		return nil, saveLanguage(q.Lang)
	case "flash":
		return nil, a.startFlash(q)
	case "flashstatus":
		return a.flashInfo(), nil
	case "shutdown":
		if !q.Confirm {
			return nil, fmt.Errorf("Beenden bestätigen")
		}
		c.disconnect()
		a.m.close()
		select {
		case <-a.done:
		default:
			close(a.done)
		}
		return nil, nil
	}
	return nil, fmt.Errorf("Unbekannte Aktion")
}
func jsonReply(w http.ResponseWriter, data any, e error) {
	w.Header().Set("Content-Type", "application/json")
	if e != nil {
		w.WriteHeader(400)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": display(e.Error())})
		return
	}
	_ = json.NewEncoder(w).Encode(data)
}
func (a *linuxApp) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
	if r.Host != a.host || !strings.HasPrefix(r.URL.Path, "/"+a.token+"/") {
		http.NotFound(w, r)
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/"+a.token+"/")
	if r.Method == "GET" {
		switch path {
		case "":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(linuxUI)
			return
		case "logo.png":
			w.Header().Set("Content-Type", "image/png")
			w.Write(linuxLogo)
			return
		case "state":
			phase, _ := strconv.Atoi(r.URL.Query().Get("phase"))
			if r.URL.Query().Get("phase") == "" {
				phase = -1
			}
			a.mu.Lock()
			appOn, clients, webOn := a.companion.running(), a.companion.clientCount(), a.m.running()
			a.mu.Unlock()
			v := localizedView(a.c.viewPhase(true, phase), language())
			jsonReply(w, struct {
				View
				Cell, NextCell       CellSetup
				Early                *EarlyChargeStop
				Rest                 time.Time
				Web                  webState
				AppActive, WebActive bool
				AppClients           int
			}{v, v.Cell, v.NextCell, v.EarlyStop, v.RestSince, a.c.webStatus(), appOn, webOn, clients}, nil)
			return
		case "esp":
			a.mu.Lock()
			t := a.target
			until := a.restartUntil
			a.mu.Unlock()
			if !until.IsZero() && time.Now().Before(until) {
				// UI polls approximately every 4 seconds in restart state.
				a.mu.Lock()
				a.discover()
				t = a.target
				until = a.restartUntil
				a.mu.Unlock()
			}
			a.c.mu.Lock()
			if a.c.p != nil {
				if p, ok := a.c.p.(*tcpPort); ok && p.authenticated {
					t = espDevice{Address: a.c.name, State: "UNVERIFIED"}
				} else {
					t = espDevice{}
				}
			}
			a.c.mu.Unlock()
			if t.Address == "" {
				jsonReply(w, map[string]any{"Target": t}, nil)
				return
			}
			s, e := queryESPStatus(t)
			msg := ""
			if e != nil {
				msg = e.Error()
			}
			jsonReply(w, map[string]any{"Target": t, "Status": s, "Error": msg, "Restarting": !until.IsZero() && time.Now().Before(until)}, nil)
			return
		case "init":
			jsonReply(w, map[string]any{"Ports": ports(), "Target": a.statusTarget(), "Lang": language(), "IDF": os.Getenv("IDF_PATH")}, nil)
			return
		}
	}
	if r.Method != "POST" || r.Header.Get("X-BatteryLab-Local") != "1" || r.Header.Get("Origin") != "http://"+a.host {
		http.Error(w, "Forbidden", 403)
		return
	}
	switch path {
	case "action":
		r.Body = http.MaxBytesReader(w, r.Body, 65536)
		var q linuxReq
		d := json.NewDecoder(r.Body)
		d.DisallowUnknownFields()
		if e := d.Decode(&q); e != nil {
			jsonReply(w, nil, e)
			return
		}
		v, e := a.action(q)
		jsonReply(w, v, e)
	case "import":
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.busy() {
			jsonReply(w, nil, fmt.Errorf("Firmware-Flash läuft"))
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 32<<20)
		f, e := os.CreateTemp("", "batterylab-import-*.csv")
		if e != nil {
			jsonReply(w, nil, e)
			return
		}
		defer os.Remove(f.Name())
		_, e = io.Copy(f, r.Body)
		ce := f.Close()
		if e == nil {
			e = ce
		}
		if e == nil {
			e = a.c.importFile(f.Name())
		}
		jsonReply(w, nil, e)
	case "reference", "archived-pdf":
		r.Body = http.MaxBytesReader(w, r.Body, 32<<20)
		f, e := os.CreateTemp("", "batterylab-reference-*.json")
		if e != nil {
			jsonReply(w, nil, e)
			return
		}
		defer os.Remove(f.Name())
		_, e = io.Copy(f, r.Body)
		ce := f.Close()
		if e == nil {
			e = ce
		}
		if e != nil {
			jsonReply(w, nil, e)
			return
		}
		report, e := loadReport(f.Name())
		if e != nil {
			jsonReply(w, nil, e)
			return
		}
		if path == "archived-pdf" {
			p, e := measurementFile("_Pruefbericht.pdf")
			if e == nil {
				e = saveReportPDF(p, report)
			}
			if e == nil {
				e = writeJSON(strings.TrimSuffix(p, ".pdf")+".json", report)
			}
			jsonReply(w, p, e)
			return
		}
		ah, label, e := referenceFromReport(report)
		jsonReply(w, map[string]any{"Ah": ah, "Label": label}, e)
	case "png":
		r.Body = http.MaxBytesReader(w, r.Body, 12<<20)
		b, e := io.ReadAll(r.Body)
		if e != nil {
			jsonReply(w, nil, e)
			return
		}
		cfg, e := png.DecodeConfig(bytes.NewReader(b))
		if e != nil || cfg.Width > 4096 || cfg.Height > 4096 || cfg.Width < 1 || cfg.Height < 1 {
			jsonReply(w, nil, fmt.Errorf("Ungültiges PNG"))
			return
		}
		if _, e = png.Decode(bytes.NewReader(b)); e != nil {
			jsonReply(w, nil, e)
			return
		}
		p, e := measurementFile("_Kurven.png")
		if e == nil {
			e = os.WriteFile(p, b, 0600)
		}
		jsonReply(w, p, e)
	default:
		http.NotFound(w, r)
	}
}
func main() {
	if e := os.MkdirAll(dataDir(), 0700); e != nil {
		panic(e)
	}
	lock, e := os.OpenFile(filepath.Join(dataDir(), "linux.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		panic(e)
	}
	defer lock.Close()
	if e = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); e != nil {
		fmt.Fprintln(os.Stderr, "BatteryLab already running")
		return
	}
	loadLanguage()
	if _, e = ensureMeasurementDir(); e != nil {
		fmt.Fprintln(os.Stderr, e)
		return
	}
	var secret [32]byte
	if _, e = rand.Read(secret[:]); e != nil {
		panic(e)
	}
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		panic(e)
	}
	a := &linuxApp{target: loadLastESP(), done: make(chan struct{}), host: l.Addr().String(), token: hex.EncodeToString(secret[:])}
	_ = a.c.selectCell(loadCells().Selected)
	srv := &http.Server{Handler: a, ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 45 * time.Second, WriteTimeout: 50 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 8192}
	go srv.Serve(l)
	url := "http://" + a.host + "/" + a.token + "/"
	fmt.Println("BatteryLab Linux", appVersion, "— private local UI:", url)
	fmt.Println("Keep this process running; closing the browser tab does NOT stop a test. Use STOP and Exit.")
	if len(os.Args) < 2 || os.Args[1] != "--no-browser" {
		_ = exec.Command("xdg-open", url).Start()
	}
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	select {
	case <-sig:
	case <-a.done:
	}
	a.mu.Lock()
	a.c.disconnect()
	a.m.close()
	a.companion.close()
	a.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}
