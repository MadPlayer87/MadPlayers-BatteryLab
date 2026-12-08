package main

import (
	"fmt"
	"time"
)

type webApproval struct {
	Plan  Plan
	Mode  string
	Until time.Time
	Clear bool
}
type webState struct {
	Control, Armed    bool
	Plan              Plan
	Mode              string
	Until             time.Time
	CanStop, CanClear bool
}

func (c *Controller) setWebControl(on bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.webControl = on
	c.webArm = nil
}
func (c *Controller) armWeb(p Plan, mode string) error { return c.armWebClear(p, mode, false) }
func (c *Controller) armWebClear(p Plan, mode string, clear bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.webControl {
		return fmt.Errorf("Web-Steuerung deaktiviert")
	}
	if mode != "cycle" && mode != "charge" && mode != "discharge" {
		return fmt.Errorf("Ungültiger Modus")
	}
	if !c.webReadyLocked() || c.remoteMode == 2 {
		return fmt.Errorf("Frische Stillstandsdaten und steuerbare Verbindung erforderlich")
	}
	if err := p.validate(c.last.Product); err != nil {
		return err
	}
	if c.last.V < p.DischargeV-.05 || c.last.V > p.ChargeV+.05 {
		return fmt.Errorf("Startspannung außerhalb der Grenzen")
	}
	c.webArm = &webApproval{p, mode, time.Now().Add(15 * time.Minute), clear}
	return nil
}
func (c *Controller) webReadyLocked() bool {
	return c.p != nil && !c.e.Running && !c.resetPending && !c.stopUnconfirmed && c.last != nil && idleSample(*c.last) && time.Since(c.last.At) >= 0 && time.Since(c.last.At) <= 5*time.Second
}
func (c *Controller) webStatus() webState {
	c.mu.Lock()
	defer c.mu.Unlock()
	v := webState{Control: c.webControl, CanStop: c.webControl && c.p != nil, CanClear: c.webControl && c.webReadyLocked()}
	if a := c.webArm; a != nil && time.Now().Before(a.Until) && c.webReadyLocked() && c.webControl {
		v.Armed = true
		v.Plan = a.Plan
		v.Mode = a.Mode
		v.Until = a.Until
	}
	return v
}
func (c *Controller) webAction(action string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.webControl {
		return fmt.Errorf("Web-Steuerung deaktiviert")
	}
	switch action {
	case "stop":
		return c.stopLocked()
	case "clear":
		return c.resetLocked()
	case "start":
		a := c.webArm
		c.webArm = nil
		if a == nil || !time.Now().Before(a.Until) || !c.webReadyLocked() {
			return fmt.Errorf("Keine gültige lokale Startfreigabe")
		}
		return c.startWithClearLocked(a.Plan, a.Mode, a.Clear)
	default:
		return fmt.Errorf("Unbekannte Aktion")
	}
}
func (c *Controller) disarmWeb() { c.mu.Lock(); defer c.mu.Unlock(); c.webArm = nil }
