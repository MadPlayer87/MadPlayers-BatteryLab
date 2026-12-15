package main

import (
	"errors"
	"fmt"
	"net"
	"strings"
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
		return companionFailure("DEVICE_UNAVAILABLE")
	}
	switch q.Mode {
	case "usb":
		for _, p := range ports() {
			if q.Address == p {
				return c.companionConnectDeviceLocked(p, 0, "")
			}
		}
		return companionFailure("USB_NOT_FOUND")
	case "esp", "manual":
		a, e := companionEndpoint(q.Address)
		if e != nil {
			return companionFailure("INVALID_ENDPOINT")
		}
		if q.Code != "" {
			return companionFailure("PC_CODE_REQUIRED")
		}
		code := c.companionPCCodeLocked(a, time.Now())
		if !validPairCode(code) {
			return companionFailure("PC_CODE_REQUIRED")
		}
		return c.companionConnectDeviceLocked(a, 1, code)
	case "monitor", "watchdog":
		a, e := companionEndpoint(q.Address)
		if e != nil {
			return companionFailure("INVALID_ENDPOINT")
		}
		// Legacy TCP is not authenticated. Only allow the existing monitor/STOP
		// operations remotely (including for a legacy watchdog connection).
		mode := 2
		if q.Mode == "watchdog" {
			mode = 1
		}
		return c.companionConnectDeviceLocked(a, mode, "")
	default:
		return companionFailure("INVALID_ENDPOINT")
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
	out.TargetAddress = c.companionScanAddressLocked()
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
	if address == c.companionLocalTarget.Address && validPairCode(c.companionLocalCode) {
		return c.companionLocalCode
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
	// Merge named PC/remembered selections before the address-only fallback.
	// Never replace a live discovery result with cached metadata.
	ds := append([]espDevice(nil), c.companionDiscovered...)
	last := loadLastESP()
	local := c.companionLocalTarget
	if local.Name == "" && local.Address == last.Address {
		local.Name = last.Name
	}
	ds = mergeLastESP(ds, local)
	ds = mergeLastESP(ds, last)
	ds = mergeLastESP(ds, espDevice{Address: c.companionAddress})
	out := make([]companionDevice, 0, len(ds))
	for _, d := range ds {
		if _, e := companionEndpoint(d.Address); e == nil {
			out = append(out, companionDevice{d, validPairCode(c.companionPCCodeLocked(d.Address, now))})
		}
	}
	return out
}

// A local selection is copied from the Windows UI thread, not from the phone.
// This also supports a valid code entered on the PC but not persisted to DPAPI.
func (c *Controller) setCompanionLocalSelection(d espDevice, code string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	a, err := companionEndpoint(d.Address)
	if c.maintenance || err != nil {
		c.companionLocalTarget, c.companionLocalCode = espDevice{}, ""
		return
	}
	d.Address = a
	if !validESPName(d.Name) {
		d.Name = ""
	}
	if !validPairCode(code) {
		code = ""
	}
	c.companionLocalTarget, c.companionLocalCode = d, code
}

// The PC's current selection is also used for unicast discovery, like Windows.
func (c *Controller) companionScanAddressLocked() string {
	for _, a := range []string{c.companionLocalTarget.Address, c.companionAddress} {
		if normalized, err := companionEndpoint(a); err == nil {
			return normalized
		}
	}
	if a, err := companionEndpoint(loadLastESP().Address); err == nil {
		return a
	}
	return ""
}

func scanCompanionESP(direct string) discoveryReport {
	r := scanESP(direct)
	if direct == "" {
		return r
	}
	for _, d := range r.Devices {
		if d.Address == direct {
			return r
		}
	}
	// A direct status probe uses the OS routing table, independently of broadcast
	// routes. The response is informational only; TCP still requires HMAC.
	if v, err := queryESPStatus(espDevice{Address: direct}); err == nil {
		state := v.State
		if state == "CONNECTED" || state == "SYNC" {
			state = "BUSY"
		}
		r.Devices = append(r.Devices, espDevice{Name: v.Name, Address: v.Address, State: state})
		r.Sent = true
	}
	return r
}

// Only these deliberately limited failure identifiers can be sent to a phone.
// Do not expose raw network/OS errors, device secrets or filesystem paths.
type companionFailure string

func (e companionFailure) Error() string { return string(e) }
func companionFailureCode(err error) string {
	var e companionFailure
	if errors.As(err, &e) {
		return string(e)
	}
	return "COMMAND_REJECTED"
}
func companionTransportFailure(err error, mode int, authenticated bool) companionFailure {
	if mode == 0 {
		return "USB_OPEN_FAILED"
	}
	var op *net.OpError
	if errors.As(err, &op) && op.Op == "dial" {
		return "TCP_UNREACHABLE"
	}
	switch {
	case authenticated && strings.Contains(err.Error(), "Gegenstelle nicht authentifiziert"):
		return "ESP_AUTH_FAILED"
	case authenticated && strings.Contains(err.Error(), "Authentifizierung nicht erkannt"):
		return "ESP_NOT_READY"
	case strings.Contains(err.Error(), "kein gültiger Handshake"):
		return "BRIDGE_HANDSHAKE_FAILED"
	default:
		return "CONNECT_FAILED"
	}
}

// Only poll read-only readiness while a bridge is recovering. If UDP is
// unavailable, proceed with exactly one authenticated TCP attempt, as on PC.
// This does not auto-retry a command or bypass the firmware's idle gate.
func companionWaitReady(address string, query func(espDevice) (espStatus, error), pause func(time.Duration)) error {
	for i := 0; i < 3; i++ {
		status, err := query(espDevice{Address: address})
		if err != nil {
			if i == 0 {
				return nil
			}
			return companionFailure("ESP_NOT_READY")
		}
		switch status.State {
		case "READY", "UNVERIFIED":
			return nil
		case "USB-WAIT":
			return companionFailure("ESP_USB_WAIT")
		case "BUSY", "CONNECTED", "RECOVERING", "SYNC":
			if i < 2 {
				pause(350 * time.Millisecond)
				continue
			}
			return companionFailure("ESP_NOT_READY")
		default:
			return companionFailure("ESP_NOT_READY")
		}
	}
	return companionFailure("ESP_NOT_READY")
}
func (c *Controller) companionConnectDeviceLocked(address string, mode int, code string) error {
	if mode == 1 && validPairCode(code) {
		if err := companionWaitReady(address, queryESPStatus, time.Sleep); err != nil {
			c.note = "App-Verbindung abgelehnt / App connection rejected: " + companionFailureCode(err)
			return err
		}
	}
	if err := c.connectLocked(address, mode, code); err != nil {
		reason := companionTransportFailure(err, mode, validPairCode(code))
		c.note = "App-Verbindung abgelehnt / App connection rejected: " + string(reason)
		return reason
	}
	return nil
}
