package main

import "time"

// Reproduce reported-state blink pattern, not the physical LED phase.
func espHeaderLightOn(s espStatus, connected, restarting bool, now time.Time) bool {
	if restarting || !s.fresh(now) {
		return true
	}
	ms := now.UnixMilli()
	switch s.State {
	case "USB-WAIT":
		return ms%1000 < 500
	case "CONNECTED":
		if connected {
			return ms%500 < 250
		}
	}
	return true
}
