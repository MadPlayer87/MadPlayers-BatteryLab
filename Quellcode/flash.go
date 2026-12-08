package main

import (
	"crypto/rand"
	"embed"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

//go:embed esp32firmware
var espSource embed.FS

var flashCOM = regexp.MustCompile(`^COM[1-9][0-9]{0,3}$`)
var flashMAC = regexp.MustCompile(`(?im)^\s*MAC(?: address)?:\s*([0-9a-f]{2}(?::[0-9a-f]{2}){5})\s*$`)

type flashSettings struct {
	Port, IDF, SSID, Password, Code string
	RGBGPIO                         int // 0 is the legacy/default value (GPIO48)
	Waveshare                       bool
	NetworkMode                     int    // 0 Wi-Fi, 1 LAN, 2 LAN preferred + Wi-Fi
	RGBOrder                        string // empty = board default
}

func rgbGPIO(pin int) int {
	if pin == 0 {
		return 48
	}
	return pin
}
func validRGBGPIO(pin int) bool { return pin == 0 || pin == 48 || pin == 38 || pin == -1 }

func (s flashSettings) rgbPin() int {
	if s.Waveshare && s.RGBGPIO == 0 {
		return 38
	}
	return rgbGPIO(s.RGBGPIO)
}
func (s flashSettings) rgbOrder() string {
	if s.RGBOrder != "" {
		return s.RGBOrder
	}
	if s.Waveshare {
		return "RGB"
	}
	return "GRB"
}
func (s flashSettings) networkName() string {
	switch s.NetworkMode {
	case 1:
		return "Ethernet / PoE"
	case 2:
		return "LAN bevorzugt + WLAN"
	default:
		return "WLAN"
	}
}
func (s flashSettings) boardName() string {
	if s.Waveshare {
		return "Waveshare ESP32-S3-POE-ETH-8DI-8DO"
	}
	return "ESP32-S3 N16R8F DevKit"
}

// Append incremental log snapshots; replace only when bounded history was trimmed.
func flashLogDelta(old, next string) (text string, replace bool) {
	if strings.HasPrefix(next, old) {
		return next[len(old):], false
	}
	return next, true
}

func (s flashSettings) validate() error {
	if !validRGBGPIO(s.RGBGPIO) {
		return fmt.Errorf("RGB-GPIO: 48, 38 oder aus auswählen")
	}
	if s.NetworkMode < 0 || s.NetworkMode > 2 || (!s.Waveshare && s.NetworkMode != 0) {
		return fmt.Errorf("Netzwerkmodus passt nicht zur Hardware")
	}
	if s.Waveshare && s.rgbPin() != 38 && s.rgbPin() != -1 {
		return fmt.Errorf("Waveshare: RGB nur auf GPIO38 oder aus")
	}
	if s.rgbOrder() != "RGB" && s.rgbOrder() != "GRB" {
		return fmt.Errorf("RGB-Farbreihenfolge: RGB oder GRB")
	}
	if !flashCOM.MatchString(s.Port) {
		return fmt.Errorf("ESP32-Programmier-COM-Port auswählen")
	}
	if s.NetworkMode != 1 {
		if !utf8.ValidString(s.SSID) || len(s.SSID) < 1 || len(s.SSID) > 32 || strings.ContainsFunc(s.SSID, unicode.IsControl) {
			return fmt.Errorf("WLAN-Name: 1–32 UTF-8-Bytes ohne Steuerzeichen")
		}
		if len(s.Password) < 8 || len(s.Password) > 63 {
			return fmt.Errorf("WPA2-Passwort: 8–63 ASCII-Zeichen")
		}
		for _, c := range s.Password {
			if c < 32 || c > 126 {
				return fmt.Errorf("WPA2-Passwort: nur druckbare ASCII-Zeichen")
			}
		}
	}
	if !validPairCode(s.Code) || strings.Trim(s.Code, "0") == "" {
		return fmt.Errorf("Ungültiger Verbindungscode")
	}
	return nil
}
func newFlashCode() (string, error) {
	var b [32]byte
	_, e := rand.Read(b[:])
	if e != nil {
		return "", e
	}
	return hex.EncodeToString(b[:]), nil
}
func flashDefaults(s flashSettings) string {
	if s.NetworkMode == 1 {
		s.SSID = ""
		s.Password = ""
	}
	flag := func(name string, on bool) string {
		if on {
			return "CONFIG_" + name + "=y\n"
		}
		return "# CONFIG_" + name + " is not set\n"
	}
	return "CONFIG_BL_WIFI_SSID=" + strconv.Quote(s.SSID) + "\nCONFIG_BL_WIFI_PASSWORD=" + strconv.Quote(s.Password) + "\nCONFIG_BL_PAIR_CODE=" + strconv.Quote(s.Code) + "\nCONFIG_BL_RGB_GPIO=" + strconv.Itoa(s.rgbPin()) + "\nCONFIG_BL_NETWORK_MODE=" + strconv.Itoa(s.NetworkMode) + "\n" + flag("BL_WAVESHARE", s.Waveshare) + flag("BL_RGB_ORDER_RGB", s.rgbOrder() == "RGB")
}
func extractFirmware(dir string) error {
	return fs.WalkDir(espSource, "esp32firmware", func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		rel := strings.TrimPrefix(strings.TrimPrefix(p, "esp32firmware"), "/")
		dest := filepath.Join(dir, filepath.FromSlash(rel))
		if d.IsDir() {
			return os.MkdirAll(dest, 0700)
		}
		b, e := espSource.ReadFile(p)
		if e != nil {
			return e
		}
		return os.WriteFile(dest, b, 0600)
	})
}
func flashedDevice(log string) string {
	var found string
	for _, m := range flashMAC.FindAllStringSubmatch(log, -1) {
		suffix := strings.ToUpper(strings.ReplaceAll(m[1], ":", ""))
		name := "BatteryLab-" + suffix[6:]
		if found != "" && name != found {
			return ""
		}
		found = name
	}
	return found
}

// Prefer the existing ESP-IDF 5.5 virtual environment, not the global Python.
// A candidate must contain both a venv configuration and the Windows interpreter.
func flashPythonEnv(roots []string, inherited string) (root, env string) {
	valid := func(p string) bool {
		if !filepath.IsAbs(p) || strings.ContainsAny(p, "%\r\n\"") {
			return false
		}
		for _, n := range []string{"pyvenv.cfg", filepath.Join("Scripts", "python.exe")} {
			f, e := os.Stat(filepath.Join(p, n))
			if e != nil || !f.Mode().IsRegular() {
				return false
			}
		}
		return true
	}
	pattern := regexp.MustCompile(`^idf5\.5_py3\.[0-9]+_env$`)
	for _, r := range roots {
		if r == "" || !filepath.IsAbs(r) || strings.ContainsAny(r, "%\r\n\"") {
			continue
		}
		// Use an already selected environment only if it belongs to this tools root.
		if pattern.MatchString(filepath.Base(inherited)) && strings.EqualFold(filepath.Clean(filepath.Dir(inherited)), filepath.Join(r, "python_env")) && valid(inherited) {
			return r, inherited
		}
		matches, _ := filepath.Glob(filepath.Join(r, "python_env", "idf5.5_py3.*_env"))
		// Glob returns sorted results; prefer a complete installation over a missing one.
		for j := len(matches) - 1; j >= 0; j-- {
			if pattern.MatchString(filepath.Base(matches[j])) && valid(matches[j]) {
				return r, matches[j]
			}
		}
	}
	return "", ""
}

// All commands are fixed. User credentials are written only into Kconfig defaults.
const flashBatch = `@echo off
setlocal DisableDelayedExpansion
echo [BatteryLab] ESP-IDF Python wird geprueft
if not exist "%BL_PYTHON%" goto :env_error
set "PYTHONHOME="
set "PYTHONPATH="
"%BL_PYTHON%" -c "import click, sys; print(sys.executable)"
if errorlevel 1 goto :env_error
set "IDF_PYTHON_ENV_PATH=%BL_PYTHON_ENV%"
set "PATH=%BL_PYTHON_ENV%\Scripts;%PATH%"
call export.bat
if errorlevel 1 goto :env_error
"%BL_PYTHON%" "%IDF_PATH%\tools\idf_tools.py" check-python-dependencies
if errorlevel 1 goto :env_error
"%BL_PYTHON%" "%IDF_PATH%\tools\idf_tools.py" check
if errorlevel 1 goto :env_error
cd /d "%BL_BUILD_DIR%"
if errorlevel 1 exit /b 1
echo [BatteryLab] ESP-IDF Version
"%BL_PYTHON%" "%IDF_PATH%\tools\idf.py" --version
if errorlevel 1 exit /b 1
echo [BatteryLab] Ausgewaehlter Programmieranschluss: %BL_FLASH_PORT%
echo [BatteryLab] ESP32-S3 vor dem Build pruefen
"%BL_PYTHON%" -m esptool --chip esp32s3 --port "%BL_FLASH_PORT%" --baud 115200 --before default_reset --after hard_reset read_mac
if errorlevel 1 goto :port_error
echo [BatteryLab] Firmware konfigurieren
"%BL_PYTHON%" "%IDF_PATH%\tools\idf.py" -D "SDKCONFIG_DEFAULTS=sdkconfig.defaults;sdkconfig.local" set-target esp32s3
if errorlevel 1 exit /b 1
echo [BatteryLab] Firmware kompilieren
"%BL_PYTHON%" "%IDF_PATH%\tools\idf.py" -D "SDKCONFIG_DEFAULTS=sdkconfig.defaults;sdkconfig.local" build
if errorlevel 1 exit /b 1
echo [BatteryLab] Firmware schreiben und verifizieren
cd /d "%BL_BUILD_DIR%\build"
if errorlevel 1 exit /b 1
if not exist flash_args exit /b 1
echo [BatteryLab] Flash ausschliesslich ueber %BL_FLASH_PORT%
"%BL_PYTHON%" -m esptool --chip esp32s3 --port "%BL_FLASH_PORT%" --baud 115200 --before default_reset --after hard_reset write_flash "@flash_args"
if errorlevel 1 exit /b 1
echo [BatteryLab] Flash erfolgreich
exit /b 0
:port_error
echo [BatteryLab] Kein Flash gestartet. ESP32-S3 ueber %BL_FLASH_PORT% nicht erreichbar.
echo [BatteryLab] Geraetemanager pruefen: ESP32 abziehen, wieder anstecken und neuen COM-Port waehlen.
echo [BatteryLab] Andere serielle Programme schliessen. Falls noetig BOOT halten und RESET kurz druecken.
exit /b 1
:env_error
echo [BatteryLab] ESP-IDF-Umgebung nicht einsatzbereit. Kein Flash gestartet.
echo [BatteryLab] ESP-IDF 5.5 Command Prompt oeffnen und idf.py --version pruefen.
echo [BatteryLab] Falls noetig: install.bat esp32s3 und danach export.bat.
exit /b 1
`
