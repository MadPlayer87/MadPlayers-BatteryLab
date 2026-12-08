package main

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
)

// Only addresses of the authenticated ESP32 service are accepted. No DNS,
// arbitrary service ports, or automatic fallback to legacy TCP.
func normalizeESPAddress(s string) (string, error) {
	s = strings.TrimSpace(s)
	if strings.Contains(s, ":") {
		h, p, e := net.SplitHostPort(s)
		if e != nil || p != espTCPPort {
			return "", fmt.Errorf("ESP32: IPv4-Adresse mit optionalem Port 5000 eingeben")
		}
		s = h
	}
	ip := net.ParseIP(s).To4()
	if ip == nil || ip.IsUnspecified() || ip.IsLoopback() || ip.IsMulticast() || ip.Equal(net.IPv4bcast) || ip[0] == 0 || ip[0] >= 224 {
		return "", fmt.Errorf("ESP32: gültige IPv4-Adresse eingeben")
	}
	return net.JoinHostPort(ip.String(), espTCPPort), nil
}
func lastESPPath() string { return filepath.Join(dataDir(), "last-esp32.json") }
func loadLastESP() espDevice {
	b, e := os.ReadFile(lastESPPath())
	if e != nil {
		return espDevice{}
	}
	var d espDevice
	if json.Unmarshal(b, &d) != nil {
		return espDevice{}
	}
	a, e := normalizeESPAddress(d.Address)
	if e != nil || d.Name != "" && !validESPName(d.Name) {
		return espDevice{}
	}
	d.Address = a
	d.State = "UNVERIFIED"
	return d
}
func saveLastESP(d espDevice) error {
	a, e := normalizeESPAddress(d.Address)
	if e != nil {
		return e
	}
	if d.Name != "" && !validESPName(d.Name) {
		return fmt.Errorf("Ungültiger ESP32-Name")
	}
	d.Address = a
	d.State = "UNVERIFIED"
	b, e := json.Marshal(d)
	if e != nil {
		return e
	}
	if e = os.MkdirAll(dataDir(), 0700); e != nil {
		return e
	}
	return os.WriteFile(lastESPPath(), b, 0600)
}
func espCodeKey(d espDevice) string {
	if validESPName(d.Name) {
		return d.Name
	}
	a, e := normalizeESPAddress(d.Address)
	if e != nil {
		return ""
	}
	return "IP-" + strings.TrimSuffix(a, ":5000")
}
func mergeLastESP(devices []espDevice, last espDevice) []espDevice {
	if last.Address == "" {
		return devices
	}
	for _, d := range devices {
		if d.Address == last.Address || last.Name != "" && d.Name == last.Name {
			return devices
		}
	}
	last.State = "UNVERIFIED"
	return append(devices, last)
}
func sameESP(a, b espDevice) bool {
	return a.Address == b.Address && (a.Name == "" || b.Name == "" || a.Name == b.Name)
}
func espStatusMatches(s espStatus, d espDevice) bool {
	return s.Address == d.Address && (d.Name == "" || s.Name == d.Name)
}

// A name is a discovery hint, never a substitute for HMAC authentication.
func restartCandidate(devices []espDevice, target espDevice) (espDevice, bool) {
	if !validESPName(target.Name) {
		return espDevice{}, false
	}
	var match espDevice
	for _, d := range devices {
		if d.Name != target.Name {
			continue
		}
		if match.Address != "" && match.Address != d.Address {
			return espDevice{}, false
		}
		match = d
	}
	return match, match.Address != ""
}
