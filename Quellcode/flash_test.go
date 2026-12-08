package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func exampleFlash() flashSettings {
	return flashSettings{Port: "COM13", SSID: "Mein WLAN", Password: "pass%&word!", Code: strings.Repeat("ab", 32)}
}
func TestFlashSettings(t *testing.T) {
	s := exampleFlash()
	if e := s.validate(); e != nil {
		t.Fatal(e)
	}
	for _, p := range []string{"COM0", "COM3 & echo", "COM-3", ""} {
		s.Port = p
		if s.validate() == nil {
			t.Fatal(p)
		}
	}
}
func TestFlashCredentials(t *testing.T) {
	s := exampleFlash()
	s.Password = "a\"b\\c%&d!"
	if e := s.validate(); e != nil {
		t.Fatal(e)
	}
	x := flashDefaults(s)
	if !strings.Contains(x, `CONFIG_BL_WIFI_PASSWORD="a\"b\\c%&d!"`) {
		t.Fatal(x)
	}
	s.SSID = "a\nCONFIG_BL_PAIR_CODE=x"
	if s.validate() == nil {
		t.Fatal("newline accepted")
	}
}
func TestFlashEmbedded(t *testing.T) {
	d := t.TempDir()
	if e := extractFirmware(d); e != nil {
		t.Fatal(e)
	}
	for _, p := range []string{"CMakeLists.txt", "sdkconfig.defaults", "main/main.cpp", "main/protocol.hpp", "main/Kconfig.projbuild", "main/idf_component.yml", "main/status_led.hpp", "main/status_led_driver.hpp"} {
		if b, e := os.ReadFile(filepath.Join(d, p)); e != nil || len(b) == 0 {
			t.Fatal(p, e)
		}
	}
}
func TestFlashDevice(t *testing.T) {
	if n := flashedDevice("x\nMAC: 12:34:56:ab:cd:ef\r\n"); n != "BatteryLab-ABCDEF" {
		t.Fatal(n)
	}
	if n := flashedDevice("MAC: 00:11:22:33:44:55\nMAC: 12:34:56:ab:cd:ef\n"); n != "" {
		t.Fatal(n)
	}
}
func TestFlashBatchGuard(t *testing.T) {
	if !strings.Contains(flashBatch, "set-target esp32s3") || strings.Contains(flashBatch, "erase_flash") || strings.Contains(flashBatch, "flash monitor") || strings.Count(flashBatch, "if errorlevel 1 exit /b 1") != 6 || !strings.Contains(flashBatch, "check-python-dependencies") || !strings.Contains(flashBatch, `"%BL_PYTHON%"`) {
		t.Fatal("unexpected command sequence")
	}
}

func TestFlashPythonEnv(t *testing.T) {
	root := t.TempDir()
	mk := func(name string, complete bool) string {
		p := filepath.Join(root, "python_env", name)
		if e := os.MkdirAll(filepath.Join(p, "Scripts"), 0700); e != nil {
			t.Fatal(e)
		}
		if complete {
			for _, n := range []string{"pyvenv.cfg", filepath.Join("Scripts", "python.exe")} {
				if e := os.WriteFile(filepath.Join(p, n), []byte("test"), 0600); e != nil {
					t.Fatal(e)
				}
			}
		}
		return p
	}
	missing := mk("idf5.5_py3.13_env", false)
	good := mk("idf5.5_py3.11_env", true)
	mk("idf5.4_py3.13_env", true)
	r, p := flashPythonEnv([]string{root}, missing)
	if r != root || p != good {
		t.Fatalf("got %q %q", r, p)
	}
	other := mk("idf5.5_py3.12_env", true)
	_, p = flashPythonEnv([]string{root}, good)
	if p != good {
		t.Fatal("inherited environment ignored")
	}
	_, p = flashPythonEnv([]string{root}, "")
	if p != other {
		t.Fatal(p)
	}
	if _, p = flashPythonEnv([]string{t.TempDir()}, ""); p != "" {
		t.Fatal(p)
	}
}

func TestFlashExplicitPortAndPreflight(t *testing.T) {
	pre := `--port "%BL_FLASH_PORT%" --baud 115200 --before default_reset --after hard_reset read_mac`
	write := `--port "%BL_FLASH_PORT%" --baud 115200 --before default_reset --after hard_reset write_flash "@flash_args"`
	a, b, c := strings.Index(flashBatch, pre), strings.Index(flashBatch, "set-target esp32s3"), strings.Index(flashBatch, write)
	if !(a >= 0 && a < b && b < c) {
		t.Fatal("wrong sequence")
	}
	if !strings.Contains(flashBatch[a:b], "if errorlevel 1 goto :port_error") || !strings.Contains(flashBatch[c:], "if errorlevel 1 exit /b 1") || !strings.Contains(flashBatch, `if not exist flash_args exit /b 1`) {
		t.Fatal("missing guard")
	}
	if strings.Contains(flashBatch, `-b 115200 flash`) || strings.Count(flashBatch, "write_flash") != 1 {
		t.Fatal("unexpected alternative flash")
	}
}

func TestFlashRGBGPIO(t *testing.T) {
	for _, tc := range []struct{ pin, expected int }{{0, 48}, {48, 48}, {38, 38}, {-1, -1}} {
		s := exampleFlash()
		s.RGBGPIO = tc.pin
		if e := s.validate(); e != nil {
			t.Fatal(e)
		}
		if !strings.Contains(flashDefaults(s), fmt.Sprintf("CONFIG_BL_RGB_GPIO=%d\n", tc.expected)) {
			t.Fatal(tc)
		}
	}
	s := exampleFlash()
	s.RGBGPIO = 19
	if s.validate() == nil {
		t.Fatal("USB pin accepted")
	}
}
func TestFlashLogDelta(t *testing.T) {
	for _, tc := range []struct {
		old, next, want string
		replace         bool
	}{
		{"", "start\r\n", "start\r\n", false},
		{"start\r\n", "start\r\nweiter ä\r\n", "weiter ä\r\n", false},
		{"start\r\nalt\r\n", "alt\r\nneu\r\n", "alt\r\nneu\r\n", true},
		{"gleich", "gleich", "", false},
		{"alt", "", "", true},
	} {
		got, r := flashLogDelta(tc.old, tc.next)
		if got != tc.want || r != tc.replace {
			t.Fatal(tc, got, r)
		}
	}
}

func TestWaveshareProfile(t *testing.T) {
	s := exampleFlash()
	s.Waveshare = true
	s.NetworkMode = 1
	s.SSID = ""
	s.Password = ""
	if e := s.validate(); e != nil {
		t.Fatal(e)
	}
	x := flashDefaults(s)
	for _, v := range []string{"CONFIG_BL_WAVESHARE=y", "CONFIG_BL_RGB_GPIO=38", "CONFIG_BL_RGB_ORDER_RGB=y", "CONFIG_BL_NETWORK_MODE=1", `CONFIG_BL_WIFI_SSID=""`} {
		if !strings.Contains(x, v) {
			t.Fatal(v, x)
		}
	}
	s.RGBGPIO = 48
	if s.validate() == nil {
		t.Fatal("wrong pin")
	}
	s.RGBGPIO = 38
	s.NetworkMode = 2
	if s.validate() == nil {
		t.Fatal("fallback without wifi credentials")
	}
	s.SSID = "test"
	s.Password = "password"
	if e := s.validate(); e != nil {
		t.Fatal(e)
	}
	s.RGBOrder = "GRB"
	if !strings.Contains(flashDefaults(s), "# CONFIG_BL_RGB_ORDER_RGB is not set") {
		t.Fatal("override")
	}
	s.Waveshare = false
	if s.validate() == nil {
		t.Fatal("DevKit Ethernet enabled")
	}
}
func TestDevKitDefaults(t *testing.T) {
	s := exampleFlash()
	x := flashDefaults(s)
	for _, v := range []string{"# CONFIG_BL_WAVESHARE is not set", "CONFIG_BL_NETWORK_MODE=0", "CONFIG_BL_RGB_GPIO=48", "# CONFIG_BL_RGB_ORDER_RGB is not set"} {
		if !strings.Contains(x, v) {
			t.Fatal(v, x)
		}
	}
}
