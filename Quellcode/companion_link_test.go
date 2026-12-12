package main

import (
	"strings"
	"testing"
	"time"
)

func TestCompanionLinkGrantPersistsAndRevokes(t *testing.T) {
	testDir(t)
	c := testResetController()
	c.name, c.remoteMode = "192.168.1.50:5000", 1
	c.companionAddress, c.companionCode = c.name, strings.Repeat("12", 32)
	c.add(zeroSample())
	s := &companionSession{control: true}
	snapshot := func() companionSnapshot { v := companionSnapshot{}; s.snapshot(c, &v); return v }
	act := func(action, token string) error {
		return s.action(c, companionCommand{Action: action, Token: token, Confirm: true})
	}
	v := snapshot()
	if !v.Control || !v.CanDisconnect || v.CanConnect {
		t.Fatal(v)
	}
	old := v.Token
	c.e.Running = true
	if act("disconnect", old) == nil {
		t.Fatal("disconnect during test")
	}
	c.e.Running = false
	v = snapshot()
	if err := act("disconnect", v.Token); err != nil {
		t.Fatal(err)
	}
	v = snapshot()
	if !v.Control || !v.CanConnect || v.CanStart || v.CanDisconnect || v.Token == old {
		t.Fatal("disconnected", v)
	}
	if act("disconnect", old) == nil {
		t.Fatal("old ticket accepted")
	}
	// Model a new local authenticated connection; its own protocol handshake is tested separately.
	c.p = &resetPort{}
	c.connectionEpoch++
	c.last = nil
	if act("connect", v.Token) == nil {
		t.Fatal("stale disconnected ticket accepted")
	}
	v = snapshot()
	if !v.Control || v.CanStart || v.CanConnect {
		t.Fatal("new connection", v)
	}
	c.add(zeroSample())
	v = snapshot()
	if !v.CanStart || !v.CanDisconnect {
		t.Fatal(v)
	}
	s.setControl(false)
	if act("disconnect", v.Token) == nil {
		t.Fatal("revoked command accepted")
	}
	v = snapshot()
	if v.Control || v.Token != "" {
		t.Fatal("revoked", v)
	}
	s.setControl(true)
	if v = snapshot(); !v.Control || !v.CanDisconnect {
		t.Fatal(v)
	}
}

func TestCompanionTargetAndMaintenance(t *testing.T) {
	c := &Controller{}
	s := &companionSession{control: true}
	snapshot := func() companionSnapshot { v := companionSnapshot{}; s.snapshot(c, &v); return v }
	code := strings.Repeat("12", 32)
	c.restoreCompanionTarget("8.8.8.8:443", code)
	if v := snapshot(); !v.Control || v.CanConnect {
		t.Fatal("invalid target", v)
	}
	c.restoreCompanionTarget("192.168.1.50", code)
	v := snapshot()
	if !v.CanConnect || !v.ESPConfigured {
		t.Fatal(v)
	}
	c.reconnectAfter = time.Now().Add(time.Minute)
	if snapshot().CanConnect {
		t.Fatal("restart cooldown ignored")
	}
	c.reconnectAfter = time.Time{}
	if !c.beginMaintenance() {
		t.Fatal("maintenance reservation failed")
	}
	if v := snapshot(); v.CanConnect || !v.Control {
		t.Fatal("maintenance", v)
	}
	if err := s.action(c, companionCommand{Action: "connect", Token: v.Token, Confirm: true}); err == nil {
		t.Fatal("connect during flash")
	}
	c.endMaintenance()
	if snapshot().CanConnect {
		t.Fatal("old pairing retained after flash")
	}
}
