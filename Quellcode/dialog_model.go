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
	Wifi          *wifiPresentation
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
	}, nil}
}
func startVisual(p Plan, mode, lang string) dialogVisual {
	t := func(de, en string) string { return dialogLanguage(lang, de, en) }
	c := dialogCard{t("Laden", "Charge"), fmt.Sprintf("%.2f A · %.3f V", p.ChargeA, p.ChargeV), fmt.Sprintf(t("Endstrom %.2f A", "End current %.2f A"), p.EndA), "green", nil}
	d := dialogCard{t("Entladen", "Discharge"), fmt.Sprintf("%.2f A · %.3f V", p.DischargeA, p.DischargeV), t("Bis zur Abschaltspannung", "To cutoff voltage"), "warning", nil}
	v := dialogVisual{"confirm", t("TESTVORBEREITUNG", "TEST PREPARATION"), nil, nil}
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
	}, nil}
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
	} else if b := espWifiBars(s, now); b > 0 {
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
	signal := espWifiPresentation(s, now, lang)
	v.Wifi = &signal
	v.Cards = append(v.Cards, link)
	return v
}

// Status presentation uses the existing UDP polling cache, never sends control commands.
// Keep four slots even when details are unavailable so the live dialog does not jump.
func liveESPDetails(d espDevice, selected bool, s espStatus, connected, restarting bool, now time.Time, lang string) (string, dialogVisual) {
	t := func(de, en string) string { return dialogLanguage(lang, de, en) }
	if !selected || !espStatusMatches(s, d) || restarting {
		s = espStatus{}
	}
	visual := espVisual(s, now, lang)
	signal := espWifiPresentation(s, now, lang)
	visual.Wifi = &signal
	state := s.shortText(connected, now)
	if !selected {
		state = t("Kein ESP32 ausgewählt", "No ESP32 selected")
	} else if restarting {
		state = t("ESP32 startet neu / Suche läuft", "ESP32 restarting / searching")
	}
	fresh := s.fresh(now)
	if !fresh {
		visual.Kind = "warning"
		visual.Eyebrow = t("ESP32 · WARTE AUF STATUS", "ESP32 · WAITING FOR STATUS")
	} else {
		visual.Eyebrow = t("ESP32 · LIVE-DIAGNOSE", "ESP32 · LIVE DIAGNOSTICS")
	}
	if len(visual.Cards) == 0 {
		for _, label := range []string{t("Laufzeit", "Uptime"), "Heartbeat", t("Verbindungsabbrüche", "Connection losses"), t("Netzwerk", "Network")} {
			visual.Cards = append(visual.Cards, dialogCard{label, "—", t("Keine aktuellen Detaildaten", "No current details"), "warning", nil})
		}
	}
	body := state
	if selected {
		name := d.Name
		if name == "" {
			name = "ESP32"
		}
		body = name + " · " + d.Address + "\n" + body
	}
	if fresh && s.Detailed {
		// Retain full details even on small displays where cards are hidden.
		for _, c := range visual.Cards {
			body += "\n" + c.Label + ": " + c.Value
		}
		body += "\n" + t("USB-Neuinitialisierungen", "USB reopens") + ": " + fmt.Sprint(s.Reopens)
	}

	if !s.Received.IsZero() {
		label := t("Letzte Statusmeldung", "Last status response")
		if !fresh {
			label = t("Letzte Statusmeldung (veraltet)", "Last status response (stale)")
		}
		body += "\n" + label + ": " + s.Received.Format("15:04:05")
	}
	body += "\n" + s.firmwareText(now, lang)
	body += "\n" + t("Automatische Aktualisierung · Abfrage etwa alle 2 Sekunden.", "Automatic updates · polling about every 2 seconds.")
	body += "\n" + t("Diagnosewerte seit ESP32-Start; nur Information.", "Diagnostics since ESP32 startup; information only.")
	body += "\n\n" + t("RGB-Legende: Gelb dauerhaft = Start/Synchronisierung/Netzwerk fehlt; Rot 1 Hz = Tester fehlt oder Fehler; Grün dauerhaft = bereit; Grün 2 Hz = authentifizierter Client verbunden (auch im Leerlauf).", "RGB legend: solid yellow = startup/sync/no network; red 1 Hz = tester absent or fault; solid green = ready; green 2 Hz = authenticated client connected (including idle).")
	return body, visual
}
