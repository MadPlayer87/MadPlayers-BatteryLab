package main

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCSVExportImport(t *testing.T) {
	c := Controller{}
	if e := c.demoCycle(); e != nil {
		t.Fatal(e)
	}
	p := filepath.Join(t.TempDir(), "test.csv")
	if e := c.export(p); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	e2, e := importPoints(b)
	if e != nil {
		t.Fatal(e)
	}
	if len(e2.Points) != len(c.e.Points) || len(e2.Phases) != 3 || !strings.Contains(e2.Phases[2].Name, "Wiederaufladen") {
		t.Fatal(len(e2.Points), e2.Phases)
	}
}
func TestOriginalCSV(t *testing.T) {
	e, err := importPoints([]byte("Battery test\r\nTime(S)\tCurr(A)\tVol(V)\r\n0\t2,0\t3,2\r\n3600\t2,0\t3,2\r\n"))
	if err != nil || len(e.Points) != 2 || math.Abs(e.Ah-2) > .0001 || math.Abs(e.Wh-6.4) > .0001 {
		t.Fatal(e, err)
	}
}
