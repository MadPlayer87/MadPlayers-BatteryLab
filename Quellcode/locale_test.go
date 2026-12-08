package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalePresentation(t *testing.T) {
	for _, tc := range []struct{ in, out string }{
		{"STOPP", "STOP"}, {"Alle Phasen abgeschlossen | SIMULATION – synthetische Messwerte, kein Gerät verbunden", "All phases completed | SIMULATION – synthetic measurements, no device connected"},
		{"01 | Laden (Zyklus 1)", "01 | Charge (Cycle 1)"}, {"CLEAR (08) gesendet – warte auf Ah/Wh = 0 am Gerät", "CLEAR (08) sent – waiting for Ah/Wh = 0 on device"},
		{"Spannung    3,650 V", "Voltage    3,650 V"}, {"Entladen aktiv", "Discharging"}, {"Nennkapazität (volle Zellkapazität angenommen)", "Rated capacity (full cell capacity assumed)"},
	} {
		if got := displayFor("en", tc.in); got != tc.out {
			t.Errorf("%q: %q != %q", tc.in, got, tc.out)
		}
		if got := displayFor("de", tc.in); got != tc.in {
			t.Fatal(got)
		}
	}
	if got := displayFor("en", "LF280K_Entladen.csv"); got != "LF280K_Entladen.csv" {
		t.Fatal(got)
	}
}
func TestLocaleSettings(t *testing.T) {
	testDir(t)
	defer setLanguage("de")
	if e := saveLanguage("en"); e != nil {
		t.Fatal(e)
	}
	setLanguage("de")
	loadLanguage()
	if language() != "en" {
		t.Fatal(language())
	}
	if e := saveLanguage("de"); e != nil {
		t.Fatal(e)
	}
	loadLanguage()
	if language() != "de" {
		t.Fatal(language())
	}
}
func TestLocaleViewDoesNotMutate(t *testing.T) {
	c := &Controller{}
	if e := c.demoCycleN(1); e != nil {
		t.Fatal(e)
	}
	original := c.view(true)
	v := localizedView(original, "en")
	if v.State != "Finished" || v.Phases[0].Name != "Charge" || v.Results[0].Status != "Completed" {
		t.Fatalf("%s %s %s", v.State, v.Phases[0].Name, v.Results[0].Status)
	}
	if original.State != "Fertig" || original.Results[0].Status != "Abgeschlossen" || c.view(true).Phases[0].Name != original.Phases[0].Name {
		t.Fatal("mutated canonical data")
	}
	if v.Ah != original.Ah || v.Wh != original.Wh || v.Phases[0].Mode != original.Phases[0].Mode {
		t.Fatal("measurements changed")
	}
}
func TestLocaleWeb(t *testing.T) {
	c := &Controller{}
	if e := c.demoCycleN(1); e != nil {
		t.Fatal(e)
	}
	h := mobileHandler(c, "secret")
	for _, tc := range []struct{ url, want string }{{"/?lang=en", "Start authorized test"}, {"/?lang=de", "Freigegebenen Test starten"}, {"/api/v1/snapshot?lang=en", "Completed"}, {"/api/v1/snapshot?lang=de", "Abgeschlossen"}} {
		r := httptest.NewRequest("GET", tc.url, nil)
		r.RemoteAddr = "127.0.0.1:123"
		r.SetBasicAuth("battery", "secret")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 200 || !strings.Contains(w.Body.String(), tc.want) {
			t.Fatalf("%s: %d, missing %q", tc.url, w.Code, tc.want)
		}
		if strings.Contains(tc.url, "snapshot") {
			var v View
			if e := json.Unmarshal(w.Body.Bytes(), &v); e != nil || len(v.Results) == 0 {
				t.Fatal(e)
			}
		}
	}
}
func TestLocalePDF(t *testing.T) {
	defer setLanguage("de")
	r := reportFixture(t)
	r.Cell.Notes = "User note: Laden stays literal."
	d := t.TempDir()
	for _, lang := range []string{"de", "en"} {
		setLanguage(lang)
		path := filepath.Join(d, lang+".pdf")
		if e := saveReportPDF(path, r); e != nil {
			t.Fatal(e)
		}
		b, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		s := string(b)
		want := "Zyklus"
		if lang == "en" {
			want = "Cycle overview"
			if !strings.Contains(s, "Completed") || !strings.Contains(s, "Test report") {
				t.Fatal("English labels missing")
			}
		}
		if !strings.Contains(s, want) || !strings.Contains(s, "User note: Laden stays literal.") {
			t.Fatal("report or user text missing")
		}
		if strings.Contains(s, "%!") {
			t.Fatal("broken format")
		}
	}
}
