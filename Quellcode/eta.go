package main

import (
	"fmt"
	"math"
	"time"
)

// An estimate, never an endpoint or a replacement for the device's limits.
type PhaseETA struct {
	Phase, Method    string
	End              time.Time
	RemainingSeconds int64
	Known            bool
}

func phaseETA(e *Engine, cell CellSetup, now time.Time) PhaseETA {
	if !e.Running || e.Index < 0 || e.Index >= len(e.Phases) {
		return PhaseETA{Method: "Kein laufender Test"}
	}
	p := e.Phases[e.Index]
	r := PhaseETA{Phase: fmt.Sprintf("%s · Zyklus %d", p.Name, p.Round)}
	done := func(seconds float64, method string) PhaseETA {
		r.Method = method
		if math.IsNaN(seconds) || math.IsInf(seconds, 0) || seconds < 0 || seconds > 30*86400 {
			return r
		}
		r.Known = true
		r.RemainingSeconds = int64(math.Ceil(seconds))
		r.End = now.Add(time.Duration(r.RemainingSeconds) * time.Second)
		return r
	}
	if e.Latest == nil || now.Sub(e.LastAt) > 8*time.Second || now.Before(e.LastAt) {
		r.Method = "Messdaten fehlen"
		return r
	}
	switch e.State {
	case "Ruhepause":
		return done(math.Max(0, e.Plan.RestMin*60-now.Sub(e.StageAt).Seconds()), "Ende der Ruhepause")
	case earlyDecisionState:
		r.Method = "Warte auf Benutzerentscheidung"
		return r
	case "Startbestätigung", "Stoppbestätigung", earlyCheckState:
		r.Method = "Warte auf Gerätebestätigung"
		return r
	case "Aktiv":
	default:
		r.Method = "Noch keine Schätzung"
		return r
	}
	a := math.Abs(e.Latest.A)
	if a < .05 {
		r.Method = "Kein stabiler Strom"
		return r
	}
	// In the CV region, extrapolate an observed exponential current taper over at least 60 s.
	if p.Mode == "charge" && e.Latest.V >= p.V-.03 && a < p.A*.98 {
		if a <= p.End {
			return done(0, "Endstrom erreicht; Bestätigung ausstehend")
		}
		if p.End > 0 && len(e.Points) > 0 {
			last := e.Points[len(e.Points)-1]
			for i := len(e.Points) - 2; i >= 0; i-- {
				q := e.Points[i]
				dt := last.T - q.T
				if q.Phase != e.Index || dt > 900 || q.V < p.V-.03 || q.A <= 0 {
					break
				}
				if dt < 60 {
					continue
				}
				if q.A > a*1.05 {
					k := math.Log(q.A/a) / dt
					if k > 0 {
						return done(math.Log(a/p.End)/k, "CV-Stromtrend · grob")
					}
				}
				break
			}
		}
		r.Method = "CV-Phase: Stromtrend noch nicht belastbar"
		return r
	}
	target := 0.
	method := ""
	// The most recent completed discharge is a better basis for recharge than the
	// first (potentially partial) charge of an initially partly full cell.
	if p.Mode == "charge" && e.Index > 0 && len(e.Results) >= e.Index {
		x := e.Results[e.Index-1]
		if completeDischarge(x) {
			target = x.Ah
			method = "Vorherige Entladung"
		}
	}
	if target == 0 {
		for i := len(e.Results) - 1; i >= 0; i-- {
			x := e.Results[i]
			if x.Status == "Abgeschlossen" && x.Phase.Mode == p.Mode && x.Ah > 0 {
				target = x.Ah
				method = "Vorherige gleichartige Phase"
				break
			}
		}
	}
	if target == 0 && cell.Profile.valid() {
		target = cell.Profile.Ah
		method = "Nennkapazität (volle Zellkapazität angenommen)"
	}
	if target <= 0 {
		r.Method = "Zellprofil oder Referenzmessung nötig"
		return r
	}
	if e.Ah >= target {
		r.Method = "Referenz erreicht; tatsächliches Ende offen"
		return r
	}
	seconds := (target - e.Ah) / a * 3600
	if p.Mode == "charge" {
		method += " · CC, CV-Dauer noch offen"
	}
	return done(seconds, method)
}
func etaText(r PhaseETA) string {
	if !r.Known {
		if r.Phase == "" {
			return "Endzeit: —"
		}
		return r.Phase + " | Ende: — (" + r.Method + ")"
	}
	return fmt.Sprintf("%s | ca. Ende %s | Rest %s | %s", r.Phase, r.End.Local().Format("02.01. 15:04"), (time.Duration(r.RemainingSeconds) * time.Second).Round(time.Minute), r.Method)
}

// Compact two-value display for the live KPI row.
func etaSummary(r PhaseETA) string {
	if !r.Known || r.End.IsZero() {
		return "—"
	}
	minutes := (r.RemainingSeconds + 59) / 60
	return fmt.Sprintf("%s | Rest %dh %02dm", r.End.Local().Format("02.01. 15:04"), minutes/60, minutes%60)
}
