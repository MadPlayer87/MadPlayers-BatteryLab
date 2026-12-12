//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"unsafe"
)

const idFlasher = 146

var flashWin uintptr
var flashControls map[int]uintptr
var flashCallback = syscall.NewCallback(flashWnd)
var flashBusy bool
var flashJob *flashProgress
var flashLastCode string
var flashLastText string
var flashSuccess bool
var flashDevice string

type flashProgress struct {
	mu                                          sync.Mutex
	text, partial, password, code, ssid, device string
	done                                        bool
	err                                         error
}

func quotedSecret(s string) string { q := strconv.Quote(s); return q[1 : len(q)-1] }
func (p *flashProgress) line(s string) {
	if n := flashedDevice(s); n != "" {
		if p.device == "" {
			p.device = n
		} else if p.device != n {
			p.device = "?"
		}
	}
	for _, secret := range []string{p.password, p.code, p.ssid} {
		if secret != "" {
			s = strings.ReplaceAll(s, secret, "[privat]")
			s = strings.ReplaceAll(s, quotedSecret(secret), "[privat]")
		}
	}
	p.text += s + "\r\n"
	if len(p.text) > 36000 {
		p.text = p.text[len(p.text)-30000:]
		if i := strings.IndexByte(p.text, '\n'); i >= 0 {
			p.text = p.text[i+1:]
		}
	}
}
func (p *flashProgress) Write(b []byte) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.partial += string(b)
	for {
		i := strings.IndexAny(p.partial, "\r\n")
		if i < 0 {
			break
		}
		if i > 0 {
			p.line(p.partial[:i])
		}
		p.partial = p.partial[i+1:]
	}
	if len(p.partial) > 65536 {
		p.partial = ""
		p.line("[Lange Ausgabe ausgelassen]")
	}
	return len(b), nil
}
func (p *flashProgress) finish(e error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.partial != "" {
		p.line(p.partial)
		p.partial = ""
	}
	p.err = e
	p.done = true
}
func (p *flashProgress) snapshot() (string, string, bool, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.text, p.device, p.done, p.err
}
func validIDF(dir string) bool {
	if dir == "" || !filepath.IsAbs(dir) || strings.ContainsAny(dir, "%\r\n\"") {
		return false
	}
	for _, p := range []string{"export.bat", filepath.Join("tools", "idf.py")} {
		s, e := os.Stat(filepath.Join(dir, p))
		if e != nil || s.IsDir() {
			return false
		}
	}
	ver, e := os.ReadFile(filepath.Join(dir, "tools", "cmake", "version.cmake"))
	if e != nil {
		return false
	}
	return regexp.MustCompile(`(?m)^\s*set\(IDF_VERSION_MAJOR\s+5\s*\)`).Match(ver) && regexp.MustCompile(`(?m)^\s*set\(IDF_VERSION_MINOR\s+5\s*\)`).Match(ver)
}
func findIDF() string {
	for _, p := range []string{os.Getenv("IDF_PATH"), readIDFPath()} {
		if validIDF(p) {
			return p
		}
	}
	roots := []string{`C:\Espressif\frameworks`, `C:\esp`, filepath.Join(os.Getenv("USERPROFILE"), ".espressif"), filepath.Join(os.Getenv("USERPROFILE"), "esp"), filepath.Join(os.Getenv("LOCALAPPDATA"), "Espressif", "frameworks"), os.Getenv("IDF_TOOLS_PATH")}
	for _, r := range roots {
		if r == "" {
			continue
		}
		matches, _ := filepath.Glob(filepath.Join(r, "esp-idf*"))
		for i := len(matches) - 1; i >= 0; i-- {
			if validIDF(matches[i]) {
				return matches[i]
			}
		}
		if validIDF(filepath.Join(r, "frameworks", "esp-idf")) {
			return filepath.Join(r, "frameworks", "esp-idf")
		}
		matches, _ = filepath.Glob(filepath.Join(r, "frameworks", "esp-idf*"))
		for i := len(matches) - 1; i >= 0; i-- {
			if validIDF(matches[i]) {
				return matches[i]
			}
		}
	}
	return ""
}
func readIDFPath() string {
	b, _ := os.ReadFile(filepath.Join(dataDir(), "ESP32-IDF-Pfad.txt"))
	return strings.TrimSpace(string(b))
}
func flashGet(id int) string {
	h := flashControls[id]
	n := ccall(getlen, h)
	b := make([]uint16, n+2)
	ccall(gettext, h, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
	return syscall.UTF16ToString(b)
}
func flashSet(id int, s string) {
	if id == 15 {
		s = display(s)
	}
	ccall(settext, flashControls[id], ptr(s))
}
func flashChild(id int, cl, s string, x, y, w, h int, style uintptr) {
	if cl == "STATIC" || cl == "BUTTON" {
		s = tr(s)
	}
	a := ccall(create, 0, ptr(cl), ptr(s), 0x50000000|auxStyle(cl, style), uintptr(x), uintptr(y), uintptr(w), uintptr(h), flashWin, uintptr(id), inst, 0)
	flashControls[id] = a
	ccall(sendmsg, a, 0x30, font, 1)
	themeChild(a)
}
func flashLabel(id int, s string, x, y, w, h int)  { flashChild(id, "STATIC", s, x, y, w, h, 0) }
func flashButton(id int, s string, x, y, w, h int) { flashChild(id, "BUTTON", s, x, y, w, h, 0x10000) }
func flashEdit(id int, s string, x, y, w, h int, extra uintptr) {
	flashChild(id, "EDIT", s, x, y, w, h, 0x00810080|extra)
}
func flashAlert(s string) {
	themedMessage(flashWin, display(s), tr("BatteryLab – ESP32-Firmware"), 0x30)
}

// HARDWARE\DEVICEMAP\SERIALCOMM lists serial ports registered by active drivers.
// QueryDosDevice alone can include legacy or stale DOS aliases.
func flashAvailablePorts() []string {
	sub, _ := syscall.UTF16PtrFromString(`HARDWARE\DEVICEMAP\SERIALCOMM`)
	var key syscall.Handle
	if syscall.RegOpenKeyEx(syscall.HKEY_LOCAL_MACHINE, sub, 0, syscall.KEY_READ, &key) != nil {
		return nil
	}
	defer syscall.RegCloseKey(key)
	enum := syscall.NewLazyDLL("advapi32.dll").NewProc("RegEnumValueW")
	seen := map[string]bool{}
	result := []string{}
	for i := uintptr(0); ; i++ {
		var name [512]uint16
		var value [512]uint16
		nameLen, valueLen, typ := uint32(len(name)), uint32(len(value)*2), uint32(0)
		r, _, _ := enum.Call(uintptr(key), i, uintptr(unsafe.Pointer(&name[0])), uintptr(unsafe.Pointer(&nameLen)), 0, uintptr(unsafe.Pointer(&typ)), uintptr(unsafe.Pointer(&value[0])), uintptr(unsafe.Pointer(&valueLen)))
		if r == 259 {
			break
		} // ERROR_NO_MORE_ITEMS
		if r != 0 {
			break
		}
		if typ != syscall.REG_SZ {
			continue
		}
		p := strings.ToUpper(syscall.UTF16ToString(value[:]))
		if flashCOM.MatchString(p) && !seen[p] {
			seen[p] = true
			result = append(result, p)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		a, _ := strconv.Atoi(result[i][3:])
		b, _ := strconv.Atoi(result[j][3:])
		return a < b
	})
	return result
}
func flashPorts() {
	old := flashGet(1)
	ccall(sendmsg, flashControls[1], 0x14b, 0, 0)
	for i, p := range flashAvailablePorts() {
		ccall(sendmsg, flashControls[1], 0x143, 0, ptr(p))
		if old == p {
			ccall(sendmsg, flashControls[1], 0x14e, uintptr(i), 0)
		}
	}
}
func setFlashBusy(b bool) {
	flashBusy = b
	for _, id := range []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 12, 13, 17, 18, 19, 20} {
		ccall(enable, flashControls[id], boolnum(!b))
	}
	if b {
		ccall(enable, flashControls[11], 0)
	} else {
		ccall(enable, flashControls[11], 1)
		flashSyncHardware(false)
	}
}
func chooseIDFExport(owner uintptr) string {
	f := make([]uint16, 32768)
	filter := []uint16{}
	for _, s := range []string{"ESP-IDF export.bat", "export.bat", ""} {
		v, _ := syscall.UTF16FromString(s)
		filter = append(filter, v...)
	}
	of := openfilename{Size: uint32(unsafe.Sizeof(openfilename{})), Owner: owner, Filter: uintptr(unsafe.Pointer(&filter[0])), FilterIndex: 1, File: uintptr(unsafe.Pointer(&f[0])), MaxFile: uint32(len(f)), Title: ptr(tr("export.bat im ESP-IDF-Ordner auswählen")), Flags: 0x1000 | 0x800 | 0x8 | 0x80000}
	if ccall(syscall.NewLazyDLL("comdlg32.dll").NewProc("GetOpenFileNameW"), uintptr(unsafe.Pointer(&of))) == 0 {
		return ""
	}
	path := syscall.UTF16ToString(f)
	dir := filepath.Dir(path)
	if !strings.EqualFold(filepath.Base(path), "export.bat") || !validIDF(dir) {
		flashAlert("Kein gültiger ESP-IDF-Ordner")
		return ""
	}
	return dir
}
func flashRecovery() string { return filepath.Join(dataDir(), "ESP32-Pairing", "Letzter-Flash.dpapi") }
func saveFlashRecovery(code string) error {
	b, e := cryptCode([]byte(code), true)
	if e != nil {
		return e
	}
	p := flashRecovery()
	if e = os.MkdirAll(filepath.Dir(p), 0700); e != nil {
		return e
	}
	return os.WriteFile(p, b, 0600)
}
func readFlashRecovery() string {
	b, e := os.ReadFile(flashRecovery())
	if e != nil {
		return ""
	}
	b, e = cryptCode(b, false)
	if e != nil || !validPairCode(string(b)) {
		return ""
	}
	return string(b)
}
func doFlash(s flashSettings, p *flashProgress) {
	var e error
	defer func() { p.finish(e) }()
	dir, err := os.MkdirTemp("", "BatteryLab-ESP32-")
	if err != nil {
		e = err
		return
	}
	defer func() {
		if er := os.RemoveAll(dir); er != nil {
			fmt.Fprintln(p, "WARNUNG: Temporäre Firmwaredateien konnten nicht gelöscht werden:", dir)
		}
	}()
	if strings.ContainsAny(dir, "%\r\n\"") {
		e = fmt.Errorf("Temporärer Pfad enthält nicht unterstützte Zeichen")
		return
	}
	if e = extractFirmware(dir); e != nil {
		return
	}
	if e = os.WriteFile(filepath.Join(dir, "sdkconfig.local"), []byte(flashDefaults(s)), 0600); e != nil {
		return
	}
	script := filepath.Join(dir, "run-flash.cmd")
	if e = os.WriteFile(script, []byte(strings.ReplaceAll(flashBatch, "\n", "\r\n")), 0600); e != nil {
		return
	}
	cmdPath := filepath.Join(os.Getenv("SystemRoot"), "System32", "cmd.exe")
	cmd := exec.Command(cmdPath)
	cmd.Dir = s.IDF
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000, CmdLine: `cmd.exe /D /V:OFF /S /C ""` + script + `""`}
	base := filepath.Dir(filepath.Dir(s.IDF))
	root, pyEnv := flashPythonEnv([]string{os.Getenv("IDF_TOOLS_PATH"), base, `C:\Espressif`, filepath.Join(os.Getenv("USERPROFILE"), ".espressif")}, os.Getenv("IDF_PYTHON_ENV_PATH"))
	if pyEnv == "" {
		e = fmt.Errorf("Keine ESP-IDF 5.5 Python-Umgebung gefunden (Scripts\\python.exe)")
		fmt.Fprintln(p, "[BatteryLab] Keine passende Python-Umgebung gefunden. Kein Flash gestartet.")
		fmt.Fprintln(p, "[BatteryLab] ESP-IDF Command Prompt starten; install.bat esp32s3 ausfuehren, falls erforderlich.")
		return
	}
	py := filepath.Join(pyEnv, "Scripts", "python.exe")
	fmt.Fprintln(p, "[BatteryLab] Ausgewählter Programmieranschluss:", s.Port)
	fmt.Fprintln(p, "[BatteryLab] RGB LED GPIO:", s.rgbPin(), s.rgbOrder())
	fmt.Fprintln(p, "[BatteryLab] Hardware:", s.boardName(), "/", s.networkName())
	fmt.Fprintln(p, "[BatteryLab] Gefundene ESP-IDF Python-Umgebung:", pyEnv)
	paths := []string{filepath.Dir(py)}
	// The official Windows installer can install Git outside the global PATH.
	for _, glob := range []string{"idf-git/*/cmd/git.exe", "idf-git/*/bin/git.exe", "git/*/cmd/git.exe", "git/*/bin/git.exe"} {
		matches, _ := filepath.Glob(filepath.Join(root, "tools", filepath.FromSlash(glob)))
		for _, m := range matches {
			paths = append(paths, filepath.Dir(m))
		}
	}
	paths = append(paths, os.Getenv("PATH"))
	cmd.Env = append(os.Environ(), "BL_BUILD_DIR="+dir, "BL_FLASH_PORT="+s.Port, "IDF_PATH="+s.IDF, "IDF_TARGET=esp32s3", "IDF_TOOLS_PATH="+root, "IDF_PYTHON_ENV_PATH="+pyEnv, "BL_PYTHON_ENV="+pyEnv, "BL_PYTHON="+py, "PATH="+strings.Join(paths, ";"), "PYTHONHOME=", "PYTHONPATH=")
	cmd.Stdout = p
	cmd.Stderr = p
	e = cmd.Run()
}
func startFlash() {
	if flashBusy || ctrl.view(false).Connected || ctrl.view(false).Running {
		flashAlert("Zuerst Batterietester trennen und Test beenden.")
		return
	}
	s := flashSettings{Port: flashGet(1), IDF: strings.Trim(strings.TrimSpace(flashGet(2)), `"`), SSID: flashGet(3), Password: flashGet(4), RGBGPIO: 48, Waveshare: flashSelection(18) == 1, NetworkMode: flashSelection(19), RGBOrder: "GRB"}
	if flashSelection(20) == 1 {
		s.RGBOrder = "RGB"
	}
	if s.NetworkMode == 1 {
		s.SSID = ""
		s.Password = ""
	}
	switch ccall(sendmsg, flashControls[17], 0x147, 0, 0) { // CB_GETCURSEL
	case 1:
		s.RGBGPIO = 38
	case 2:
		s.RGBGPIO = -1
	}
	if !validIDF(s.IDF) {
		flashAlert("ESP-IDF 5.5.x nicht gefunden. Bitte installieren und den Ordner mit export.bat auswählen/eintragen.")
		return
	}
	if !strings.HasPrefix(strings.ToUpper(s.Port), "COM") {
		flashAlert("Programmier-COM-Port auswählen.")
		return
	}
	exists := false
	for _, v := range flashAvailablePorts() {
		if v == s.Port {
			exists = true
		}
	}
	if !exists {
		flashAlert("Dieser COM-Port ist nicht aktiv. ESP32 abziehen, wieder einstecken, COM suchen und den neu erschienenen Port auswählen.")
		return
	}
	var e error
	s.Code, e = newFlashCode()
	if e != nil {
		flashAlert(e.Error())
		return
	}
	if e = s.validate(); e != nil {
		flashAlert(e.Error())
		return
	}
	if themedMessage(flashWin, s.boardName()+display(" über ")+s.Port+" / "+tr(s.networkName())+display(" programmieren?\n\nDer ausgewählte ESP32 wird überschrieben. YPSDZ muss sicher gestoppt und vom ESP32 getrennt sein. USB-OTG-Jumper am Waveshare vor PC-Anschluss entfernen. Geeigneten Programmieranschluss verwenden.\n\nDer Vorgang baut die Firmware lokal, lädt bei Bedarf Espressif-Komponenten herunter und flasht sie. Nicht abziehen oder Windows beenden. WLAN-Daten bleiben in der Firmware gespeichert."), tr("Flash-Freigabe"), 0x34|0x100) != 6 {
		return
	}
	if e = saveFlashRecovery(s.Code); e != nil {
		flashAlert("Verbindungscode konnte nicht gesichert werden: " + e.Error())
		return
	}
	if !ctrl.beginMaintenance() {
		flashAlert("Tester inzwischen verbunden – zuerst trennen.")
		return
	}
	_ = os.WriteFile(filepath.Join(dataDir(), "ESP32-IDF-Pfad.txt"), []byte(s.IDF), 0600)
	flashLastCode = s.Code
	flashSuccess = false
	flashDevice = ""
	flashSet(14, s.Code)
	flashSet(4, "")
	flashSet(15, "Firmware wird erstellt – bitte angeschlossen lassen.")
	flashSet(16, "")
	flashLastText = ""
	flashJob = &flashProgress{password: s.Password, code: s.Code, ssid: s.SSID}
	setFlashBusy(true)
	go doFlash(s, flashJob)
}

// Do not reset the edit control on every timer tick. Use a valid UTF-16
// end position, not EM_SETSEL(-1,-1), which merely clears the selection.
// Force bottom scrolling even while another control has keyboard focus.
func updateFlashLog(old, next string) {
	h := flashControls[16]
	delta, replace := flashLogDelta(old, next)
	ccall(sendmsg, h, 0x000b, 0, 0) // WM_SETREDRAW false
	if replace {
		flashSet(16, next)
	} else if delta != "" {
		end := ccall(getlen, h)
		ccall(sendmsg, h, 0xb1, end, end)      // EM_SETSEL
		ccall(sendmsg, h, 0xcf, 0, 0)          // EM_SETREADONLY false (synchronous GUI-thread update)
		ccall(sendmsg, h, 0xc2, 0, ptr(delta)) // EM_REPLACESEL, no undo
		ccall(sendmsg, h, 0xcf, 1, 0)
		if flashGet(16) != next {
			flashSet(16, next)
		} // defensive fallback if edit rejected text
	}
	end := ccall(getlen, h)
	ccall(sendmsg, h, 0xb1, end, end)
	ccall(sendmsg, h, 0xb7, 0, 0)  // EM_SCROLLCARET
	ccall(sendmsg, h, 0x115, 7, 0) // WM_VSCROLL, SB_BOTTOM
	ccall(sendmsg, h, 0x000b, 1, 0)
	ccall(up("InvalidateRect"), h, 0, 1)
}
func flashTick() {
	if flashJob == nil {
		return
	}
	t, name, done, e := flashJob.snapshot()
	if t != flashLastText {
		updateFlashLog(localizedFlashLog(flashLastText), localizedFlashLog(t))
		flashLastText = t
	}
	if !done {
		return
	}
	flashJob = nil
	ctrl.endMaintenance()
	setFlashBusy(false)
	if e != nil {
		if strings.Contains(t, "Kein Flash gestartet.") {
			flashSet(15, "Vorprüfung fehlgeschlagen – kein Flash gestartet. Protokoll prüfen.")
		} else {
			flashSet(15, "Fehler – Protokoll prüfen. Flash möglicherweise unvollständig.")
		}
		flashAlert("Build/Flash fehlgeschlagen: " + e.Error() + "\nBitte das Protokoll prüfen. Firmware nicht als betriebsbereit ansehen.")
		return
	}
	flashSuccess = true
	note := "Flash erfolgreich. Verbindungscode unten kopieren."
	if strings.HasPrefix(name, "BatteryLab-") {
		if e := storeCode(name, flashLastCode); e == nil {
			flashDevice = name
			note = "Flash erfolgreich – Code für " + name + " gespeichert."
		}
	}
	flashSet(15, note)
	flashAlert(note + "\n\nESP32 starten lassen, YPSDZ am geeigneten USB-Host anschließen und anschließend im Hauptfenster ESP32-S3 suchen. USB- und Watchdog-Funktion mit kleinem Strom prüfen.")
}
func flashWnd(h uintptr, m uint32, w, l uintptr) uintptr {
	if v, ok := auxPaint(h, m, w, l, 8); ok {
		return v
	}
	switch m {
	case 0x111:
		if w>>16 == 1 { // CBN_SELCHANGE
			switch int(w & 0xffff) {
			case 18:
				flashSyncHardware(true)
			case 17, 19:
				flashSyncHardware(false)
			}
			return 0
		}
		if w>>16 != 0 {
			return 0
		}
		switch int(w & 0xffff) {
		case 5:
			flashPorts()
		case 6:
			flashSet(2, findIDF())
		case 7:
			ccall(syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW"), h, ptr("open"), ptr("https://docs.espressif.com/projects/esp-idf/en/v5.5/esp32s3/get-started/windows-setup.html"), 0, 0, 1)
		case 9:
			if p := chooseIDFExport(h); p != "" {
				flashSet(2, p)
			}
		case 8:
			startFlash()
		case 11:
			ccall(up("DestroyWindow"), h)
		case 12:
			flashLastCode = readFlashRecovery()
			flashSet(14, flashLastCode)
		case 13:
			if c := flashGet(14); validPairCode(c) {
				ccall(sendmsg, flashControls[14], 0xb1, 0, ^uintptr(0))
				ccall(sendmsg, flashControls[14], 0x301, 0, 0)
			}
		}
		return 0
	case 0x113:
		flashTick()
		return 0
	case 0x10:
		if !flashBusy {
			ccall(up("DestroyWindow"), h)
		} else {
			flashAlert("Während des Firmwarevorgangs bitte nicht schließen.")
		}
		return 0
	case 0x2:
		ccall(up("KillTimer"), h, 1)
		flashWin = 0
		ccall(enable, hwnd, 1)
		ccall(up("SetForegroundWindow"), hwnd)
		if flashSuccess {
			comboSelect(idTransport, 1)
			syncMode()
			refreshESP()
			for i, d := range espDevices {
				if d.Name == flashDevice {
					comboSelect(idESP, i)
					set(idCode, storedCode(d.Name))
					espScanNote = d.label()
					break
				}
			}
		}
		update()
		return 0
	}
	return ccall(defproc, h, uintptr(m), w, l)
}
func flashSelection(id int) int { return int(int32(ccall(sendmsg, flashControls[id], 0x147, 0, 0))) }
func flashCombo(id int, labels []string, selected int, x, y, w int) {
	flashChild(id, "COMBOBOX", "", x, y, w, 150, 0x10000|0x200000|3)
	for _, label := range labels {
		ccall(sendmsg, flashControls[id], 0x143, 0, ptr(tr(label)))
	}
	ccall(sendmsg, flashControls[id], 0x14e, uintptr(selected), 0)
}
func flashSyncHardware(reset bool) {
	if flashBusy {
		return
	}
	wave := flashSelection(18) == 1
	if reset {
		n, p, o := 0, 0, 0
		if wave {
			n, p, o = 1, 1, 1
		}
		for id, v := range map[int]int{19: n, 17: p, 20: o} {
			ccall(sendmsg, flashControls[id], 0x14e, uintptr(v), 0)
		}
	}
	if !wave {
		ccall(sendmsg, flashControls[19], 0x14e, 0, 0)
	}
	if wave && flashSelection(17) == 0 {
		ccall(sendmsg, flashControls[17], 0x14e, 1, 0)
	}
	ccall(enable, flashControls[19], boolnum(wave))
	wifi := flashSelection(19) != 1
	ccall(enable, flashControls[3], boolnum(wifi))
	ccall(enable, flashControls[4], boolnum(wifi))
}
func showFlasher() {
	if flashWin != 0 {
		return
	}
	v := ctrl.view(false)
	if v.Connected || v.Running {
		alert("Vor dem Flashen Batterietester sicher stoppen und Verbindung trennen.")
		return
	}
	class := "BatteryLabESP32Flash"
	wc := wndclass{Size: uint32(unsafe.Sizeof(wndclass{})), Proc: flashCallback, Instance: inst, Cursor: ccall(up("LoadCursorW"), 0, 32512), Background: 16, Class: ptr(class)}
	ccall(up("RegisterClassExW"), uintptr(unsafe.Pointer(&wc)))
	flashControls = map[int]uintptr{}
	flashWin = ccall(create, 0, ptr(class), ptr(tr("MadPlayer’s BatteryLab – ESP32 Firmware-Assistent")), 0x00c80000, 0x80000000, 0x80000000, 760, 835, hwnd, 0, inst, 0)
	if flashWin == 0 {
		alert("Firmware-Assistent konnte nicht geöffnet werden.")
		return
	}
	ccall(enable, hwnd, 0)
	flashLabel(100, "Hardware", 18, 12, 120, 24)
	flashCombo(18, []string{"ESP32-S3 N16R8F DevKit", "Waveshare ESP32-S3-POE-ETH-8DI-8DO"}, 0, 150, 9, 550)
	flashLabel(107, "Netzwerk", 18, 48, 120, 24)
	flashCombo(19, []string{"WLAN", "Ethernet / PoE", "LAN bevorzugt + WLAN"}, 0, 150, 45, 550)
	flashLabel(106, "RGB-LED GPIO", 18, 84, 125, 24)
	flashCombo(17, []string{"48 (Standard)", "38 (DevKit v1.1 / Waveshare)", "Aus"}, 0, 150, 81, 300)
	flashLabel(108, "Farbreihenfolge", 463, 84, 112, 24)
	flashCombo(20, []string{"GRB", "RGB"}, 0, 580, 81, 120)
	flashLabel(101, "Programmier-COM-Port", 18, 120, 180, 24)
	flashChild(1, "COMBOBOX", "", 200, 117, 230, 200, 0x10000|0x200000|3)
	flashButton(5, "COM suchen", 440, 117, 260, 28)
	flashLabel(102, "ESP-IDF 5.5.x Ordner", 18, 156, 180, 24)
	flashEdit(2, findIDF(), 200, 153, 500, 28, 0)
	flashButton(6, "IDF suchen", 200, 187, 135, 28)
	flashButton(9, "Ordner wählen", 345, 187, 135, 28)
	flashButton(7, "ESP-IDF installieren / Hilfe", 490, 187, 210, 28)
	flashLabel(103, "WLAN-Name (2,4 GHz)", 18, 229, 180, 24)
	flashEdit(3, "", 200, 226, 500, 28, 0)
	flashLabel(104, "WLAN-Passwort", 18, 265, 180, 24)
	flashEdit(4, "", 200, 262, 500, 28, 0x20)
	flashButton(8, "Firmware erstellen und aufspielen", 18, 302, 682, 36)
	flashLabel(15, "Programmierport auswählen. YPSDZ trennen; Waveshare: OTG-Jumper vor PC-Anschluss entfernen.", 18, 348, 682, 42)
	flashChild(16, "EDIT", "", 18, 392, 682, 244, 0x00810000|0x4|0x40|0x800|0x200000)
	ccall(sendmsg, flashControls[16], 0xc5, 100000, 0)
	flashLabel(105, "Verbindungscode (privat, nicht teilen)", 18, 646, 682, 22)
	flashEdit(14, "", 18, 670, 682, 26, 0x800)
	flashButton(12, "Letzten Code laden", 18, 708, 220, 30)
	flashButton(13, "Code kopieren", 248, 708, 200, 30)
	flashButton(11, "Schließen", 470, 708, 230, 30)
	flashLastCode = ""
	flashSuccess = false
	flashDevice = ""
	flashPorts()
	setFlashBusy(false)
	ccall(up("SetTimer"), flashWin, 1, 250, 0)
	themeTitle(flashWin)
	ccall(up("ShowWindow"), flashWin, 5)
	ccall(up("UpdateWindow"), flashWin)
}

func localizedFlashLog(s string) string {
	if language() != "en" {
		return s
	}
	lines := strings.Split(s, "\r\n")
	for i, l := range lines {
		if strings.HasPrefix(l, "[BatteryLab]") || strings.HasPrefix(l, "WARNUNG:") {
			lines[i] = display(l)
		}
	}
	return strings.Join(lines, "\r\n")
}
