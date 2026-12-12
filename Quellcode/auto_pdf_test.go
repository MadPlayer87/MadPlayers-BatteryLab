package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func startPDFTest(t *testing.T, mode string) *Controller {
	t.Helper()
	testDir(t)
	c := testResetController()
	c.add(rsample(0, 0))
	if err := c.start(Plan{50, 3.65, 5, 50, 2.5, 0, 48, 1}, mode); err != nil {
		t.Fatal(err)
	}
	return c
}
func autoPDFPath(c *Controller) string {
	return strings.TrimSuffix(c.path, ".csv") + "_Pruefbericht.pdf"
}
func assertNoAutoPDF(t *testing.T, c *Controller) {
	t.Helper()
	if _, err := os.Stat(autoPDFPath(c)); !os.IsNotExist(err) {
		t.Fatalf("unexpected PDF: %v", err)
	}
}
func assertAutoPDF(t *testing.T, c *Controller, state string) []byte {
	t.Helper()
	path := autoPDFPath(c)
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(b, []byte("%PDF-1.4")) || !bytes.Contains(b, []byte("%%EOF")) || !bytes.Contains(b, []byte("Status: "+state)) {
		t.Fatal("invalid PDF or wrong test status")
	}
	r, err := loadReport(strings.TrimSuffix(path, ".pdf") + ".json")
	if err != nil || r.State != state || len(r.Points) == 0 {
		t.Fatal(r.State, err)
	}
	if !strings.Contains(c.view(false).Note, "PDF-Prüfbericht automatisch gespeichert") {
		t.Fatal(c.view(false).Note)
	}
	return b
}
func TestAutoPDFCompletion(t *testing.T) {
	for _, mode := range []string{"charge", "discharge", "cycle"} {
		t.Run(mode, func(t *testing.T) {
			c := startPDFTest(t, mode)
			now := c.e.Started
			s := rsample(0, 0)
			for i := 0; c.e.Running && i < 100; i++ {
				assertNoAutoPDF(t, c)
				now = now.Add(time.Second)
				s.At = now
				p := c.e.Phases[c.e.Index]
				s.SetA = p.A
				s.SetV = p.V
				switch c.e.State {
				case "Ruhepause", "Stoppbestätigung":
					s.Mode = 0
					s.A = 0
				case "Startbestätigung":
					s.V = 3.18
					s.A = p.A
					if p.Mode == "charge" {
						s.Mode = 12
					} else {
						s.Mode = 10
					}
				default:
					if p.Mode == "charge" {
						s.Mode = 12
						s.V = p.V
						s.A = p.End
					} else {
						s.Mode = 10
						s.V = p.V
						s.A = p.A
					}
				}
				c.add(s)
				if c.e.Running {
					c.e.tick(now, c.send)
				}
			}
			if c.e.State != "Fertig" {
				t.Fatal(c.e.State, c.e.Note)
			}
			b := assertAutoPDF(t, c, "Fertig")
			c.closeLog()
			c.add(zeroSample())
			b2, err := os.ReadFile(autoPDFPath(c))
			if err != nil || !bytes.Equal(b, b2) {
				t.Fatal("PDF changed after completion", err)
			}
			if err := c.archiveLocked(); err != nil {
				t.Fatal(err)
			}
			matches, _ := filepath.Glob(filepath.Join(filepath.Dir(c.path), "*.pdf"))
			if len(matches) != 1 {
				t.Fatal(matches)
			}
		})
	}
}
func TestAutoPDFAbortAndError(t *testing.T) {
	t.Run("abort", func(t *testing.T) {
		c := startPDFTest(t, "discharge")
		s := rsample(10, 50)
		s.At = c.e.Started.Add(time.Second)
		c.add(s)
		assertNoAutoPDF(t, c)
		if err := c.stop(); err != nil {
			t.Fatal(err)
		}
		assertAutoPDF(t, c, "Abbruch")
	})
	t.Run("disconnect", func(t *testing.T) {
		c := startPDFTest(t, "discharge")
		s := rsample(10, 50)
		s.At = c.e.Started.Add(time.Second)
		c.add(s)
		c.disconnect()
		assertAutoPDF(t, c, "Abbruch")
	})
	t.Run("write error", func(t *testing.T) {
		c := startPDFTest(t, "discharge")
		s := rsample(10, 50)
		s.At = c.e.Started.Add(time.Second)
		c.add(s)
		if err := os.Mkdir(autoPDFPath(c), 0700); err != nil {
			t.Fatal(err)
		}
		if err := c.stop(); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(c.view(false).Note, "Automatischer PDF-Export fehlgeschlagen") {
			t.Fatal(c.view(false).Note)
		}
		if _, err := loadReport(strings.TrimSuffix(autoPDFPath(c), ".pdf") + ".json"); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("no samples", func(t *testing.T) {
		c := startPDFTest(t, "charge")
		if err := c.stop(); err != nil {
			t.Fatal(err)
		}
		assertNoAutoPDF(t, c)
	})
	t.Run("monitor and demo", func(t *testing.T) {
		testDir(t)
		c := testResetController()
		addObservedDischarge(c)
		if err := c.archiveLocked(); err != nil {
			t.Fatal(err)
		}
		c.p = nil
		if err := c.demoCycle(); err != nil {
			t.Fatal(err)
		}
		if err := c.archiveLocked(); err != nil {
			t.Fatal(err)
		}
		dir, _ := measurementDir()
		matches, _ := filepath.Glob(filepath.Join(dir, "*.pdf"))
		if len(matches) != 0 {
			t.Fatal(matches)
		}
	})
}
