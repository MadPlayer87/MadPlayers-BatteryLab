package main

import (
	"testing"
	"time"
)

func TestStartClearModes(t *testing.T) {
	for _, mode := range []string{"cycle", "charge", "discharge"} {
		t.Run(mode, func(t *testing.T) {
			testDir(t)
			c := testResetController()
			c.add(rsample(0, 0))
			p := Plan{50, 3.65, 5, 50, 2.5, 1, 48, 1}
			if err := c.startWithClear(p, mode, true); err != nil {
				t.Fatal(err)
			}
			port := c.p.(*resetPort)
			if len(port.sent) != 1 || port.sent[0][1] != 8 || c.e.Running {
				t.Fatal("CLEAR must precede start")
			}
			c.add(rsample(0, 0))
			c.add(zeroSample())
			if len(port.sent) != 1 || c.e.Running {
				t.Fatal("premature start")
			}
			c.add(zeroSample())
			if len(port.sent) != 2 || !c.e.Running || c.resetPending || c.clearStart != nil {
				t.Fatal("confirmed clear did not start", c.note)
			}
			want := byte(0x21)
			if mode == "discharge" {
				want = 1
			}
			if port.sent[1][1] != want {
				t.Fatal(port.sent)
			}
			c.closeLog()
		})
	}
}
func TestStartClearCancelled(t *testing.T) {
	for _, kind := range []string{"timeout", "stop", "active", "wrong-model", "disconnect"} {
		t.Run(kind, func(t *testing.T) {
			testDir(t)
			c := testResetController()
			c.add(rsample(0, 0))
			p := Plan{50, 3.65, 5, 50, 2.5, 1, 48, 1}
			if err := c.startWithClear(p, "cycle", true); err != nil {
				t.Fatal(err)
			}
			port := c.p.(*resetPort)
			switch kind {
			case "timeout":
				c.resetTimeout(c.resetAt.Add(11 * time.Second))
			case "stop":
				_ = c.stop()
			case "active":
				c.add(rsample(10, 50))
			case "wrong-model":
				s := zeroSample()
				s.Product = 9
				c.add(s)
			case "disconnect":
				c.disconnect()
			}
			c.add(zeroSample())
			c.add(zeroSample())
			if c.e.Running || c.clearStart != nil || c.resetPending {
				t.Fatal("cancelled start ran", kind)
			}
			for _, cmd := range port.sent {
				if cmd[1] == 1 || cmd[1] == 0x21 {
					t.Fatal("unexpected start command", kind)
				}
			}
		})
	}
}
func TestStartWithoutClear(t *testing.T) {
	testDir(t)
	c := testResetController()
	c.add(rsample(0, 0))
	p := Plan{50, 3.65, 5, 50, 2.5, 1, 48, 1}
	if err := c.startWithClear(p, "charge", false); err != nil {
		t.Fatal(err)
	}
	if len(c.p.(*resetPort).sent) != 1 || c.p.(*resetPort).sent[0][1] != 0x21 || !c.e.Running {
		t.Fatal("unexpected clear")
	}
	c.closeLog()
}
func TestSkipRestChecksPhase(t *testing.T) {
	c := testResetController()
	p := Plan{50, 3.65, 5, 50, 2.5, 5, 48, 1}
	s := zeroSample()
	c.last = &s
	c.e = Engine{Running: true, State: "Ruhepause", Index: 1, StageAt: time.Now(), Plan: p, Phases: makePhases(p, "cycle"), Product: s.Product, Latest: &s}
	stage := c.e.StageAt
	if c.skipRest(0, stage) == nil {
		t.Fatal("wrong phase")
	}
	if c.skipRest(1, stage.Add(-time.Second)) == nil {
		t.Fatal("old pause")
	}
	if err := c.skipRest(1, stage); err != nil {
		t.Fatal(err)
	}
	if c.e.State != "Startbestätigung" || len(c.p.(*resetPort).sent) != 1 || c.p.(*resetPort).sent[0][1] != 1 {
		t.Fatal(c.e.State)
	}
}
func TestWebStartWithClear(t *testing.T) {
	testDir(t)
	c := testResetController()
	c.add(rsample(0, 0))
	p := Plan{50, 3.65, 5, 50, 2.5, 1, 48, 1}
	c.setWebControl(true)
	if err := c.armWebClear(p, "discharge", true); err != nil {
		t.Fatal(err)
	}
	if err := c.webAction("start"); err != nil {
		t.Fatal(err)
	}
	if len(c.p.(*resetPort).sent) != 1 || c.p.(*resetPort).sent[0][1] != 8 || c.e.Running {
		t.Fatal("not deferred")
	}
	c.add(zeroSample())
	c.add(zeroSample())
	if !c.e.Running {
		t.Fatal(c.note)
	}
	c.closeLog()
}
