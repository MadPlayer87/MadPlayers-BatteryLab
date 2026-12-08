package main

import (
	"fmt"
	"strconv"
	"strings"
)

// Presentation only; engine and safety limits are unchanged.
func startSummary(p Plan, mode, lang string) string {
	t := func(de, en string) string {
		if lang == "en" {
			return en
		}
		return de
	}
	n := func(v float64, d int) string {
		s := strconv.FormatFloat(v, 'f', d, 64)
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
		if lang != "en" {
			s = strings.ReplaceAll(s, ".", ",")
		}
		return s
	}
	charge := fmt.Sprintf(t("%s A · Ladeschluss %s V · Endstrom %s A", "%s A · charge cutoff %s V · end current %s A"), n(p.ChargeA, 2), n(p.ChargeV, 3), n(p.EndA, 2))
	discharge := fmt.Sprintf(t("%s A · Entladeschluss %s V", "%s A · discharge cutoff %s V"), n(p.DischargeA, 2), n(p.DischargeV, 3))
	switch mode {
	case "charge":
		return t("Nur laden", "Charge only") + "\n" + charge
	case "discharge":
		return t("Nur entladen", "Discharge only") + "\n" + discharge
	}
	s := t("Zyklusablauf", "Cycle sequence") + "\n" + t("1. Vollständig laden", "1. Fully charge") + "\n    " + charge + "\n" + t("2. Bis zur Entladeschlussspannung entladen", "2. Discharge to cutoff voltage") + "\n    " + discharge + "\n" + t("3. Wieder vollständig aufladen", "3. Fully recharge") + "\n    " + charge
	if p.Cycles > 1 {
		s += "\n" + fmt.Sprintf(t("Schritte 2 und 3 insgesamt %d-mal.", "Steps 2 and 3: %d repetitions in total."), p.Cycles)
	}
	if p.RestMin > 0 {
		s += "\n" + fmt.Sprintf(t("Ruhepause zwischen den Phasen: %s min", "Rest between phases: %s min"), n(p.RestMin, 2))
	}
	return s
}
func startApprovalText(p Plan, mode, lang, profile string, web bool) string {
	t := func(de, en string) string {
		if lang == "en" {
			return en
		}
		return de
	}
	heading := t("Steuerung freigeben?", "Enable control?")
	if web {
		heading = t("Einmaligen Web-Start für 15 Minuten freigeben?", "Authorize a one-time web start for 15 minutes?")
	}
	return heading + "\n\n" + profile + "\n\n" + startSummary(p, mode, lang) + "\n\n" + t("Zelltyp, Grenzwerte, Verkabelung und unabhängige Schutzabschaltung vor Start prüfen. Gerät beaufsichtigen.\n\nMit JA folgt die CLEAR-Abfrage.", "Check cell type, limits, wiring and independent protective cutoff before starting. Supervise the device.\n\nSelect YES to open the CLEAR selection.")
}
