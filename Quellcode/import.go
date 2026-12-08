package main

import (
	"bytes"
	"encoding/binary"
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf16"
)

func decodeText(b []byte) string {
	if len(b) >= 2 && ((b[0] == 255 && b[1] == 254) || (b[0] == 254 && b[1] == 255)) {
		var order binary.ByteOrder = binary.LittleEndian
		if b[0] == 254 {
			order = binary.BigEndian
		}
		u := []uint16{}
		for i := 2; i+1 < len(b); i += 2 {
			u = append(u, order.Uint16(b[i:i+2]))
		}
		return string(utf16.Decode(u))
	}
	return strings.TrimPrefix(string(b), "\ufeff")
}
func parseNumber(x string) (float64, error) {
	v, err := strconv.ParseFloat(strings.ReplaceAll(strings.TrimSpace(x), ",", "."), 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, fmt.Errorf("Ungültiger Zahlenwert %q", x)
	}
	return v, nil
}
func importPoints(b []byte) (Engine, error) {
	s := decodeText(b)
	e := Engine{State: "CSV-Import", Note: "Importierte Daten – keine Live-Messung"}
	if strings.Contains(strings.ToLower(s), "time(s)") {
		started := false
		for _, line := range strings.Split(s, "\n") {
			if strings.Contains(strings.ToLower(line), "time(s)") {
				started = true
				continue
			}
			if !started {
				continue
			}
			f := strings.Split(strings.TrimSpace(line), "\t")
			if len(f) != 3 {
				continue
			}
			t, te := parseNumber(f[0])
			a, ae := parseNumber(f[1])
			v, ve := parseNumber(f[2])
			if te == nil && ae == nil && ve == nil && t >= 0 && v >= 0 {
				p := Point{t, v, a, 0, 0, -1}
				if n := len(e.Points); n > 0 {
					prev := e.Points[n-1]
					dt := (t - prev.T) / 3600
					if dt < 0 {
						return e, fmt.Errorf("Zeitachse ist nicht aufsteigend")
					}
					p.Ah = prev.Ah + (math.Abs(a)+math.Abs(prev.A))*.5*dt
					p.Wh = prev.Wh + (math.Abs(a*v)+math.Abs(prev.A*prev.V))*.5*dt
				}
				e.Points = append(e.Points, p)
			}
		}
		e.Note = "Original-CSV: Ah/Wh aus Zeitreihe integriert; Stromrichtung wie in Datei"
	} else {
		r := csv.NewReader(bytes.NewBufferString(s))
		r.Comma = ';'
		r.FieldsPerRecord = -1
		h, err := r.Read()
		if err != nil {
			return e, err
		}
		idx := map[string]int{}
		for i, k := range h {
			idx[strings.TrimSpace(k)] = i
		}
		for _, k := range []string{"Sekunden", "Spannung_V", "Strom_A_signiert", "Phase_Ah", "Phase_Wh"} {
			if _, ok := idx[k]; !ok {
				return e, fmt.Errorf("CSV-Spalte fehlt: %s", k)
			}
		}
		lastName := ""
		phase := -1
		for {
			row, err := r.Read()
			if err == io.EOF {
				break
			}
			if err != nil {
				return e, err
			}
			vals := []float64{}
			for _, k := range []string{"Sekunden", "Spannung_V", "Strom_A_signiert", "Phase_Ah", "Phase_Wh"} {
				i := idx[k]
				if i >= len(row) {
					return e, fmt.Errorf("Unvollständige CSV-Zeile")
				}
				v, err := parseNumber(row[i])
				if err != nil {
					return e, err
				}
				vals = append(vals, v)
			}
			if len(e.Points) > 0 && vals[0] < e.Points[len(e.Points)-1].T {
				return e, fmt.Errorf("Zeitachse ist nicht aufsteigend")
			}
			name := ""
			if i, ok := idx["Phase"]; ok && i < len(row) {
				name = row[i]
			}
			if i, ok := idx["Zyklus"]; ok && i < len(row) {
				name = row[i] + " " + name
			}
			mode := ""
			if strings.Contains(name, "Entladen") {
				mode = "discharge"
			} else if strings.Contains(name, "Laden") || strings.Contains(name, "Wiederaufladen") {
				mode = "charge"
			}
			if mode == "" {
				phase = -1
			} else if name != lastName || phase < 0 {
				phase = len(e.Phases)
				round := 1
				display := name
				if parts := strings.SplitN(name, " ", 2); len(parts) == 2 {
					if n, err := strconv.Atoi(parts[0]); err == nil && n > 0 {
						round = n
						display = parts[1]
					}
				}
				e.Phases = append(e.Phases, Phase{Name: display, Mode: mode, Round: round})
			}
			lastName = name
			e.Points = append(e.Points, Point{vals[0], vals[1], vals[2], vals[3], vals[4], phase})
		}
	}
	if len(e.Points) == 0 {
		return e, fmt.Errorf("Keine Messwerte gefunden")
	}
	p := e.Points[len(e.Points)-1]
	mode := byte(0)
	if p.A < 0 {
		mode = 10
	} else if p.A > 0 {
		mode = 12
	}
	e.Latest = &Sample{V: p.V, A: math.Abs(p.A), Mode: mode, Ah: p.Ah, Wh: p.Wh}
	e.Ah = p.Ah
	e.Wh = p.Wh
	return e, nil
}
func (c *Controller) importFile(path string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.p != nil {
		return fmt.Errorf("Zuerst Gerät trennen")
	}
	fi, err := os.Stat(path)
	if err != nil {
		return err
	}
	if fi.Size() > 256*1024*1024 {
		return fmt.Errorf("Import auf 256 MB begrenzt")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	e, err := importPoints(b)
	if err != nil {
		return err
	}
	c.e = e
	c.testCell = c.nextCell
	c.last = e.Latest
	c.demo = true
	c.liveReset = false
	c.note = "Import: " + filepath.Base(path)
	c.path = path
	return nil
}
