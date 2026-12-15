package main

import (
	"fmt"
	"time"
)

// Legacy compatibility: connect with no explicit device selection uses the previous authenticated ESP32.
func (c *Controller) restoreCompanionTarget(address, code string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if a, err := companionEndpoint(address); err == nil && validPairCode(code) && c.p == nil {
		c.companionAddress, c.companionCode = a, code
		c.connectionEpoch++
	}
}
func (c *Controller) companionCanConnectLocked() bool {
	return c.companionCanSelectLocked() && c.companionAddress != "" && validPairCode(c.companionPCCodeLocked(c.companionAddress, time.Now()))
}
func (c *Controller) companionCanDisconnectLocked() bool {
	return c.p != nil && !c.demo && !c.e.Running && !c.resetPending && !c.stopUnconfirmed && !c.maintenance && (c.last == nil || c.webReadyLocked())
}
func (c *Controller) companionLinkLocked(action string) error {
	switch action {
	case "connect":
		if !c.companionCanConnectLocked() {
			return companionFailure("DEVICE_UNAVAILABLE")
		}
		return c.companionConnectDeviceLocked(c.companionAddress, 1, c.companionPCCodeLocked(c.companionAddress, time.Now()))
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
	c.companionLocalTarget, c.companionLocalCode = espDevice{}, ""
	c.companionDiscovered = nil
	c.companionDiscoveredAt = time.Time{}
	return true
}
func (c *Controller) endMaintenance() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.maintenance = false
	c.connectionEpoch++
}
