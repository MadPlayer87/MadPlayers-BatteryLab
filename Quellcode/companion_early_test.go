package main

import (
	"crypto/tls"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func pendingEarlyController(t *testing.T) (*Controller, time.Time) {
	t.Helper()
	testDir(t)
	e, sample, _, _, _ := earlyConfirm(t)
	sample.At = time.Now()
	e.Latest = &sample
	e.EarlyStop.DecisionAt = sample.At
	c := testResetController()
	c.e = *e
	c.last = &sample
	return c, e.EarlyStop.DecisionAt
}
func TestCompanionEarlyContinueAndDuplicate(t *testing.T) {
	c, id := pendingEarlyController(t)
	s := &companionSession{control: true}
	v := s.capture(c, "de")
	if v.EarlyStop == nil || !v.EarlyStop.DecisionAt.Equal(id) || !v.CanReviewEarly || v.Token == "" || v.CanStart {
		t.Fatal("missing decision", v)
	}
	q := companionCommand{Action: "early_continue", Token: v.Token, DecisionAt: id, Confirm: true}
	if err := s.action(c, q); err != nil {
		t.Fatal(err)
	}
	if c.e.Index != 1 || c.e.State != "Ruhepause" || len(c.p.(*resetPort).sent) != 0 {
		t.Fatal("must not start immediately", c.e.State)
	}
	if s.action(c, q) == nil || c.reviewEarly(id, false) == nil {
		t.Fatal("duplicate accepted")
	}
	v = s.capture(c, "de")
	if v.EarlyStop != nil || v.CanReviewEarly {
		t.Fatal("decision remained")
	}
}
func TestCompanionEarlyAbortAndLocalRace(t *testing.T) {
	c, id := pendingEarlyController(t)
	s := &companionSession{control: true}
	v := s.capture(c, "en")
	q := companionCommand{Action: "early_abort", Token: v.Token, DecisionAt: id, Confirm: true}
	var wg sync.WaitGroup
	wg.Add(2)
	answers := make(chan error, 2)
	go func() { defer wg.Done(); answers <- s.action(c, q) }()
	go func() { defer wg.Done(); answers <- c.reviewEarly(id, true) }()
	wg.Wait()
	close(answers)
	wins := 0
	for e := range answers {
		if e == nil {
			wins++
		}
	}
	if wins != 1 || c.earlyDecisionPending(id) {
		t.Fatal("review applied more or less than once", wins)
	}
}
func TestCompanionEarlySafety(t *testing.T) {
	for _, kind := range []string{"no grant", "no confirm", "wrong id", "missing id", "stale", "active", "legacy", "demo", "revoked", "changed epoch", "changed decision"} {
		t.Run(kind, func(t *testing.T) {
			c, id := pendingEarlyController(t)
			s := &companionSession{control: kind != "no grant"}
			v := s.capture(c, "de")
			if v.EarlyStop == nil {
				t.Fatal("monitoring must show pending decision")
			}
			q := companionCommand{Action: "early_continue", Token: v.Token, DecisionAt: id, Confirm: true}
			switch kind {
			case "no grant":
				if v.CanReviewEarly || v.Token != "" {
					t.Fatal("read only granted")
				}
			case "no confirm":
				q.Confirm = false
			case "wrong id":
				q.DecisionAt = id.Add(time.Second)
			case "missing id":
				q.DecisionAt = time.Time{}
			case "stale":
				c.last.At = time.Now().Add(-6 * time.Second)
			case "active":
				c.last.A = 1
			case "legacy":
				c.remoteMode = 2
			case "demo":
				c.demo = true
			case "revoked":
				s.setControl(false)
			case "changed epoch":
				c.connectionEpoch++
			case "changed decision":
				c.e.EarlyStop.DecisionAt = id.Add(time.Second)
			}
			if err := s.action(c, q); err == nil {
				t.Fatal("unsafe acceptance", kind)
			}
			if c.e.State != earlyDecisionState || len(c.p.(*resetPort).sent) != 0 {
				t.Fatal("rejection mutated test")
			}
		})
	}
}
func TestCompanionEarlyTicketRotatesOnDecision(t *testing.T) {
	c, id := pendingEarlyController(t)
	s := &companionSession{control: true}
	a := s.capture(c, "de")
	c.e.EarlyStop.DecisionAt = id.Add(time.Second)
	b := s.capture(c, "de")
	if a.Token == b.Token {
		t.Fatal("ticket not bound to decision")
	}
	if s.action(c, companionCommand{Action: "early_abort", Token: a.Token, Confirm: true, DecisionAt: id}) == nil {
		t.Fatal("old ticket accepted")
	}
}

func TestCompanionEarlyHTTP(t *testing.T) {
	c, id := pendingEarlyController(t)
	s := &companionSession{control: true}
	h := companionHandlerWithSession(c, "operator", "custom-password-123", s)
	request := func(method, path, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.RemoteAddr = "192.168.1.9:123"
		r.TLS = &tls.ConnectionState{}
		r.SetBasicAuth("operator", "custom-password-123")
		if method == "POST" {
			r.Header.Set("X-BatteryLab-Action", "1")
			r.Header.Set("Content-Type", "application/json")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	w := request("GET", "/api/app/v1/snapshot", "")
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
	var v companionSnapshot
	if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil || v.EarlyStop == nil || !v.EarlyStop.DecisionAt.Equal(id) {
		t.Fatal("snapshot serialization", err)
	}
	raw, err := json.Marshal(map[string]any{"Action": "early_abort", "Token": v.Token, "Confirm": true, "Mode": "", "Clear": false, "DecisionAt": v.EarlyStop.DecisionAt.Format(time.RFC3339Nano)})
	if err != nil {
		t.Fatal(err)
	}
	if w = request("POST", "/api/app/v1/action", string(raw)); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w = request("POST", "/api/app/v1/action", string(raw)); w.Code != 409 {
		t.Fatal("replay", w.Code)
	}
	if c.e.State != "Abbruch" || c.e.Running || len(c.p.(*resetPort).sent) != 1 {
		t.Fatal("abort not applied exactly once")
	}
}
