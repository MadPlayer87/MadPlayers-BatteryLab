package main

import (
	"math"
	"testing"
	"time"
)

func TestIdleConnectionIgnoresCumulativeDeviceCounters(t *testing.T) {
	c := testResetController()
	s := rsample(0, 0)
	s.Ah = 192.230
	s.Wh = 14.640
	c.add(s)
	v := c.view(true)
	if v.Ah != 0 || v.Wh != 0 || v.Last.Ah != 192.230 || v.Points[0].Ah != 0 {
		t.Fatal(v)
	}
}
func TestMonitorResetsAtEveryOperation(t *testing.T) {
	c := testResetController()
	a := rsample(11, 50)
	a.At = time.Now().Add(-6 * time.Second)
	c.add(a)
	a.At = a.At.Add(2 * time.Second)
	a.Mode = 12 // CC to CV is still the same charge phase.
	c.add(a)
	if math.Abs(c.view(false).Ah-50.0/1800) > 1e-9 {
		t.Fatal("charge")
	}
	a.Mode = 0
	a.A = 0
	a.At = a.At.Add(time.Second)
	c.add(a)
	a.Mode = 10
	a.A = 50
	a.At = a.At.Add(time.Second)
	c.add(a)
	if v := c.view(true); v.Ah != 0 || v.Wh != 0 || v.Points[len(v.Points)-1].Ah != 0 {
		t.Fatal(v)
	}
	a.At = a.At.Add(time.Second)
	c.add(a)
	if math.Abs(c.view(false).Ah-50.0/3600) > 1e-9 {
		t.Fatal("discharge")
	}
	a.Mode = 11
	a.At = a.At.Add(time.Second)
	c.add(a)
	if c.view(false).Ah != 0 {
		t.Fatal("recharge")
	}
}
func TestRestDisplayDoesNotDestroyPhaseResult(t *testing.T) {
	c := testResetController()
	c.e = Engine{Running: true, Started: time.Now(), State: "Ruhepause", Ah: 96.114, Wh: 302.678, Results: []Result{{Ah: 96.114, Wh: 302.678}}}
	v := c.view(false)
	if v.Ah != 0 || v.Wh != 0 || v.Results[0].Ah != 96.114 || c.e.Ah != 96.114 {
		t.Fatal(v)
	}
}
