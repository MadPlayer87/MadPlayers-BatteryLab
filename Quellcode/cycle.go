package main

import (
	"fmt"
	"math"
	"time"
)

type Plan struct {
	ChargeA, ChargeV, EndA, DischargeA, DischargeV, RestMin, MaxHours float64
	Cycles                                                            int
}
type Phase struct {
	Name, Mode string
	A, V, End  float64
	Round      int
}
type Result struct {
	Phase          Phase
	Ah, Wh         float64
	Duration       time.Duration
	Status         string
	StartV, EndV   *float64
	StartAt, EndAt time.Time
}
type Point struct {
	T, V, A, Ah, Wh float64
	Phase           int
}
type Engine struct {
	Plan                              Plan
	Phases                            []Phase
	Index                             int
	State, Note                       string
	Running                           bool
	Product                           byte
	Started, StageAt, PhaseAt, LastAt time.Time
	Prev                              *Sample
	Latest                            *Sample
	Ah, Wh                            float64
	Stable, IdleCount                 int
	SeenCurrent, Endpoint             bool
	EndpointStopSent                  bool
	IdleTransitionAt                  time.Time
	EchoTransition                    bool
	TransitionResidualA               float64
	LastIdleConfirmAt                 time.Time
	RampPeakA, RampPeakV              float64
	EarlyStop                         *EarlyChargeStop
	Results                           []Result
	Points                            []Point
	PhaseStartV, PhaseEndV            *float64
	PhaseStartAt, PhaseEndAt          time.Time
}

// Only the first charge of a full cycle qualifies for explicit operator review.
// A voltage cutoff alone cannot prove state of charge or distinguish every device fault.
const earlyCheckState = "Frühstopp: Stillstand prüfen"
const earlyDecisionState = "Frühstopp: Entscheidung erforderlich"
const earlyResult = "Frühende bestätigt"
const earlyWindow = 5 * time.Minute
const earlyNearVoltage = .020001
const earlyVoltageMargin = .020001

// Retrospective review only: a brief overshoot in the last active frame
// may be reviewed after the tester has already stopped. Never raise its
// programmed cutoff or allow this margin during the idle confirmation.
const earlyPeakReviewMargin = .030001

type EarlyChargeStop struct {
	PeakA, PeakV, TargetA, TargetV, EndA float64
	StoppedAt, DecisionAt                time.Time
}

func (e *Engine) earlyCandidate(p Phase, s Sample) bool {
	q := e.Prev
	peakLimit := p.V + earlyVoltageMargin
	if idleSample(s) && s.V <= peakLimit {
		peakLimit = p.V + earlyPeakReviewMargin
	}
	return e.Index == 0 && len(e.Phases) >= 3 && e.Phases[1].Mode == "discharge" &&
		p.Mode == "charge" && e.State == "Aktiv" && (idleSample(s) || e.transitionEcho(p, s)) && q != nil && q.Mode == 12 &&
		!s.At.Before(q.At) && s.At.Sub(q.At) <= 5*time.Second &&
		!s.At.Before(e.Started) && s.At.Sub(e.Started) <= earlyWindow &&
		e.RampPeakA > .05 &&
		// Full target current may have been reached before a rapid voltage cutoff.
		// Require fresh voltage evidence, not merely an old peak in the phase.
		math.Max(q.V, s.V) >= p.V-earlyNearVoltage && math.Max(e.RampPeakV, s.V) <= peakLimit &&
		s.V >= e.Plan.DischargeV-.05
}

func (e *Engine) reviewEarly(now time.Time, decisionAt time.Time, proceed bool, send func([]byte) error) error {
	if !e.Running || e.State != earlyDecisionState || e.EarlyStop == nil || !e.EarlyStop.DecisionAt.Equal(decisionAt) {
		return fmt.Errorf("Frühstopp-Entscheidung nicht mehr gültig")
	}
	if !proceed {
		e.abort(now, "Zyklus nach vorzeitigem Ladeende abgebrochen", send)
		return nil
	}
	if e.Latest == nil || !idleSample(*e.Latest) || e.Latest.Product != e.Product || now.Before(e.Latest.At) || now.Sub(e.Latest.At) > 5*time.Second {
		e.abort(now, "Frühstopp-Entscheidung nicht mehr gültig", send)
		return fmt.Errorf("Frühstopp-Entscheidung nicht mehr gültig")
	}
	p := e.Phases[e.Index]
	if e.Latest.V < e.Plan.DischargeV-.05 || e.Latest.V > p.V+earlyVoltageMargin {
		e.abort(now, "Spannung nach Frühstopp außerhalb der Grenzen", send)
		return fmt.Errorf("Spannung nach Frühstopp außerhalb der Grenzen")
	}
	e.finishStatus(now, earlyResult)
	e.Note = "Frühende bestätigt – " + e.Note
	return nil
}

func (p Plan) validate(product byte) error {
	for _, v := range []float64{p.ChargeA, p.ChargeV, p.EndA, p.DischargeA, p.DischargeV, p.RestMin, p.MaxHours} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return fmt.Errorf("Ungültiger Zahlenwert")
		}
	}
	if p.Cycles < 1 || p.Cycles > 20 || p.RestMin < 0 || p.RestMin > 120 || p.MaxHours < .1 || p.MaxHours > 168 || p.DischargeV >= p.ChargeV {
		return fmt.Errorf("Zyklen 1–20, Pause 0–120 min, Phasenlimit 0,1–168 h; Entladeschluss < Ladeschluss")
	}
	if _, err := startFrame(product, "charge", p.ChargeA, p.ChargeV, p.EndA); err != nil {
		return err
	}
	_, err := startFrame(product, "discharge", p.DischargeA, p.DischargeV, 0)
	return err
}
func makePhases(p Plan, mode string) []Phase {
	a := Phase{"Laden", "charge", p.ChargeA, p.ChargeV, p.EndA, 1}
	d := Phase{"Entladen", "discharge", p.DischargeA, p.DischargeV, 0, 1}
	if mode == "charge" {
		return []Phase{a}
	}
	if mode == "discharge" {
		return []Phase{d}
	}
	out := []Phase{a}
	for i := 1; i <= p.Cycles; i++ {
		d.Round = i
		out = append(out, d)
		a.Round = i
		a.Name = "Wiederaufladen"
		out = append(out, a)
	}
	return out
}
func (e *Engine) start(p Plan, mode string, s Sample, now time.Time, send func([]byte) error) error {
	if e.Running || s.Mode > 2 || math.Abs(s.A) > .05 || now.Sub(s.At) > 5*time.Second || now.Before(s.At) {
		return fmt.Errorf("Frische, inaktive Gerätedaten ohne Strom erforderlich")
	}
	if err := p.validate(s.Product); err != nil {
		return err
	}
	if s.V < p.DischargeV-.05 || s.V > p.ChargeV+.05 {
		return fmt.Errorf("Startspannung außerhalb der eingestellten Zellgrenzen")
	}
	*e = Engine{Plan: p, Phases: makePhases(p, mode), Running: true, Product: s.Product, Started: now, Latest: &s, LastAt: now}
	return e.begin(now, send)
}
func (e *Engine) begin(now time.Time, send func([]byte) error) error {
	p := e.Phases[e.Index]
	e.Ah = 0
	e.Wh = 0
	e.Prev = nil
	e.PhaseStartV, e.PhaseEndV = nil, nil
	e.PhaseStartAt, e.PhaseEndAt = time.Time{}, time.Time{}
	if e.Latest != nil && idleSample(*e.Latest) {
		v := e.Latest.V
		e.PhaseStartV = &v
		e.PhaseStartAt = e.Latest.At
	}
	e.RampPeakA, e.RampPeakV = 0, 0
	e.EarlyStop = nil
	e.Stable = 0
	e.IdleCount = 0
	e.SeenCurrent = false
	e.Endpoint = false
	e.EndpointStopSent = false
	e.IdleTransitionAt = time.Time{}
	e.EchoTransition = false
	e.TransitionResidualA = 0
	e.LastIdleConfirmAt = time.Time{}
	e.StageAt = now
	e.PhaseAt = now
	e.State = "Startbestätigung"
	e.Note = p.Name + ": warte auf Gerätebestätigung"
	b, err := startFrame(e.Product, p.Mode, p.A, p.V, p.End)
	if err == nil {
		err = send(b)
	}
	if err != nil {
		e.abort(now, "Startfehler: "+err.Error(), send)
	}
	return err
}
func (e *Engine) result(now time.Time, status string) {
	if e.Index >= 0 && e.Index < len(e.Phases) {
		e.Results = append(e.Results, Result{Phase: e.Phases[e.Index], Ah: e.Ah, Wh: e.Wh, Duration: now.Sub(e.PhaseAt), Status: status, StartV: e.PhaseStartV, EndV: e.PhaseEndV, StartAt: e.PhaseStartAt, EndAt: e.PhaseEndAt})
	}
}
func (e *Engine) abortState(now time.Time, reason string) {
	if e.Running && e.State != "Ruhepause" {
		e.result(now, "Abgebrochen")
	}
	e.Running = false
	e.State = "Abbruch"
	e.Note = reason
}
func (e *Engine) abort(now time.Time, reason string, send func([]byte) error) {
	e.abortState(now, reason)
	if err := send(frame(2, 0, 0, 0)); err != nil {
		e.Note += " | STOPP fehlgeschlagen: " + err.Error()
	} else {
		e.Note += " | STOPP gesendet, am Gerät prüfen"
	}
}
func (e *Engine) finish(now time.Time) { e.finishStatus(now, "Abgeschlossen") }
func (e *Engine) finishStatus(now time.Time, status string) {
	end := now
	if status == earlyResult && e.EarlyStop != nil {
		end = e.EarlyStop.StoppedAt
	}
	e.result(end, status)
	e.EarlyStop = nil
	e.Index++
	e.StageAt = now
	e.Prev = nil
	e.IdleTransitionAt = time.Time{}
	if e.Index == len(e.Phases) {
		e.Running = false
		e.State = "Fertig"
		e.Note = "Alle Phasen abgeschlossen"
		return
	}
	e.State = "Ruhepause"
	e.Note = "Ruhepause vor " + e.Phases[e.Index].Name
}
func (e *Engine) tick(now time.Time, send func([]byte) error) {
	if !e.Running {
		return
	}
	if now.Sub(e.LastAt) > 8*time.Second {
		e.abort(now, "Messdaten fehlen seit mehr als 8 s", send)
		return
	}
	switch e.State {
	case "Startbestätigung":
		if now.Sub(e.StageAt) > 15*time.Second {
			e.abort(now, "Start nicht bestätigt", send)
		}
	case "Aktiv":
		if now.Sub(e.PhaseAt) > time.Duration(e.Plan.MaxHours*float64(time.Hour)) {
			e.abort(now, "Phasen-Zeitlimit erreicht", send)
		}
	case "Stoppbestätigung":
		if !e.IdleTransitionAt.IsZero() && now.Sub(e.IdleTransitionAt) >= e.transitionLimit() {
			e.abort(now, "Stillstand nach Endkriterium nicht bestätigt", send)
			return
		}
		if now.Sub(e.StageAt) > 15*time.Second {
			e.abort(now, "Stopp nicht bestätigt", send)
		}
	case earlyCheckState:
		if now.Sub(e.StageAt) >= e.transitionLimit() {
			e.abort(now, "Stillstand nach Frühstopp nicht bestätigt", send)
		}
	case earlyDecisionState:
		// Never start the next phase on a timer while awaiting operator approval.
	case "Ruhepause":
		if now.Sub(e.StageAt) >= time.Duration(e.Plan.RestMin*float64(time.Minute)) && e.Latest != nil && e.Latest.Mode <= 2 && math.Abs(e.Latest.A) <= .05 && !now.Before(e.Latest.At) && now.Sub(e.Latest.At) <= 5*time.Second {
			if e.Latest.V < e.Plan.DischargeV-.05 || e.Latest.V > e.Plan.ChargeV+.05 {
				e.abort(now, "Spannung nach Ruhepause außerhalb der Grenzen", send)
				return
			}
			_ = e.begin(now, send)
		}
	}
}

// A tester can report its idle status before its current register settles.
// This is not a general current filter: only a plausible endpoint qualifies.
const idleTransitionLimit = 5 * time.Second

// Some testers emit the STOP mode with the previous active measurement still
// in every other register. Recognize only that exact measurement echo, never
// infer physical zero current from the mode byte. A STOP and new idle frames
// remain mandatory. No change to programmed voltage/current limits.
func (e *Engine) transitionEcho(p Phase, s Sample) bool {
	q := e.Prev
	if q == nil || s.Mode > 2 || s.A <= .05 || s.A > p.A+.02 || !s.At.After(q.At) || s.At.Sub(q.At) > 5*time.Second {
		return false
	}
	want := byte(12)
	if p.Mode == "discharge" {
		want = 10
	}
	return q.Mode == want && q.Product == s.Product && q.A == s.A && q.V == s.V && q.Ah == s.Ah && q.Wh == s.Wh && q.SetA == s.SetA && q.SetV == s.SetV && q.End == s.End
}

func (e *Engine) transitionLimit() time.Duration {
	if e.EchoTransition {
		return 8 * time.Second
	}
	return idleTransitionLimit
}

func (e *Engine) beginEcho(s Sample) {
	e.EchoTransition = true
	e.TransitionResidualA = s.A
	e.LastIdleConfirmAt = time.Time{}
}

// During an echo transition, only idle-mode telemetry with non-increasing
// residual current (allow 0.05 A measurement noise) is admissible. A return
// to measurable current after zero, or a new active mode, is a fault.
func (e *Engine) echoResidualOK(s Sample) bool {
	if !e.EchoTransition || s.Mode > 2 || s.A < 0 || s.A > e.TransitionResidualA+.05 || (e.IdleCount > 0 && !idleSample(s)) {
		return false
	}
	e.TransitionResidualA = math.Min(e.TransitionResidualA, s.A)
	return true
}

func (e *Engine) countIdle(s Sample) {
	// Frames received back-to-back may be from one measurement batch. For the
	// echo path require a second, time-separated confirmation after STOP.
	if (e.EchoTransition || e.State == earlyCheckState) && !e.LastIdleConfirmAt.IsZero() && s.At.Sub(e.LastIdleConfirmAt) < 500*time.Millisecond {
		return
	}
	e.IdleCount++
	e.LastIdleConfirmAt = s.At
}

func (e *Engine) beginEarlyCheck(p Phase, s Sample, send func([]byte) error) {
	now := s.At
	e.EarlyStop = &EarlyChargeStop{PeakA: e.RampPeakA, PeakV: math.Max(e.RampPeakV, s.V), TargetA: p.A, TargetV: p.V, EndA: p.End, StoppedAt: now}
	e.Points = append(e.Points, Point{now.Sub(e.Started).Seconds(), s.V, s.A, e.Ah, e.Wh, e.Index})
	e.State = earlyCheckState
	e.StageAt = now
	e.IdleCount = 0
	e.Note = "Ladespannung früh erreicht – prüfe Stillstand"
	if e.transitionEcho(p, s) {
		e.beginEcho(s)
		e.Note = "Stoppstatus mit letztem Stromwert – prüfe Stillstand"
	}
	if err := send(frame(2, 0, 0, 0)); err != nil {
		e.abort(now, "STOPP fehlgeschlagen", send)
	}
}

func (e *Engine) endpointAtIdle(p Phase, s Sample) bool {
	if e.Endpoint {
		return true
	}
	// At a normal CV cutoff, the final active report can precede the exact
	// hardware threshold. Require a recent active measurement near both limits
	// and an idle report at or below the programmed end current.
	q := e.Prev
	return p.Mode == "charge" && e.SeenCurrent && q != nil && q.Mode == 12 &&
		!s.At.Before(q.At) && s.At.Sub(q.At) <= 5*time.Second &&
		q.V >= p.V-.03 && q.A >= 0 && q.A <= p.End+.25 &&
		s.A >= 0 && s.A <= p.End+.02
}

func residualLimit(p Phase) float64 {
	if p.Mode == "charge" {
		return math.Min(p.A, p.End+.25)
	}
	return math.Min(p.A, .5)
}

func (e *Engine) add(s Sample, send func([]byte) error) {
	if !e.Running {
		return
	}
	now := s.At
	if (e.State == earlyCheckState || e.State == earlyDecisionState || (e.EchoTransition && !e.IdleTransitionAt.IsZero())) && (!now.After(e.LastAt) || now.Sub(e.LastAt) > 8*time.Second) {
		e.abort(now, "Messdaten fehlen seit mehr als 8 s", send)
		return
	}
	e.LastAt = now
	e.Latest = &s
	if s.Product != e.Product || (s.Mode > 2 && !active(s.Mode)) || s.V <= 0 || s.V > e.Plan.ChargeV+.08 || s.V < e.Plan.DischargeV-.15 {
		e.abort(now, "Unerwarteter Gerätezustand oder Spannungsgrenze überschritten", send)
		return
	}
	p := e.Phases[e.Index]
	want := byte(12)
	sign := 1.
	if p.Mode == "discharge" {
		want = 10
		sign = -1
	}
	if active(s.Mode) && (e.State == "Ruhepause" || s.Mode != want || math.Abs(s.SetA-p.A) > .011 || math.Abs(s.SetV-p.V) > .011 || s.A > p.A+math.Max(.25, p.A*.1) || s.A < 0) {
		e.abort(now, "Falscher Betriebsmodus, Sollwert oder Überstrom", send)
		return
	}
	if e.State == earlyCheckState || e.State == earlyDecisionState {
		if s.V > p.V+earlyVoltageMargin || s.V < e.Plan.DischargeV-.05 || (e.State == earlyCheckState && now.Sub(e.StageAt) >= e.transitionLimit()) || (e.State == earlyDecisionState && !idleSample(s)) {
			e.abort(now, "Unsicherer Gerätezustand nach Frühstopp", send)
			return
		}
		if e.State == earlyCheckState {
			if !idleSample(s) && !e.echoResidualOK(s) {
				e.abort(now, "Unsicherer Gerätezustand nach Frühstopp", send)
				return
			}
			if !idleSample(s) {
				e.Points = append(e.Points, Point{now.Sub(e.Started).Seconds(), s.V, s.A, e.Ah, e.Wh, e.Index})
				return
			}
			e.countIdle(s)
			if e.IdleCount >= 2 {
				e.State = earlyDecisionState
				e.EarlyStop.DecisionAt = now
				e.Note = "Ladespannung früh erreicht – Entscheidung erforderlich"
			}
		}
		e.Points = append(e.Points, Point{now.Sub(e.Started).Seconds(), s.V, s.A, e.Ah, e.Wh, e.Index})
		return
	}
	// Once an idle transition begins, never accept a return to active mode.
	if !e.IdleTransitionAt.IsZero() && (active(s.Mode) || now.Sub(e.IdleTransitionAt) >= e.transitionLimit()) {
		e.abort(now, "Stillstand nach Endkriterium nicht bestätigt", send)
		return
	}
	if s.Mode <= 2 && math.Abs(s.A) > .05 {
		if e.State == "Aktiv" && !e.endpointAtIdle(p, s) && e.earlyCandidate(p, s) {
			e.beginEarlyCheck(p, s, send)
			return
		}
		// A proven normal endpoint (e.g. discharge cutoff) may also echo the
		// last loaded measurement. Never use an echo as endpoint evidence.
		if e.IdleTransitionAt.IsZero() && (e.State == "Aktiv" || e.State == "Stoppbestätigung") && e.endpointAtIdle(p, s) && s.A > residualLimit(p) && e.transitionEcho(p, s) {
			e.beginEcho(s)
		}
		residualOK := s.A >= 0 && s.A <= residualLimit(p)
		if e.EchoTransition {
			residualOK = e.echoResidualOK(s)
		}
		if (e.State != "Aktiv" && e.State != "Stoppbestätigung") || !e.endpointAtIdle(p, s) || (e.IdleTransitionAt.IsZero() && (e.Prev == nil || now.Before(e.Prev.At) || now.Sub(e.Prev.At) > 5*time.Second)) || !residualOK {
			e.abort(now, "Strom trotz inaktivem Gerät", send)
			return
		}
		if e.IdleTransitionAt.IsZero() {
			e.State = "Stoppbestätigung"
			e.StageAt = now
			e.IdleTransitionAt = now
			e.Endpoint = true
		}
		// Even when a zero frame preceded the residual report, send STOP once.
		if !e.EndpointStopSent {
			if err := send(frame(2, 0, 0, 0)); err != nil {
				e.abort(now, "STOPP fehlgeschlagen", send)
				return
			}
			e.EndpointStopSent = true
		}
		e.Note = "Endkriterium erreicht; Reststrommeldung – prüfe Stillstand"
	}
	if e.State == "Startbestätigung" && s.Mode == want {
		e.State = "Aktiv"
		e.Note = p.Name + " aktiv"
		e.PhaseAt = now
	}
	if (e.State == "Aktiv" || e.State == "Stoppbestätigung") && s.Mode == want {
		if e.Prev != nil {
			dt := now.Sub(e.Prev.At).Hours()
			if dt > 0 && dt <= 8./3600 {
				e.Ah += (s.A + e.Prev.A) * .5 * dt
				e.Wh += (s.A*s.V + e.Prev.A*e.Prev.V) * .5 * dt
			}
		}
		e.Prev = &s
		e.RampPeakA = math.Max(e.RampPeakA, s.A)
		e.RampPeakV = math.Max(e.RampPeakV, s.V)
		v := s.V
		e.PhaseEndV = &v
		e.PhaseEndAt = s.At
		if s.A > p.End+.05 {
			e.SeenCurrent = true
		}
		ok := false
		if p.Mode == "charge" {
			ok = s.V >= p.V-.03 && s.A <= p.End+.02 && s.A >= 0 && (e.SeenCurrent || now.Sub(e.PhaseAt) >= 10*time.Second)
		} else {
			ok = s.V <= p.V+.01 && e.SeenCurrent
		}
		if ok {
			e.Stable++
		} else {
			e.Stable = 0
		}
		e.Endpoint = ok
		if e.Stable >= 3 && e.State == "Aktiv" {
			e.State = "Stoppbestätigung"
			e.StageAt = now
			e.IdleCount = 0
			e.Note = "Endkriterium erreicht; warte auf STOPP"
			if err := send(frame(2, 0, 0, 0)); err != nil {
				e.abort(now, "STOPP fehlgeschlagen", send)
				return
			}
			e.EndpointStopSent = true
		}
	} else if e.State == "Aktiv" && s.Mode <= 2 {
		// Original logs do not distinguish manual stop, error, and normal completion.
		// Only accept a stop with independent endpoint evidence from the preceding active frame.
		if !e.endpointAtIdle(p, s) {
			if e.earlyCandidate(p, s) {
				e.beginEarlyCheck(p, s, send)
				return
			}
			e.abortState(now, "Gerät stoppte ohne bestätigtes Endkriterium; Stillstand prüfen")
			return
		}
		e.State = "Stoppbestätigung"
		e.StageAt = now
		e.IdleCount = 0
		e.Note = "Gerät meldet Ende; prüfe Stillstand"
		e.Endpoint = true
	}
	phase := e.Index
	a := 0.
	if active(s.Mode) || e.State == "Stoppbestätigung" {
		a = sign * s.A
	}
	if e.State == "Ruhepause" {
		phase = -1
	}
	e.Points = append(e.Points, Point{now.Sub(e.Started).Seconds(), s.V, a, e.Ah, e.Wh, phase})
	if e.State == "Stoppbestätigung" {
		if idleSample(s) {
			if e.IdleTransitionAt.IsZero() {
				e.IdleTransitionAt = now
			}
			e.countIdle(s)
		} else {
			e.IdleCount = 0
			e.LastIdleConfirmAt = time.Time{}
		}
		if e.IdleCount >= 2 {
			e.finish(now)
		}
	}
}
