package main

import (
	"testing"
	"time"
)

func TestESPHeaderLight(t *testing.T) {
	for _, c := range []struct {
		state                        string
		connected, restarting, stale bool
		ms                           int64
		want                         bool
	}{
		{"READY", false, false, false, 750, true}, {"USB-WAIT", false, false, false, 0, true}, {"USB-WAIT", false, false, false, 500, false}, {"USB-WAIT", false, false, false, 999, false}, {"USB-WAIT", false, false, false, 1000, true}, {"CONNECTED", true, false, false, 0, true}, {"CONNECTED", true, false, false, 250, false}, {"CONNECTED", true, false, false, 500, true}, {"CONNECTED", false, false, false, 250, true}, {"SYNC", true, false, false, 750, true}, {"RECOVERING", false, false, false, 750, true}, {"USB-WAIT", false, true, false, 750, true}, {"USB-WAIT", false, false, true, 750, true},
	} {
		now := time.UnixMilli(100000 + c.ms)
		received := now
		if c.stale {
			received = now.Add(-6 * time.Second)
		}
		s := espStatus{State: c.state, Received: received}
		if got := espHeaderLightOn(s, c.connected, c.restarting, now); got != c.want {
			t.Errorf("%+v: got %v", c, got)
		}
	}
}
