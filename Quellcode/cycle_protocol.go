package main

import (
	"fmt"
	"strings"
	"time"
)

// Same live/completed protocol for desktop and Android, independent of graph selection.
func cycleProtocol(v View, lang string) string {
	var b strings.Builder
	tr := func(s string) string { return displayFor(lang, s) }
	if v.Note != "" {
		fmt.Fprintln(&b, tr(v.Note))
	}
	for _, r := range v.Results {
		fmt.Fprintf(&b, "%02d  %s  %s → %s  |  %.3f Ah / %.3f Wh  |  %s  %s\n", r.Phase.Round, tr(r.Phase.Name), voltageLabel(r.StartV), voltageLabel(r.EndV), r.Ah, r.Wh, r.Duration.Round(time.Second), tr(r.Status))
		if completeDischarge(r) && v.Cell.Profile.valid() {
			fmt.Fprintf(&b, tr("     Kapazität / Nennwert: %s | / Neuzell-Referenz: %s\n"), ratio(r.Ah, v.Cell.Profile.Ah), ratio(r.Ah, v.Cell.ReferenceAh))
		}
	}
	if v.Running && v.Index >= 0 && v.Index < len(v.Phases) {
		p := v.Phases[v.Index]
		if v.State == "Ruhepause" {
			fmt.Fprintf(&b, "%02d  %s · %s\n", p.Round, tr(v.State), tr(p.Name))
		} else {
			fmt.Fprintf(&b, tr("%02d  %s  |  Start %s · zuletzt %s  |  %.3f Ah / %.3f Wh  |  %s\n"), p.Round, tr(p.Name), voltageLabel(v.PhaseStartV), voltageLabel(v.PhaseEndV), v.Ah, v.Wh, tr(v.State))
		}
	}
	if len(v.Results) == 0 && !v.Running {
		fmt.Fprintln(&b, tr("Noch keine abgeschlossenen Phasen. Zyklus-Demo für eine Vorschau starten."))
	}
	return b.String()
}
