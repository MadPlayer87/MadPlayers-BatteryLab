package main

import (
	"encoding/csv"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// Only the primary, automatically generated real-run archive is counted.
// CLEAR/Export copies and demo/import files are intentionally excluded.
func exportHistory(dir, path string) (int, int, error) {
	files, e := historyFiles(dir)
	if e != nil {
		return 0, 0, e
	}
	if len(files) == 0 {
		return 0, 0, fmt.Errorf("Noch keine automatisch archivierten Tests aus Version 1.7")
	}
	f, e := os.Create(path)
	if e != nil {
		return 0, 0, e
	}
	defer f.Close()
	_, _ = f.Write([]byte{0xef, 0xbb, 0xbf})
	w := csv.NewWriter(f)
	w.Comma = ';'
	w.Write([]string{"Messbeginn", "Zelltyp", "Zell-ID", "Nenn_Ah", "Nenn_V", "Nenn_Wh", "Zyklus", "Phase", "Status", "Ah", "Wh", "Nenn_Prozent", "Referenz_Ah", "Referenz_Prozent", "Referenz_Beschreibung", "Vorladung_belegt", "Start_V", "End_V", "Dauer_s", "Soll_A", "Soll_V", "End_A", "Notiz", "Berichtsdatei"})
	count, skipped := 0, 0
	for _, p := range files {
		r, e := loadReport(p)
		if e != nil {
			skipped++
			continue
		}
		if r.Demo {
			continue
		}
		for i, x := range r.Results {
			nom, ref := "", ""
			if completeDischarge(x) {
				if r.Cell.Profile.valid() {
					nom = num(100*x.Ah/r.Cell.Profile.Ah, 2)
				}
				if r.Cell.ReferenceAh > 0 {
					ref = num(100*x.Ah/r.Cell.ReferenceAh, 2)
				}
			}
			na, nv, nw, ra := "", "", "", ""
			if r.Cell.Profile.valid() {
				na, nv, nw = num(r.Cell.Profile.Ah, 3), num(r.Cell.Profile.V, 3), num(r.Cell.Profile.Ah*r.Cell.Profile.V, 3)
			}
			if r.Cell.ReferenceAh > 0 {
				ra = num(r.Cell.ReferenceAh, 3)
			}
			pre := ""
			if x.Phase.Mode == "discharge" {
				pre = strconv.FormatBool(prechargeKnown(r.Results, i))
			}
			w.Write([]string{stamp(r.Started), csvSafe(r.Cell.Profile.Name), csvSafe(r.Cell.CellID), na, nv, nw, strconv.Itoa(x.Phase.Round), x.Phase.Name, x.Status, num(x.Ah, 6), num(x.Wh, 6), nom, ra, ref, csvSafe(r.Cell.Reference), pre, voltageCSV(x.StartV), voltageCSV(x.EndV), num(x.Duration.Seconds(), 3), num(x.Phase.A, 2), num(x.Phase.V, 2), num(x.Phase.End, 2), csvSafe(r.Cell.Notes), historyLabel(dir, p)})
			count++
		}
	}
	w.Flush()
	if e = w.Error(); e != nil {
		return count, skipped, e
	}
	return count, skipped, nil
}
func csvSafe(s string) string {
	t := strings.TrimSpace(s)
	if t != "" && strings.ContainsRune("=+-@", rune(t[0])) {
		return "'" + s
	}
	return s
}

// Scan all dated folders, plus legacy reports directly beside the EXE.
func historyFiles(dir string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && d.Type().IsRegular() && strings.HasSuffix(d.Name(), "_Zyklus_Pruefbericht.json") {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if filepath.Base(dir) == measurementFolder {
		old, err := filepath.Glob(filepath.Join(filepath.Dir(dir), "*_Zyklus_Pruefbericht.json"))
		if err != nil {
			return nil, err
		}
		files = append(files, old...)
	}
	sort.Slice(files, func(i, j int) bool { return filepath.Base(files[i]) < filepath.Base(files[j]) })
	return files, nil
}
func historyLabel(dir, path string) string {
	if s, e := filepath.Rel(dir, path); e == nil {
		return s
	}
	return filepath.Base(path)
}
