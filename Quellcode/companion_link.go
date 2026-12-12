package main

import (
	"fmt"
	"time"
)

// Only a previously authenticated PC-selected ESP32 may be connected remotely.
// A phone cannot supply IP addresses, ports, credentials or raw commands.
func (c *Controller) restoreCompanionTarget(address, code string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if a, err := normalizeESPAddress(address); err == nil && validPairCode(code) && c.p == nil {
		c.companionAddress, c.companionCode = a, code
		c.connectionEpoch++
	}
}
func (c *Controller) companionCanConnectLocked() bool {
	return c.p == nil && !c.e.Running && !c.resetPending && !c.maintenance && !time.Now().Before(c.reconnectAfter) && c.companionAddress != "" && validPairCode(c.companionCode)
}
func (c *Controller) companionCanDisconnectLocked() bool {
	return c.p != nil && c.remoteMode == 1 && c.companionAddress != "" && c.companionAddress == c.name && !c.e.Running && !c.resetPending && !c.stopUnconfirmed && !c.maintenance && (c.last == nil || c.webReadyLocked())
}
func (c *Controller) companionLinkLocked(action string) error {
	switch action {
	case "connect":
		if !c.companionCanConnectLocked() {
			return fmt.Errorf("ESP32-Verbindung nicht verfügbar; PC prüfen / ESP32 connection unavailable; check PC")
		}
		return c.connectLocked(c.companionAddress, 1, c.companionCode)
	case "disconnect":
		if !c.companionCanDisconnectLocked() {
			return fmt.Errorf("Zuerst STOPP und Stillstand bestätigen / Stop first and verify idle")
		}
		c.disconnectLocked()
		return nil
	}
	return fmt.Errorf("Invalid link action")
}

// Reserve the disconnected controller before launching a firmware flash.
// Shared lock closes the race with a simultaneous authenticated app connect.
func (c *Controller) beginMaintenance() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.p != nil || c.e.Running || c.resetPending || c.maintenance {
		return false
	}
	c.maintenance = true
	c.connectionEpoch++
	c.companionAddress, c.companionCode = "", ""
	return true
}
func (c *Controller) endMaintenance() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.maintenance = false
	c.connectionEpoch++
}
