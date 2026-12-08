package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"
)

// Read-only status; never used to authorize a battery operation.
type espStatus struct {
	Name, Address, State, Link    string
	Uptime, Beat, Losses, Reopens int64
	Idle, Detailed                bool
	RSSI                          int
	HasRSSI                       bool
	Received                      time.Time
}

func parseESPStatus(s, nonce string, from net.IP) (espStatus, bool) {
	p := strings.Fields(s)
	if len(p) == 4 {
		d, ok := parseDiscovery(s, nonce, from)
		if !ok {
			return espStatus{}, false
		}
		return espStatus{Name: d.Name, Address: d.Address, State: d.State, Beat: -1, Received: time.Now()}, true
	}
	if !((len(p) == 10 && p[0] == "BLSTATUS1") || (len(p) == 11 && p[0] == "BLSTATUS2")) || p[1] != nonce {
		return espStatus{}, false
	}
	state := p[3]
	basic := state
	if state == "CONNECTED" || state == "SYNC" {
		basic = "BUSY"
	}
	d, ok := parseDiscovery("BLDEVICE1 "+nonce+" "+p[2]+" "+basic, nonce, from)
	if !ok {
		return espStatus{}, false
	}
	var nums [4]int64
	for i := range nums {
		v, e := strconv.ParseInt(p[4+i], 10, 64)
		if e != nil || v < 0 && !(i == 1 && v == -1) {
			return espStatus{}, false
		}
		nums[i] = v
	}
	if (p[8] != "LAN" && p[8] != "WLAN") || (p[9] != "0" && p[9] != "1") {
		return espStatus{}, false
	}
	v := espStatus{Name: d.Name, Address: d.Address, State: state, Link: p[8], Uptime: nums[0], Beat: nums[1], Losses: nums[2], Reopens: nums[3], Idle: p[9] == "1", Detailed: true, Received: time.Now()}
	if len(p) == 11 && p[10] != "NA" {
		n, e := strconv.Atoi(p[10])
		if e != nil || n < -127 || n >= 0 || v.Link != "WLAN" {
			return espStatus{}, false
		}
		v.RSSI, v.HasRSSI = n, true
	}
	return v, true
}
func queryESPStatus(d espDevice) (espStatus, error) {
	var r [12]byte
	if _, e := rand.Read(r[:]); e != nil {
		return espStatus{}, e
	}
	nonce := hex.EncodeToString(r[:])
	host, _, e := net.SplitHostPort(d.Address)
	if e != nil {
		return espStatus{}, e
	}
	ip := net.ParseIP(host).To4()
	if ip == nil {
		return espStatus{}, fmt.Errorf("invalid ESP address")
	}
	c, e := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4zero})
	if e != nil {
		return espStatus{}, e
	}
	defer c.Close()
	dest := &net.UDPAddr{IP: ip, Port: discoveryPort}
	for _, prefix := range []string{"BLSTATUS2 ", "BLSTATUS1 ", "BLDISCOVER1 "} {
		if _, e = c.WriteToUDP([]byte(prefix+nonce), dest); e != nil {
			return espStatus{}, e
		}
	}
	_ = c.SetReadDeadline(time.Now().Add(700 * time.Millisecond))
	var fallback espStatus
	for {
		var buf [512]byte
		n, a, e := c.ReadFromUDP(buf[:])
		if e != nil {
			break
		}
		if a.Port != discoveryPort || !a.IP.Equal(ip) {
			continue
		}
		v, ok := parseESPStatus(string(buf[:n]), nonce, a.IP)
		if !ok || (d.Name != "" && v.Name != d.Name) {
			continue
		}
		if strings.HasPrefix(string(buf[:n]), "BLSTATUS2 ") && v.Detailed {
			return v, nil
		}
		if v.Detailed || !fallback.Detailed {
			fallback = v
		}
	}
	if fallback.Name != "" {
		return fallback, nil
	}
	return espStatus{}, fmt.Errorf("ESP32 status timeout")
}
func (s espStatus) fresh(now time.Time) bool {
	return !s.Received.IsZero() && now.Sub(s.Received) <= 5*time.Second
}
func (s espStatus) shortText(connected bool, now time.Time) string {
	if !s.fresh(now) {
		return "ESP32 · OFFLINE / WAIT"
	}
	state := s.State
	if !connected && (state == "CONNECTED" || state == "SYNC") {
		state = "BUSY"
	}
	if !s.Detailed {
		return "ESP32 · " + state + " | " + tr("Firmware ohne Detaildiagnose")
	}
	beat := "—"
	if s.Beat >= 0 {
		beat = fmt.Sprintf("%.1fs", float64(s.Beat)/1000)
	}
	return fmt.Sprintf("ESP32 %s · %s | HB %s | Up %dh%02dm | %s %d | USB %d", state, s.Link, beat, s.Uptime/3600, (s.Uptime%3600)/60, tr("Abbr."), s.Losses, s.Reopens)
}
