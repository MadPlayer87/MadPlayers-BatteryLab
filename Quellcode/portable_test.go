package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPortableMeasurementDirectory(t *testing.T) {
	testDir(t)
	exe, err := measurementExecutable()
	if err != nil {
		t.Fatal(err)
	}
	dir, err := ensureMeasurementDir()
	if err != nil || dir != filepath.Join(filepath.Dir(exe), measurementFolder, time.Now().Format("2006"), time.Now().Format("01"), time.Now().Format("02")) || dir == dataDir() {
		t.Fatal(dir, err)
	}
	// Starting via a shortcut with a different working directory must not change the path.
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	other := t.TempDir()
	if err = os.Chdir(other); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(cwd)
	dir2, err := measurementDir()
	if err != nil || dir2 != dir {
		t.Fatal(dir2, err)
	}
	c := testResetController()
	c.add(rsample(0, 0))
	if err := c.start(Plan{50, 3.65, 5, 50, 2.5, 0, 48, 1}, "discharge"); err != nil {
		t.Fatal(err)
	}
	defer c.closeLog()
	if filepath.Dir(c.path) != dir {
		t.Fatal(c.path)
	}
	if _, err := os.Stat(c.path); err != nil {
		t.Fatal(err)
	}
}

func TestPortableMeasurementPathFailure(t *testing.T) {
	testDir(t)
	c := testResetController()
	c.add(rsample(0, 0))
	measurementExecutable = func() (string, error) { return "", errors.New("path unavailable") }
	if _, err := ensureMeasurementDir(); err == nil {
		t.Fatal("missing error")
	}
	if err := c.start(Plan{50, 3.65, 5, 50, 2.5, 0, 48, 1}, "discharge"); err == nil || len(c.p.(*resetPort).sent) != 0 {
		t.Fatal("start permitted without log", err)
	}
	measurementExecutable = func() (string, error) { return "relative.exe", nil }
	if _, err := measurementDir(); err == nil {
		t.Fatal("relative path permitted")
	}
	// A file in place of a directory reliably simulates an unusable storage path.
	blocker := filepath.Join(t.TempDir(), "blocked")
	if err := os.WriteFile(blocker, []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	measurementExecutable = func() (string, error) { return filepath.Join(blocker, "BatteryLab.exe"), nil }
	if err := c.start(Plan{50, 3.65, 5, 50, 2.5, 0, 48, 1}, "discharge"); err == nil || len(c.p.(*resetPort).sent) != 0 {
		t.Fatal("start permitted with unwritable path", err)
	}
}

func TestETASummaryAndGraphLayout(t *testing.T) {
	if etaSummary(PhaseETA{}) != "—" {
		t.Fatal("unknown time must remain unknown")
	}
	end := time.Date(2026, 12, 6, 23, 36, 0, 0, time.Local)
	text := etaSummary(PhaseETA{Known: true, End: end, RemainingSeconds: 16560})
	if !strings.Contains(text, "06.12. 23:36") || !strings.Contains(text, "4h 36m") {
		t.Fatal(text)
	}
	if screenGraphTop <= phaseNavY+27 || phaseNavY < 246 {
		t.Fatal("graph overlaps controls")
	}
	for _, size := range [][2]int{{1100, 880}, {1400, 950}, {1920, 1080}} {
		for _, combined := range []bool{false, true} {
			for _, p := range screenPanels(size[0], size[1], combined) {
				if _, ok := p.plot(combined); !ok || p.y < screenGraphTop || p.y+p.h > size[1]-153 {
					t.Fatal(size, p)
				}
			}
		}
	}
}

func TestDatedMeasurementFolders(t *testing.T) {
	testDir(t)
	old := measurementNow
	t.Cleanup(func() { measurementNow = old })
	n := time.Date(2026, 12, 31, 23, 59, 59, 0, time.Local)
	measurementNow = func() time.Time { return n }
	a, e := ensureMeasurementDir()
	if e != nil {
		t.Fatal(e)
	}
	b, e := ensureMeasurementDir()
	if e != nil || a != b {
		t.Fatal(a, b, e)
	}
	n = n.Add(2 * time.Second)
	c, e := ensureMeasurementDir()
	if e != nil || c == a || !strings.HasSuffix(c, filepath.Join("2027", "01", "01")) {
		t.Fatal(c, e)
	}
	for _, d := range []string{a, c} {
		if s, e := os.Stat(d); e != nil || !s.IsDir() {
			t.Fatal(d, e)
		}
	}
	for _, d := range []string{a, c, filepath.Dir(filepath.Dir(filepath.Dir(filepath.Dir(a))))} {
		if e := os.WriteFile(filepath.Join(d, "x_Zyklus_Pruefbericht.json"), []byte("{}"), 0600); e != nil {
			t.Fatal(e)
		}
	}
	root, _ := measurementRoot()
	f, e := historyFiles(root)
	if e != nil || len(f) != 3 {
		t.Fatal(f, e)
	}
}
