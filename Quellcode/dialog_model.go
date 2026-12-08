package main

import (
	"fmt"
	"math"
	"time"
)

// Presentation data is deliberately separate from all engine transitions.
type dialogCard struct {
	Label, Value, Detail string
	Tone                 string
	Progress             *float64
}
type dialogVisual struct {
	Kind, Eyebrow string
	Cards         []dialogCard
}

func dialogLanguage(lang, de, en string) string {
	if lang == "en" {
		return en
	}
	return de
}
func earlyVisual(lang string, peakV, targetV, peakA, targetA, endA float64) dialogVisual {
	t := func(de, en string) string { return dialogLanguage(lang, de, en) }
	var fraction *float64
	detail := fmt.Sprintf(t("Soll %.2f A", "Target %.2f A"), targetA)
	if targetA > 0 && !math.IsNaN(peakA) && !math.IsInf(peakA, 0) && !math.IsInf(targetA, 0) {
		v := math.Max(0, math.Min(1, peakA/targetA))
		fraction = &v
		detail += fmt.Sprintf(" · %.0f %%", 100*peakA/targetA)
	}
	return dialogVisual{"warning", t("ZYKLUS · ENTSCHEIDUNG", "CYCLE · DECISION"), []dialogCard{
		{t("Spitzenspannung", "Peak voltage"), fmt.Sprintf("%.3f V", peakV), fmt.Sprintf(t("Soll %.3f V", "Target %.3f V"), targetV), "warning", nil},
		{t("Spitzenstrom", "Peak current"), fmt.Sprintf("%.2f A", peakA), detail, "green", fraction},
		{t("Endstrom", "End current"), fmt.Sprintf("%.2f A", endA), t("Nicht bestätigt", "Not confirmed"), "warning", nil},
		{t("Gerätestatus", "Device status"), t("Stillstand", "Idle"), t("Vor Freigabe bestätigt", "Confirmed before review"), "green", nil},
	}}
}
func startVisual(p Plan, mode, lang string) dialogVisual {
	t := func(de, en string) string { return dialogLanguage(lang, de, en) }
	c := dialogCard{t("Laden", "Charge"), fmt.Sprintf("%.2f A · %.3f V", p.ChargeA, p.ChargeV), fmt.Sprintf(t("Endstrom %.2f A", "End current %.2f A"), p.EndA), "green", nil}
	d := dialogCard{t("Entladen", "Discharge"), fmt.Sprintf("%.2f A · %.3f V", p.DischargeA, p.DischargeV), t("Bis zur Abschaltspannung", "To cutoff voltage"), "warning", nil}
	v := dialogVisual{"confirm", t("TESTVORBEREITUNG", "TEST PREPARATION"), nil}
	switch mode {
	case "charge":
		v.Cards = []dialogCard{c}
	case "discharge":
		v.Cards = []dialogCard{d}
	default:
		c.Label = t("1 · Vollladen", "1 · Fully charge")
		d.Label = t("2 · Entladen", "2 · Discharge")
		r := c
		r.Label = t("3 · Wiederaufladen", "3 · Recharge")
		v.Cards = []dialogCard{c, d, r}
	}
	return v
}
func clearVisual(lang string) dialogVisual {
	t := func(de, en string) string { return dialogLanguage(lang, de, en) }
	return dialogVisual{"confirm", t("TESTVORBEREITUNG · CLEAR", "TEST PREPARATION · CLEAR"), []dialogCard{
		{t("Gerätezähler", "Device counters"), "Ah / Wh → 0", t("Echter Gerätebefehl 08", "Device command 08"), "green", nil},
		{t("Messdaten", "Measurements"), t("Archivieren", "Archive"), t("Vor dem Rücksetzen", "Before reset"), "blue", nil},
	}}
}

func espVisual(s espStatus, now time.Time, lang string) dialogVisual {
	t := func(de, en string) string { return dialogLanguage(lang, de, en) }
	v := dialogVisual{Kind: "info", Eyebrow: t("ESP32 · DIAGNOSE", "ESP32 · DIAGNOSTICS")}
	if !s.fresh(now) || !s.Detailed {
		return v
	}
	beat := "—"
	if s.Beat >= 0 {
		beat = fmt.Sprintf("%d ms", s.Beat)
	}
	v.Cards = []dialogCard{{t("Laufzeit", "Uptime"), (time.Duration(s.Uptime) * time.Second).String(), t("Seit ESP32-Start", "Since ESP32 startup"), "blue", nil}, {t("Heartbeat", "Heartbeat"), beat, t("Letztes Lebenszeichen", "Last heartbeat"), "blue", nil}, {t("Verbindungsabbrüche", "Connection losses"), fmt.Sprint(s.Losses), fmt.Sprintf(t("USB-Neustarts: %d", "USB reopens: %d"), s.Reopens), "warning", nil}}
	link := dialogCard{t("Netzwerk", "Network"), s.Link, t("Kein WLAN-Messwert", "No Wi-Fi reading"), "blue", nil}
	if s.Link == "LAN" {
		link.Value = "LAN / PoE"
	} else if s.HasRSSI {
		b := wifiBars(s.RSSI)
		fraction := float64(b) / 4
		link.Value = fmt.Sprintf("%d dBm", s.RSSI)
		link.Detail = fmt.Sprintf(t("WLAN · %d von 4 Balken", "Wi-Fi · %d of 4 bars"), b)
		link.Tone = "green"
		if b <= 2 {
			link.Tone = "warning"
		}
		if b == 1 {
			link.Tone = "error"
		}
		link.Progress = &fraction
	}
	v.Cards = append(v.Cards, link)
	return v
}
