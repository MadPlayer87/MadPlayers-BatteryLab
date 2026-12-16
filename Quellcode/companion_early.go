package main

import "time"

// The PC remains authoritative. Remote decisions require a fresh, matching
// idle sample, a known authenticated/test-capable transport and an active review.
// Local operator review and the companion action use the same controller lock.
func (c *Controller) companionEarlyReadyLocked(now time.Time) bool {
	if c.p == nil || c.demo || c.maintenance || c.stopUnconfirmed || c.resetPending || !c.companionTestControlLocked() || c.earlyDecisionAtLocked().IsZero() {
		return false
	}
	freshIdle := func(s *Sample) bool {
		return s != nil && idleSample(*s) && s.Product == c.e.Product && !now.Before(s.At) && now.Sub(s.At) <= 5*time.Second
	}
	return freshIdle(c.last) && freshIdle(c.e.Latest)
}
