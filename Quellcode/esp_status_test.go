package main

import (
	"net"
	"strings"
	"testing"
	"time"
)

func TestESPStatusDetails(t *testing.T) {
	ip := net.ParseIP("192.168.1.4")
	s, ok := parseESPStatus("BLSTATUS1 abc BatteryLab-123456 CONNECTED 1234 300 2 3 LAN 1", "abc", ip)
	if !ok || s.Beat != 300 || s.Uptime != 1234 || s.Losses != 2 || s.Reopens != 3 || !s.Idle || !s.Detailed {
		t.Fatal(s, ok)
	}
	if !strings.Contains(s.shortText(false, time.Now()), "BUSY") {
		t.Fatal("other client")
	}
	if s.fresh(s.Received.Add(6 * time.Second)) {
		t.Fatal("stale")
	}
}
func TestESPStatusReject(t *testing.T) {
	for _, s := range []string{"BLSTATUS1 bad BatteryLab-123456 READY 1 -1 0 0 LAN 1", "BLSTATUS1 abc BatteryLab-123456 READY -1 -1 0 0 LAN 1", "BLSTATUS1 abc BatteryLab-123456 READY 1 -2 0 0 LAN 1", "BLSTATUS1 abc BatteryLab-123456 READY 1 -1 0 0 LAN 2", "BLSTATUS1 abc Bad READY 1 -1 0 0 LAN 1"} {
		if _, ok := parseESPStatus(s, "abc", net.ParseIP("192.168.1.4")); ok {
			t.Fatal(s)
		}
	}
}
func TestESPStatusLegacy(t *testing.T) {
	s, ok := parseESPStatus("BLDEVICE1 abc BatteryLab-123456 USB-WAIT", "abc", net.ParseIP("192.168.1.4"))
	if !ok || s.Detailed || s.State != "USB-WAIT" {
		t.Fatal(s, ok)
	}
}
func TestESPRestartWithoutConnection(t *testing.T) {
	var c Controller
	if c.restartESP() == nil {
		t.Fatal("unsafe restart")
	}
}

func TestESPStatusRSSI(t *testing.T) {
	ip := net.ParseIP("192.168.1.4")
	s, ok := parseESPStatus("BLSTATUS2 abc BatteryLab-123456 READY 1 -1 0 0 WLAN 1 -62", "abc", ip)
	if !ok || !s.HasRSSI || s.RSSI != -62 || wifiBars(s.RSSI) != 3 {
		t.Fatal(s, ok)
	}
	for _, link := range []string{"LAN", "WLAN"} {
		s, ok = parseESPStatus("BLSTATUS2 abc BatteryLab-123456 READY 1 -1 0 0 "+link+" 1 NA", "abc", ip)
		if !ok || s.HasRSSI {
			t.Fatal(s, ok)
		}
	}
	for _, raw := range []string{"LAN 1 -62", "WLAN 1 0", "WLAN 1 -128", "WLAN 1 bogus", "WLAN 1"} {
		if _, ok = parseESPStatus("BLSTATUS2 abc BatteryLab-123456 READY 1 -1 0 0 "+raw, "abc", ip); ok {
			t.Fatal(raw)
		}
	}
}
