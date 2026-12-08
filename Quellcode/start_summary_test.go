package main

import (
	"strings"
	"testing"
)

func TestStartSummarySingleModes(t *testing.T) {
	p := Plan{ChargeA: 50, ChargeV: 3.65, EndA: 5, DischargeA: 40, DischargeV: 2.5, Cycles: 1, RestMin: 5, MaxHours: 48}
	for _, tc := range []struct {
		mode, lang string
		want, not  []string
	}{
		{"charge", "de", []string{"Nur laden", "50 A", "3,65 V", "Endstrom 5 A"}, []string{"Entladen", "Entladeschluss", "Ruhepause", "Phasenlimit", "Zyklus", "48"}},
		{"discharge", "de", []string{"Nur entladen", "40 A", "2,5 V"}, []string{"Ladeschluss", "Endstrom", "Ruhepause", "Phasenlimit", "Zyklus", "48"}},
		{"charge", "en", []string{"Charge only", "50 A", "3.65 V", "end current 5 A"}, []string{"Discharge", "Rest", "cycle", "phase limit"}},
		{"discharge", "en", []string{"Discharge only", "40 A", "2.5 V"}, []string{"· charge cutoff", "end current", "Rest", "cycle", "phase limit"}},
	} {
		s := startSummary(p, tc.mode, tc.lang)
		for _, v := range tc.want {
			if !strings.Contains(s, v) {
				t.Errorf("missing %q in %q", v, s)
			}
		}
		for _, v := range tc.not {
			if strings.Contains(s, v) {
				t.Errorf("unexpected %q in %q", v, s)
			}
		}
	}
}
func TestStartSummaryCycle(t *testing.T) {
	p := Plan{ChargeA: 50, ChargeV: 3.65, EndA: 5, DischargeA: 50, DischargeV: 2.5, Cycles: 3, RestMin: 5, MaxHours: 48}
	for _, lang := range []string{"de", "en"} {
		s := startSummary(p, "cycle", lang)
		a, b, c := strings.Index(s, "1. "), strings.Index(s, "2. "), strings.Index(s, "3. ")
		if a < 0 || b <= a || c <= b {
			t.Fatal(s)
		}
		if strings.Count(s, "50 A") != 3 || strings.Contains(s, "48") {
			t.Fatal(s)
		}
		if lang == "de" && !strings.Contains(s, "insgesamt 3-mal") {
			t.Fatal(s)
		}
		if lang == "en" && !strings.Contains(s, "3 repetitions") {
			t.Fatal(s)
		}
	}
	if len(makePhases(p, "cycle")) != 7 {
		t.Fatal("wrong phase sequence")
	}
	p.Cycles = 1
	p.RestMin = 0
	s := startSummary(p, "cycle", "de")
	if strings.Contains(s, "Ruhepause") || strings.Contains(s, "insgesamt") {
		t.Fatal(s)
	}
}
func TestStartApprovalText(t *testing.T) {
	p := Plan{ChargeA: 50, ChargeV: 3.65, EndA: 5, DischargeA: 50, DischargeV: 2.5, Cycles: 1, RestMin: 5, MaxHours: 48}
	for _, mode := range []string{"charge", "discharge", "cycle"} {
		for _, lang := range []string{"de", "en"} {
			for _, web := range []bool{false, true} {
				s := startApprovalText(p, mode, lang, "Profile X", web)
				for _, v := range []string{"Profile X", "CLEAR"} {
					if !strings.Contains(s, v) {
						t.Fatal(s)
					}
				}
				if strings.Contains(strings.ToLower(s), "experiment") {
					t.Fatal(s)
				}
				if !web && lang == "de" && !strings.HasPrefix(s, "Steuerung freigeben?") {
					t.Fatal(s)
				}
				if web && !strings.Contains(s, "15 ") {
					t.Fatal(s)
				}
				if lang == "de" && !strings.Contains(s, "Schutzabschaltung") {
					t.Fatal(s)
				}
				if lang == "en" && !strings.Contains(s, "protective cutoff") {
					t.Fatal(s)
				}
			}
		}
	}
}
