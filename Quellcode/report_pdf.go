package main

import (
	"bytes"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Native, dependency-free vector PDF output. Standard PDF fonts / WinAnsi.
type pdfPage struct{ bytes.Buffer }

func (p *pdfPage) cmd(f string, a ...any) { fmt.Fprintf(&p.Buffer, f+"\n", a...) }
func pdfText(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch r {
		case '–', '—':
			r = '-'
		case '→':
			b.WriteString("->")
			continue
		case '•':
			r = '*'
		case '\n', '\r', '\t':
			r = ' '
		}
		if r < 32 || r > 255 {
			r = '?'
		}
		if r == '(' || r == ')' || r == '\\' {
			b.WriteByte('\\')
		}
		if r > 126 {
			fmt.Fprintf(&b, "\\%03o", r)
		} else {
			b.WriteByte(byte(r))
		}
	}
	return b.String()
}
func (p *pdfPage) text(x, y, size float64, bold bool, s string) {
	f := "F1"
	if bold {
		f = "F2"
	}
	p.cmd("0.10 0.16 0.23 rg BT /%s %.1f Tf 1 0 0 1 %.2f %.2f Tm (%s) Tj ET", f, size, x, y, pdfText(s))
}
func (p *pdfPage) rect(x, y, w, h float64, col string) {
	p.cmd("%s rg %.2f %.2f %.2f %.2f re f", col, x, y, w, h)
}
func (p *pdfPage) line(x, y, x2, y2 float64, col string, width float64) {
	p.cmd("%s RG %.2f w %.2f %.2f m %.2f %.2f l S", col, width, x, y, x2, y2)
}
func clipped(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n-3]) + "..."
	}
	return s
}
func wrapped(s string, n int) []string {
	r := []rune(s)
	out := []string{}
	for len(r) > n {
		k := n
		for k > n/2 && r[k] != ' ' {
			k--
		}
		if k <= n/2 {
			k = n
		}
		out = append(out, string(r[:k]))
		r = r[k:]
		for len(r) > 0 && r[0] == ' ' {
			r = r[1:]
		}
	}
	return append(out, string(r))
}
func head(r CellReport, title string) *pdfPage {
	p := &pdfPage{}
	p.rect(0, 780, 595, 62, "0.91 0.95 0.98")
	p.text(36, 813, 19, true, "MadPlayer's BatteryLab "+appVersion)
	p.text(36, 792, 11, false, title)
	if r.Demo {
		p.text(410, 813, 10, true, "DEMO / IMPORT")
	}
	return p
}
func footer(p *pdfPage, n, total int) {
	p.line(36, 48, 559, 48, "0.75 0.81 0.86", .6)
	p.text(36, 32, 8, false, tr("BatteryLab | Messbericht, kein akkreditiertes Prüfzertifikat"))
	p.text(505, 32, 8, false, fmt.Sprintf("%d / %d", n, total))
	p.text(36, 19, 8, false, tr("Freiwillige Unterstützung: ")+supportURL)
}
func pdfValue(v *float64) string {
	if v == nil {
		return "-"
	}
	return fmt.Sprintf("%.3f", *v)
}
func (p *pdfPage) plot(points []Point, x, y, w, h float64, title, left, right string, val func(Point) (float64, float64), axes ...GraphAxes) {
	p.text(x, y+h+23, 12, true, title)
	p.text(x+20, y+h+8, 9, false, left)
	p.text(x+w-95, y+h+8, 9, false, right)
	if len(points) == 0 {
		p.text(x+10, y+h/2, 11, false, tr("Keine Messpunkte"))
		return
	}
	x0 := points[0].T
	xmax := math.Max(1, points[len(points)-1].T-x0)
	lmax, rmax := .001, .001
	for _, q := range points {
		a, b := val(q)
		lmax = math.Max(lmax, a)
		rmax = math.Max(rmax, b)
	}
	nice := func(v float64) float64 {
		power := math.Pow(10, math.Floor(math.Log10(v)))
		return math.Ceil(v/power) * power
	}
	lmax = nice(lmax)
	rmax = nice(rmax)
	lmin := 0.
	if len(axes) > 0 {
		lmin, lmax, rmax = axes[0].VMin, axes[0].VMax, axes[0].AMax
	}
	p.rect(x, y, w, h, "0.97 0.98 0.99")
	for i := 0; i <= 5; i++ {
		f := float64(i) / 5
		yy := y + h*f
		xx := x + w*f
		p.line(x, yy, x+w, yy, "0.83 0.87 0.9", .4)
		p.line(xx, y, xx, y+h, "0.83 0.87 0.9", .4)
		p.text(x-31, yy-3, 8, false, fmt.Sprintf("%.3g", lmin+f*(lmax-lmin)))
		p.text(x+w+5, yy-3, 8, false, fmt.Sprintf("%.3g", f*rmax))
		unit, div := "min", 60.
		if xmax >= 3600 {
			unit, div = "h", 3600
		}
		p.text(xx-12, y-13, 8, false, fmt.Sprintf("%.1f", f*xmax/div))
		if i == 5 {
			p.text(x+w/2-12, y-27, 8, false, tr("Zeit (")+unit+")")
		}
	}
	data := sampleGraph(points, x0, 3500, true)
	for k, col := range []string{"0.04 0.47 0.29", "0.77 0.19 0.22"} {
		p.cmd("%s RG 1.3 w", col)
		for i, q := range data {
			a, b := val(q)
			v, mn, m := a, lmin, lmax
			if k == 1 {
				v, mn, m = b, 0, rmax
			}
			op := "l"
			if i == 0 {
				op = "m"
			}
			p.cmd("%.2f %.2f %s", x+w*q.T/xmax, y+h*math.Max(0, math.Min(1, (v-mn)/(m-mn))), op)
		}
		p.cmd("S")
	}
	p.line(x, y, x+w, y, "0.2 0.3 0.4", .8)
	p.line(x, y, x, y+h, "0.2 0.3 0.4", .8)
	p.line(x+w, y, x+w, y+h, "0.2 0.3 0.4", .8)
	p.line(x+3, y+h+12, x+16, y+h+12, "0.04 0.47 0.29", 1.4)
	p.line(x+w-110, y+h+12, x+w-99, y+h+12, "0.77 0.19 0.22", 1.4)
}
func reportPages(r CellReport) []*pdfPage {
	p := head(r, tr("Prüfbericht | Zelle und Kapazitätsvergleich"))
	pages := []*pdfPage{p}
	y := 755.
	name := tr("Nicht ausgewählt")
	if r.Cell.Profile.valid() {
		name = r.Cell.Profile.Name
	}
	p.text(36, y, 16, true, clipped(name, 55))
	y -= 21
	p.text(36, y, 10, false, display("Zell-ID: ")+clipped(r.Cell.CellID, 75))
	y -= 16
	start := tr("unbekannt")
	if !r.Started.IsZero() {
		start = r.Started.Format("02.01.2006 15:04:05")
	}
	p.text(36, y, 10, false, display("Messbeginn: ")+start+"  |  Status: "+clipped(display(r.State), 36))
	y -= 16
	p.text(36, y, 10, false, display("Erstellt: ")+r.Created.Format("02.01.2006 15:04:05"))
	y -= 17
	if r.Cell.Profile.valid() {
		p.text(36, y, 10, false, fmt.Sprintf(display("Nennwerte: %.3g Ah | %.3f V | %.1f Wh (Ah x V)"), r.Cell.Profile.Ah, r.Cell.Profile.V, r.Cell.Profile.Ah*r.Cell.Profile.V))
		y -= 17
		if r.Plan.DischargeA > 0 {
			p.text(36, y, 9, false, fmt.Sprintf(display("Ideale CC-Entladezeit bei %.1f A: %.2f h (Nenn-Ah / A)"), r.Plan.DischargeA, r.Cell.Profile.Ah/r.Plan.DischargeA))
			y -= 14
		}
	}
	for _, s := range wrapped(display("Notiz / Temperatur: ")+r.Cell.Notes, 95) {
		p.text(36, y, 9, false, s)
		y -= 12
	}
	if r.Cell.ReferenceAh > 0 {
		for _, s := range wrapped(fmt.Sprintf(display("Neuzell-Referenz: %.3f Ah | %s"), r.Cell.ReferenceAh, r.Cell.Reference), 95) {
			p.text(36, y, 9, false, s)
			y -= 12
		}
	}
	y -= 10
	p.rect(36, y-77, 523, 78, "0.94 0.97 0.96")
	p.text(47, y-15, 11, true, tr("Letzte abgeschlossene Entladung"))
	if d, ok := lastDischarge(r); ok {
		p.text(47, y-37, 17, true, fmt.Sprintf("%.3f Ah / %.3f Wh", d.Ah, d.Wh))
		p.text(47, y-57, 10, false, display("Kapazität / Nennwert: ")+ratio(d.Ah, r.Cell.Profile.Ah)+display("   |   / Neuzell-Referenz: ")+ratio(d.Ah, r.Cell.ReferenceAh))
	} else {
		p.text(47, y-40, 11, false, tr("Keine abgeschlossene Entladung verfügbar"))
	}
	y -= 96
	for _, s := range []string{tr("Kapazitätsverhältnis ist kein vollständiger SOH-Nachweis."), tr("Vergleich nur bei vergleichbarer Vorladung, Temperatur, Strom und Grenzspannung."), tr("Einzelentladung ohne belegte Vorladung kann die Kapazität unterschätzen."), tr("Nennenergie ist rechnerisch; Messenergie ist integriert. Profile ändern keine Sollwerte.")} {
		p.text(36, y, 9, false, s)
		y -= 14
	}
	y -= 8
	p.text(36, y, 12, true, tr("Zyklusübersicht"))
	y -= 19
	cols := []float64{39, 77, 184, 233, 282, 341, 406, 462}
	titles := []string{tr("Nr."), "Phase", "Start V", tr("Ende V"), "Ah", "Wh", tr("Nenn %"), "Status"}
	rowHeader := func() {
		p.rect(36, y-6, 523, 19, "0.89 0.93 0.96")
		for j, s := range titles {
			p.text(cols[j], y, 8, true, s)
		}
		y -= 21
	}
	rowHeader()
	for i, x := range r.Results {
		if y < 77 {
			p = head(r, tr("Zyklusübersicht | Fortsetzung"))
			pages = append(pages, p)
			y = 752
			rowHeader()
		}
		if i%2 == 0 {
			p.rect(36, y-5, 523, 16, "0.96 0.97 0.98")
		}
		rat := "-"
		if completeDischarge(x) {
			rat = ratio(x.Ah, r.Cell.Profile.Ah)
		}
		vals := []string{fmt.Sprint(x.Phase.Round), clipped(display(x.Phase.Name), 21), pdfValue(x.StartV), pdfValue(x.EndV), fmt.Sprintf("%.3f", x.Ah), fmt.Sprintf("%.2f", x.Wh), rat, clipped(display(x.Status), 17)}
		for j, s := range vals {
			p.text(cols[j], y, 8, false, s)
		}
		y -= 18
	}
	if len(r.Results) == 0 {
		p.text(36, y, 10, false, tr("Keine bestätigten Phasenergebnisse (z. B. Monitor/CSV-Import)."))
	}
	p = head(r, tr("Gesamtverlauf | Spannung, Strom, Kapazität und Energie"))
	pages = append(pages, p)
	p.text(36, 754, 10, false, tr("Strom als Betrag; Phasenwerte für Ah und Wh beginnen je Phase neu."))
	p.plot(r.Points, 70, 455, 455, 244, tr("Spannung und Strom"), tr("Volt (grün)"), tr("Ampere (rot)"), func(q Point) (float64, float64) { return q.V, math.Abs(q.A) }, graphAxes(r.Points, r.Plan, r.Phases, -1))
	p.plot(r.Points, 70, 105, 455, 244, tr("Kapazität und Energie"), tr("Ah (grün)"), tr("Wh (rot)"), func(q Point) (float64, float64) { return q.Ah, q.Wh })
	// Group in one pass so long multi-cycle recordings don't scan all points for each page.
	groups := make([][]Point, len(r.Phases))
	for _, q := range r.Points {
		if q.Phase >= 0 && q.Phase < len(groups) {
			groups[q.Phase] = append(groups[q.Phase], q)
		}
	}
	for i, ph := range r.Phases {
		if len(groups[i]) == 0 {
			continue
		}
		p = head(r, display(phaseLabel(ph, i)))
		pages = append(pages, p)
		p.text(36, 754, 11, true, fmt.Sprintf(display("Soll: %.2f V / %.1f A | Endstrom %.1f A"), ph.V, ph.A, ph.End))
		if i < len(r.Results) {
			x := r.Results[i]
			p.text(36, 734, 10, false, fmt.Sprintf(display("Start %s V | Ende %s V | %.3f Ah | %.3f Wh | %s"), pdfValue(x.StartV), pdfValue(x.EndV), x.Ah, x.Wh, display(x.Status)))
			p.text(36, 719, 9, false, display("Dauer: ")+x.Duration.Round(time.Second).String())
			if completeDischarge(x) {
				p.text(36, 704, 9, false, display("Nennwert: ")+ratio(x.Ah, r.Cell.Profile.Ah)+display(" | Neuzell-Referenz: ")+ratio(x.Ah, r.Cell.ReferenceAh))
				if !prechargeKnown(r.Results, i) {
					p.text(36, 690, 9, false, tr("Vorladung durch BatteryLab nicht belegt"))
				}
			}
		}
		p.plot(groups[i], 70, 410, 455, 235, tr("Spannung und Strom"), tr("Volt (grün)"), tr("Ampere (rot)"), func(q Point) (float64, float64) { return q.V, math.Abs(q.A) }, graphAxes(groups[i], r.Plan, r.Phases, i))
		p.plot(groups[i], 70, 87, 455, 235, tr("Kapazität und Energie"), tr("Ah (grün)"), tr("Wh (rot)"), func(q Point) (float64, float64) { return q.Ah, q.Wh })
	}
	for i, p := range pages {
		footer(p, i+1, len(pages))
	}
	return pages
}
func saveReportPDF(path string, r CellReport) error {
	if len(r.Points) == 0 {
		return fmt.Errorf("Keine Messkurven")
	}
	pages := reportPages(r)
	objs := []string{"<< /Type /Catalog /Pages 2 0 R >>", "", "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>", "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold /Encoding /WinAnsiEncoding >>"}
	var kids strings.Builder
	for _, p := range pages {
		pid := len(objs) + 1
		fmt.Fprintf(&kids, "%d 0 R ", pid)
		objs = append(objs, fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources << /Font << /F1 3 0 R /F2 4 0 R >> >> /Contents %d 0 R /Annots [<< /Type /Annot /Subtype /Link /Rect [36 16 350 28] /Border [0 0 0] /A << /S /URI /URI (%s) >> >>] >>", pid+1, pdfText(supportURL)), fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", p.Len(), p.String()))
	}
	objs[1] = fmt.Sprintf("<< /Type /Pages /Count %d /Kids [%s] >>", len(pages), kids.String())
	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")
	offsets := []int{0}
	for i, o := range objs {
		offsets = append(offsets, b.Len())
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(offsets))
	for _, o := range offsets[1:] {
		fmt.Fprintf(&b, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets), xref)
	// Keep incomplete files out of the report archive if writing fails.
	f, err := os.CreateTemp(filepath.Dir(path), ".bl-pdf-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(b.Bytes())
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
