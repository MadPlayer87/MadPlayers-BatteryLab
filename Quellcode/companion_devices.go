package main

import (
	"fmt"
	"net"
	"time"
)

// Devices are enumerated by the PC, not the phone. Restrict remote TCP choices
// to the dedicated private IPv4 service; never accept arbitrary ports or DNS.
func companionEndpoint(address string) (string, error) {
	a, e := normalizeESPAddress(address)
	if e != nil {
		return "", e
	}
	h, _, _ := net.SplitHostPort(a)
	if !net.ParseIP(h).IsPrivate() {
		return "", fmt.Errorf("Private IPv4 required")
	}
	return a, nil
}
func (c *Controller) companionCanSelectLocked() bool {
	return c.p == nil && !c.e.Running && !c.demo && !c.resetPending && !c.stopUnconfirmed && !c.maintenance && !time.Now().Before(c.reconnectAfter)
}
func (c *Controller) companionSelectLocked(q companionCommand) (err error) {
	defer func() {
		if err == nil {
			c.companionSelectionEpoch = c.connectionEpoch
			c.companionSelectionMode = q.Mode
		}
	}()
	if !c.companionCanSelectLocked() {
		return fmt.Errorf("Device selection unavailable")
	}
	switch q.Mode {
	case "usb":
		for _, p := range ports() {
			if q.Address == p {
				return c.connectLocked(p, 0, "")
			}
		}
		return fmt.Errorf("USB port not found")
	case "esp", "manual":
		a, e := companionEndpoint(q.Address)
		if e != nil {
			return e
		}
		if q.Code != "" {
			return fmt.Errorf("ESP32 credentials must be configured on PC")
		}
		code := c.companionPCCodeLocked(a, time.Now())
		if !validPairCode(code) {
			return fmt.Errorf("ESP32 am PC einrichten und Code speichern / Configure ESP32 and save code on PC")
		}
		return c.connectLocked(a, 1, code)
	case "monitor", "watchdog":
		a, e := companionEndpoint(q.Address)
		if e != nil {
			return e
		}
		// Legacy TCP is not authenticated. Only allow the existing monitor/STOP
		// operations remotely (including for a legacy watchdog connection).
		mode := 2
		if q.Mode == "watchdog" {
			mode = 1
		}
		return c.connectLocked(a, mode, "")
	default:
		return fmt.Errorf("Invalid device mode")
	}
}
func (c *Controller) companionTestControlLocked() bool {
	if c.remoteMode == 2 {
		return false
	}
	if p, ok := c.p.(*tcpPort); ok && !p.authenticated {
		return false
	}
	return true
}
func (c *Controller) companionConnectionLocked(out *companionSnapshot) {
	out.CanSelect = false
	out.TargetAddress = c.companionAddress
	out.ConnectionAddress = ""
	if c.p != nil {
		out.ConnectionAddress = c.name
		switch c.remoteMode {
		case 0:
			out.ConnectionKind = "USB / COM"
		case 2:
			out.ConnectionKind = "TCP Monitor"
		case 1:
			out.ConnectionKind = "TCP Watchdog"
			if p, ok := c.p.(*tcpPort); ok && p.authenticated {
				out.ConnectionKind = "ESP32"
			} else if c.companionAddress == c.name && validPairCode(c.companionCode) {
				out.ConnectionKind = "ESP32"
			}
		}
	}
}

// Caller holds both session and controller locks. UDP never blocks either lock.
func (s *companionSession) companionStatusLocked(c *Controller, out *companionSnapshot, lang string) {
	now := time.Now()
	if out.ConnectionKind != "ESP32" || out.ConnectionAddress == "" {
		s.esp = espStatus{}
		return
	}
	target := espDevice{Address: out.ConnectionAddress}
	epoch := c.connectionEpoch
	if s.espEpoch != epoch {
		s.esp = espStatus{}
		s.espEpoch = epoch
		s.espNext = time.Time{}
	}
	if s.esp.fresh(now) && espStatusMatches(s.esp, target) {
		v := s.esp
		out.ESPStatus = &v
		out.ESPDiagnostics = v.diagnosticsText(now, lang)
		out.ESPFirmware = v.firmwareText(now, lang)
		out.DeviceName = v.Name
	}
	if !s.espBusy && !now.Before(s.espNext) {
		s.espBusy = true
		s.espNext = now.Add(2 * time.Second)
		go func() {
			v, e := queryESPStatus(target)
			s.mu.Lock()
			defer s.mu.Unlock()
			s.espBusy = false
			if !s.closed && s.espEpoch == epoch && e == nil && espStatusMatches(v, target) {
				s.esp = v
			}
		}()
	}
}

// Only PC-held credentials may be used. The discovery name is a hint; the
// TCP connection still must pass the bridge's HMAC authentication.
type companionDevice struct {
	espDevice
	Configured bool
}

func (c *Controller) companionPCCodeLocked(address string, now time.Time) string {
	if a, err := companionEndpoint(address); err != nil || a != address {
		return ""
	}
	if address == c.companionAddress && validPairCode(c.companionCode) {
		return c.companionCode
	}
	if !c.companionDiscoveredAt.IsZero() && now.Sub(c.companionDiscoveredAt) >= 0 && now.Sub(c.companionDiscoveredAt) <= time.Minute {
		for _, d := range c.companionDiscovered {
			if d.Address == address {
				if code := companionSavedCode(d); validPairCode(code) {
					return code
				}
			}
		}
	}
	return companionSavedCode(espDevice{Address: address})
}
func (c *Controller) companionScanLocked(devices []espDevice, now time.Time) []companionDevice {
	c.companionDiscovered = nil
	c.companionDiscoveredAt = now
	for _, d := range devices {
		if a, e := companionEndpoint(d.Address); e == nil && validESPName(d.Name) {
			d.Address = a
			c.companionDiscovered = append(c.companionDiscovered, d)
		}
	}
	ds := mergeLastESP(append([]espDevice(nil), c.companionDiscovered...), espDevice{Address: c.companionAddress})
	if last := loadLastESP(); last.Address != "" {
		ds = mergeLastESP(ds, last)
	}
	out := make([]companionDevice, 0, len(ds))
	for _, d := range ds {
		if _, e := companionEndpoint(d.Address); e == nil {
			out = append(out, companionDevice{d, validPairCode(c.companionPCCodeLocked(d.Address, now))})
		}
	}
	return out
}
