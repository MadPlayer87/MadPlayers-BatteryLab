package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type CellProfile struct {
	Name   string
	Ah, V  float64
	Source string
}
type CellSetup struct {
	Profile       CellProfile
	CellID, Notes string
	ReferenceAh   float64
	Reference     string
}
type CellSettings struct {
	Selected CellSetup
	Custom   []CellProfile
}

func cellCatalog() []CellProfile {
	eve := "EVE Energy Produktkatalog: https://www.evemall.eu/power-battery/prismatic-lfp-cell"
	out := []CellProfile{{"EVE LF100LA", 102, 3.2, eve}, {"EVE LF105", 105, 3.2, eve}, {"EVE LF202", 202, 3.22, eve}, {"EVE LF206", 206, 3.22, eve}, {"EVE LF218", 218, 3.22, eve}, {"EVE LF230", 230, 3.2, eve}, {"EVE LF234", 234, 3.22, eve}, {"EVE LF304", 304, 3.2, eve}, {"EVE MB30", 306, 3.2, eve}, {"EVE LF280K", 280, 3.2, "https://www.evemall.eu/selection-guide/eve-mb31-vs-mb30-vs-280k-v3-commercial-ess"}, {"EVE MB31", 314, 3.2, eve}, {"EVE LF324", 324, 3.22, eve}, {"Lishen LP71173207 (272 Ah)", 272, 3.2, "https://www.lifepo4cells.eu/de/cell/lishen-lp71173207-272ah-lifepo4-cell/"}, {"REPT 280 Ah", 280, 3.2, "https://www.reptbattero.com/de/battery-cell/"}, {"REPT 314 Ah", 314, 3.2, "https://www.reptbattero.com/de/battery-cell/"}, {"HiTHIUM 280 Ah", 280, 3.2, "https://de.hithium.com/products/cell.html?id=11"}, {"HiTHIUM 314 Ah", 314, 3.2, "https://de.hithium.com/products/cell.html?id=11"}, {"CATL 280 Ah", 280, 3.2, "Kapazitaetsklasse; genaue Modellnummer abgleichen"}, {"CATL 314 Ah", 314, 3.2, "Kapazitaetsklasse; genaue Modellnummer abgleichen"}}
	for _, group := range []struct {
		brand string
		caps  []float64
	}{{"LiFePO4 allgemein", []float64{50, 90, 100, 102, 105, 120, 150, 173, 200, 202, 206, 214, 218, 230, 272, 280, 300, 304, 306, 314, 320, 324}}, {"BYD (Modell offen)", []float64{100, 105, 200, 280, 314}}, {"CATL (Modell offen)", []float64{100, 105, 120, 206, 214, 230, 272, 302}}, {"Lishen (Modell offen)", []float64{100, 206, 280, 314}}, {"EVE (Modell offen)", []float64{100, 214, 304}}, {"CALB (Modell offen)", []float64{100, 200, 230, 280, 314}}, {"Gotion (Modell offen)", []float64{100, 105, 280, 314}}} {
		for _, a := range group.caps {
			out = append(out, CellProfile{fmt.Sprintf("%s %.0f Ah", group.brand, a), a, 3.2, "Manuelles Kapazitaetsprofil; keine Modell- oder Grenzwertbestaetigung"})
		}
	}
	return out
}
func finitePositive(x float64) bool { return x > 0 && !math.IsNaN(x) && !math.IsInf(x, 0) }
func (p CellProfile) valid() bool {
	return strings.TrimSpace(p.Name) != "" && len([]rune(p.Name)) <= 90 && finitePositive(p.Ah) && p.Ah <= 5000 && finitePositive(p.V) && p.V <= 5
}
func (s CellSetup) validate() error {
	if !s.Profile.valid() {
		return fmt.Errorf("Profil: Name, Nennkapazitaet > 0 bis 5000 Ah und Nennspannung > 0 bis 5 V erforderlich")
	}
	if s.ReferenceAh != 0 && (!finitePositive(s.ReferenceAh) || s.ReferenceAh > 5000 || strings.TrimSpace(s.Reference) == "") {
		return fmt.Errorf("Referenz: gueltige Ah und Beschreibung erforderlich")
	}
	if len([]rune(s.CellID)) > 80 || len([]rune(s.Notes)) > 240 || len([]rune(s.Reference)) > 180 {
		return fmt.Errorf("Zell-ID max. 80, Notiz 240, Referenz 180 Zeichen")
	}
	return nil
}
func profileFile() string { return filepath.Join(dataDir(), "Zellprofile.json") }
func loadCells() CellSettings {
	var s CellSettings
	b, e := os.ReadFile(profileFile())
	if e == nil {
		_ = json.Unmarshal(b, &s)
	}
	if s.Selected.validate() != nil {
		s.Selected = CellSetup{}
	}
	out := s.Custom[:0]
	for _, p := range s.Custom {
		if p.valid() {
			out = append(out, p)
		}
	}
	s.Custom = out
	return s
}
func saveCells(s CellSettings) error {
	if err := os.MkdirAll(dataDir(), 0700); err != nil {
		return err
	}
	return writeJSON(profileFile(), s)
}
func writeJSON(path string, value any) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".bl-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(value)
	if err == nil {
		err = f.Sync()
	}
	ce := f.Close()
	if err == nil {
		err = ce
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

type CellReport struct {
	Version             int
	Created, Started    time.Time
	Cell                CellSetup
	Plan                Plan
	State, Note, Source string
	Demo                bool
	Phases              []Phase
	Results             []Result
	Points              []Point
}

func (c *Controller) reportLocked() CellReport {
	p := c.e.Points
	if c.e.Started.IsZero() && !c.demo {
		p = c.monitor
	}
	return CellReport{Version: 1, Created: time.Now(), Started: c.e.Started, Cell: c.testCell, Plan: c.e.Plan, State: c.e.State, Note: c.e.Note, Source: filepath.Base(c.path), Demo: c.demo, Phases: c.e.Phases, Results: c.e.Results, Points: p}
}
func (c *Controller) report() (CellReport, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.e.Running || c.resetPending {
		return CellReport{}, fmt.Errorf("Bericht erst nach Testende / CLEAR erstellen")
	}
	r := c.reportLocked()
	if len(r.Points) == 0 {
		return r, fmt.Errorf("Keine Messkurven vorhanden")
	}
	r.Points = append([]Point(nil), r.Points...)
	r.Phases = append([]Phase(nil), r.Phases...)
	r.Results = append([]Result(nil), r.Results...)
	return r, nil
}
func (c *Controller) selectCell(s CellSetup) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.e.Running || c.resetPending {
		return fmt.Errorf("Profil waehrend eines Tests gesperrt")
	}
	c.webArm = nil
	c.nextCell = s
	return nil
}
func (c *Controller) archiveReportLocked(base string) error {
	r := c.reportLocked()
	if len(r.Points) == 0 || c.e.Running {
		return nil
	}
	return writeJSON(base+"_Pruefbericht.json", r)
}
func loadReport(path string) (CellReport, error) {
	var r CellReport
	f, e := os.Open(path)
	if e != nil {
		return r, e
	}
	defer f.Close()
	fi, e := f.Stat()
	if e != nil {
		return r, e
	}
	if fi.Size() > 256*1024*1024 {
		return r, fmt.Errorf("Berichtsdatei zu gross")
	}
	if e = json.NewDecoder(f).Decode(&r); e != nil {
		return r, e
	}
	if r.Version != 1 || len(r.Points) == 0 || len(r.Phases) > 41 || len(r.Results) > 41 {
		return r, fmt.Errorf("Keine gueltige BatteryLab-Berichtsdatei")
	}
	for i, p := range r.Points {
		if math.IsNaN(p.T) || math.IsInf(p.T, 0) || p.T < 0 || (i > 0 && p.T < r.Points[i-1].T) {
			return r, fmt.Errorf("Ungueltige Zeitachse")
		}
	}
	return r, nil
}
func ratio(ah, nom float64) string {
	if !finitePositive(nom) || ah < 0 || math.IsNaN(ah) || math.IsInf(ah, 0) {
		return "-"
	}
	return fmt.Sprintf("%.1f %%", 100*ah/nom)
}
func completeDischarge(r Result) bool {
	return r.Phase.Mode == "discharge" && r.Status == "Abgeschlossen" && finitePositive(r.Ah)
}
func lastDischarge(r CellReport) (Result, bool) {
	for i := len(r.Results) - 1; i >= 0; i-- {
		if completeDischarge(r.Results[i]) {
			return r.Results[i], true
		}
	}
	return Result{}, false
}
func referenceFromReport(r CellReport) (float64, string, error) {
	x, ok := lastDischarge(r)
	if r.Demo || !ok || !r.Cell.Profile.valid() {
		return 0, "", fmt.Errorf("Referenz benoetigt echten abgeschlossenen Entladetest mit Zellprofil")
	}
	return x.Ah, fmt.Sprintf("%s | %s | %.1f A / %.2f V | %s", r.Cell.Profile.Name, r.Cell.CellID, x.Phase.A, x.Phase.V, r.Started.Format("2006-01-02")), nil
}
func prechargeKnown(rs []Result, i int) bool {
	return i > 0 && rs[i-1].Phase.Mode == "charge" && rs[i-1].Status == "Abgeschlossen"
}
