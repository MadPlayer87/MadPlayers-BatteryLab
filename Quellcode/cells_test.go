package main

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCatalog(t *testing.T) {
	ps := cellCatalog()
	if len(ps) < 50 {
		t.Fatal(len(ps))
	}
	for _, p := range ps {
		if !p.valid() {
			t.Fatal(p)
		}
	}
	for _, n := range []string{"EVE LF280K", "EVE MB31", "EVE LF206", "Lishen LP71173207 (272 Ah)", "LiFePO4 allgemein 214 Ah", "BYD (Modell offen) 100 Ah"} {
		found := false
		for _, p := range ps {
			if p.Name == n {
				found = true
			}
		}
		if !found {
			t.Fatal(n)
		}
	}
}
func TestCellSettings(t *testing.T) {
	testDir(t)
	s := CellSettings{Selected: CellSetup{Profile: CellProfile{"Eigene Zelle", 214, 3.2, "Benutzerprofil"}, CellID: "01", ReferenceAh: 220, Reference: "Neuzelle"}}
	s.Custom = []CellProfile{s.Selected.Profile}
	if e := saveCells(s); e != nil {
		t.Fatal(e)
	}
	if e := saveCells(s); e != nil {
		t.Fatal(e)
	}
	x := loadCells()
	if x.Selected != s.Selected || len(x.Custom) != 1 {
		t.Fatal(x)
	}
	s.Selected.Profile.Ah = math.NaN()
	if s.Selected.validate() == nil {
		t.Fatal("NaN")
	}
}
func TestCellRatios(t *testing.T) {
	if ratio(93, 100) != "93.0 %" || ratio(0, 0) != "-" || ratio(315, 314) != "100.3 %" {
		t.Fatal("ratio")
	}
	if completeDischarge(Result{Phase: Phase{Mode: "charge"}, Ah: 100, Status: "Abgeschlossen"}) || completeDischarge(Result{Phase: Phase{Mode: "discharge"}, Ah: 100, Status: "Abgebrochen"}) {
		t.Fatal("incorrect result eligibility")
	}
}
func reportFixture(t *testing.T) CellReport {
	e, err := simulate()
	if err != nil {
		t.Fatal(err)
	}
	return CellReport{Version: 1, Created: time.Now(), Started: e.Started, Cell: CellSetup{Profile: CellProfile{"BYD (Modell offen) 100 Ah", 100, 3.2, "Kapazitaetsprofil"}, CellID: "DEMO-001", Notes: "Synthetische Messwerte zur Vorschau; keine echte Zelle.", ReferenceAh: 100, Reference: "Synthetische Neuzell-Referenz"}, Plan: e.Plan, State: e.State, Demo: true, Phases: e.Phases, Results: e.Results, Points: e.Points}
}
func TestReportRoundtrip(t *testing.T) {
	r := reportFixture(t)
	d := t.TempDir()
	p := filepath.Join(d, "r.json")
	if e := writeJSON(p, r); e != nil {
		t.Fatal(e)
	}
	q, e := loadReport(p)
	if e != nil || len(q.Points) != len(r.Points) || q.Cell != r.Cell {
		t.Fatal(e)
	}
	if _, _, e = referenceFromReport(q); e == nil {
		t.Fatal("demo as real reference")
	}
	q.Demo = false
	if a, _, e := referenceFromReport(q); e != nil || a <= 0 {
		t.Fatal(a, e)
	}
	if e = saveReportPDF(filepath.Join(d, "r.pdf"), q); e != nil {
		t.Fatal(e)
	}
}
func TestProfileSnapshot(t *testing.T) {
	testDir(t)
	c := testResetController()
	a := CellSetup{Profile: cellCatalog()[0], CellID: "old"}
	b := CellSetup{Profile: cellCatalog()[1], CellID: "new"}
	c.nextCell = a
	c.last = &Sample{At: time.Now(), V: 3.2, Product: 10}
	if e := c.start(Plan{2, 3.65, .5, 2, 2.5, 0, 48, 1}, "cycle"); e != nil {
		t.Fatal(e)
	}
	if e := c.selectCell(b); e == nil {
		t.Fatal("running edit")
	}
	if e := c.stop(); e != nil {
		t.Fatal(e)
	}
	if e := c.selectCell(b); e != nil {
		t.Fatal(e)
	}
	if c.testCell != a || c.nextCell != b {
		t.Fatal("snapshot")
	}
}
func TestHistory(t *testing.T) {
	r := reportFixture(t)
	r.Demo = false
	d := t.TempDir()
	for _, n := range []string{"a_Zyklus_Pruefbericht.json", "b_Archiv_Pruefbericht.json"} {
		if e := writeJSON(filepath.Join(d, n), r); e != nil {
			t.Fatal(e)
		}
	}
	p := filepath.Join(d, "history.csv")
	n, skip, e := exportHistory(d, p)
	if e != nil || skip != 0 || n != 3 {
		t.Fatal(n, skip, e)
	}
	b, e := os.ReadFile(p)
	if e != nil || !strings.Contains(string(b), "Nenn_Prozent") {
		t.Fatal(e)
	}
}
func TestPDFExample(t *testing.T) {
	path := os.Getenv("BL_EXAMPLE_PDF")
	if path == "" {
		return
	}
	r := reportFixture(t) // Make the synthetic example's scales realistic without misrepresenting actual measurements.
	d, ok := lastDischarge(r)
	if !ok {
		t.Fatal("no demo discharge")
	}
	scale := 97.53 / d.Ah
	for i := range r.Points {
		r.Points[i].T *= scale
		r.Points[i].Ah *= scale
		r.Points[i].Wh *= scale
	}
	for i := range r.Results {
		r.Results[i].Ah *= scale
		r.Results[i].Wh *= scale
		r.Results[i].Duration = time.Duration(float64(r.Results[i].Duration) * scale)
	}
	r.Cell.Notes = "Synthetische Beispieldaten, zeitlich skaliert. Kein echter Zelltest."
	if e := saveReportPDF(path, r); e != nil {
		t.Fatal(e)
	}
}
