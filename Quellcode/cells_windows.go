//go:build windows

package main

import (
	"fmt"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

const (
	idCell = 140
	idPDF  = 141
)

var cellSettings CellSettings
var cellWin uintptr
var cellControls map[int]uintptr
var cellList []CellProfile
var cellCallback = syscall.NewCallback(cellWnd)

func cellGet(id int) string {
	h := cellControls[id]
	n := ccall(getlen, h)
	b := make([]uint16, n+2)
	ccall(gettext, h, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
	return syscall.UTF16ToString(b)
}
func cellSet(id int, s string) { ccall(settext, cellControls[id], ptr(s)) }
func cellChild(id int, cl, s string, x, y, w, h int, style uintptr) {
	if cl == "STATIC" || cl == "BUTTON" {
		s = tr(s)
	}
	a := ccall(create, 0, ptr(cl), ptr(s), 0x50000000|auxStyle(cl, style), uintptr(x), uintptr(y), uintptr(w), uintptr(h), cellWin, uintptr(id), inst, 0)
	cellControls[id] = a
	ccall(sendmsg, a, 0x30, font, 1)
	themeChild(a)
}
func cellLabel(id int, s string, x, y, w, h int)  { cellChild(id, "STATIC", s, x, y, w, h, 0) }
func cellEdit(id int, s string, x, y, w, h int)   { cellChild(id, "EDIT", s, x, y, w, h, 0x00810080) }
func cellButton(id int, s string, x, y, w, h int) { cellChild(id, "BUTTON", s, x, y, w, h, 0x10000) }
func cellAlert(s string) {
	themedMessage(cellWin, display(s), tr("BatteryLab – Zellprofil"), 0x30)
}
func cellNum(v float64) string {
	if v == 0 {
		return ""
	}
	return strings.ReplaceAll(strings.TrimRight(strings.TrimRight(strconv.FormatFloat(v, 'f', 6, 64), "0"), "."), ".", ",")
}
func cellFill(p CellProfile) {
	cellSet(2, p.Name)
	cellSet(3, cellNum(p.Ah))
	cellSet(4, cellNum(p.V))
	cellSet(11, clipped(display(p.Source), 85))
}
func cellSave() error {
	name := strings.TrimSpace(cellGet(2))
	a, e := numericValue(cellGet(3), false)
	if e != nil {
		return e
	}
	v, e := numericValue(cellGet(4), false)
	if e != nil {
		return e
	}
	ref := 0.
	if strings.TrimSpace(cellGet(7)) != "" {
		ref, e = numericValue(cellGet(7), false)
		if e != nil {
			return e
		}
	}
	p := CellProfile{name, a, v, "Benutzerprofil"}
	for _, x := range cellList {
		if x.Name == name && x.Ah == a && x.V == v {
			p = x
			break
		}
	}
	s := CellSetup{Profile: p, CellID: strings.TrimSpace(cellGet(5)), Notes: strings.TrimSpace(cellGet(6)), ReferenceAh: ref, Reference: strings.TrimSpace(cellGet(8))}
	if e = s.validate(); e != nil {
		return e
	}
	settings := cellSettings
	settings.Selected = s
	settings.Custom = append([]CellProfile(nil), cellSettings.Custom...)
	if p.Source == "Benutzerprofil" {
		found := false
		for i, x := range settings.Custom {
			if x.Name == p.Name {
				settings.Custom[i] = p
				found = true
				break
			}
		}
		if !found {
			settings.Custom = append(settings.Custom, p)
		}
	}
	if e = saveCells(settings); e != nil {
		return e
	}
	if e = ctrl.selectCell(s); e != nil {
		return e
	}
	cellSettings = settings
	return nil
}
func chooseReport(owner uintptr) string {
	dir, err := measurementRoot()
	if err != nil {
		cellAlert(err.Error())
		return ""
	}
	f := make([]uint16, 32768)
	filter := []uint16{}
	for _, s := range []string{"BatteryLab-Berichte", "*_Pruefbericht.json", "Alle JSON-Dateien", "*.json", ""} {
		v, _ := syscall.UTF16FromString(tr(s))
		filter = append(filter, v...)
	}
	of := openfilename{Size: uint32(unsafe.Sizeof(openfilename{})), Owner: owner, Filter: uintptr(unsafe.Pointer(&filter[0])), FilterIndex: 1, File: uintptr(unsafe.Pointer(&f[0])), MaxFile: uint32(len(f)), InitialDir: ptr(dir), Title: ptr(tr("Archivierten Prüfbericht wählen")), Flags: 0x1000 | 0x800 | 0x8 | 0x80000}
	if ccall(syscall.NewLazyDLL("comdlg32.dll").NewProc("GetOpenFileNameW"), uintptr(unsafe.Pointer(&of))) == 0 {
		return ""
	}
	return syscall.UTF16ToString(f)
}
func exportReport(r CellReport, owner uintptr) error {
	base, e := measurementFile("")
	if e != nil {
		return e
	}
	if e := saveReportPDF(base+"_Pruefbericht.pdf", r); e != nil {
		return e
	}
	if e := writeJSON(base+"_Pruefbericht.json", r); e != nil {
		return fmt.Errorf("PDF erstellt, JSON fehlgeschlagen: %w", e)
	}
	savedMessage(owner, tr("PDF und Berichtsarchiv gespeichert:"), base+"_Pruefbericht.pdf")
	ccall(syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW"), owner, ptr("open"), ptr(base+"_Pruefbericht.pdf"), 0, 0, 1)
	return nil
}
func cellWnd(h uintptr, m uint32, w, l uintptr) uintptr {
	if v, ok := auxPaint(h, m, w, l, 9); ok {
		return v
	}
	switch m {
	case 0x111:
		id, code := int(w&0xffff), int(w>>16)
		if id == 1 && code == 1 {
			idx := int(int32(ccall(sendmsg, cellControls[1], 0x147, 0, 0)))
			if idx >= 0 && idx < len(cellList) {
				cellFill(cellList[idx])
				cellSet(7, "")
				cellSet(8, "")
			} else {
				cellFill(CellProfile{Name: "", V: 3.2})
				cellSet(7, "")
				cellSet(8, "")
			}
			return 0
		}
		if code != 0 {
			return 0
		}
		switch id {
		case 9:
			if e := cellSave(); e != nil {
				cellAlert(e.Error())
			} else {
				ccall(up("DestroyWindow"), h)
			}
		case 10:
			ccall(up("DestroyWindow"), h)
		case 12:
			path := chooseReport(h)
			if path != "" {
				r, e := loadReport(path)
				if e == nil {
					var a float64
					var label string
					a, label, e = referenceFromReport(r)
					if e == nil {
						if name := strings.TrimSpace(cellGet(2)); name != "" && name != r.Cell.Profile.Name {
							if themedMessage(h, tr("Das Referenzprofil weicht ab. Nur bei vergleichbaren Zellen und Messbedingungen sinnvoll. Trotzdem übernehmen?"), "BatteryLab", 0x34|0x100) != 6 {
								return 0
							}
						}
						cellSet(7, cellNum(a))
						cellSet(8, clipped(label, 180))
					}
				}
				if e != nil {
					cellAlert(e.Error())
				}
			}
		case 15:
			path, err := measurementFile("_Zellenhistorie.csv")
			if err != nil {
				cellAlert(err.Error())
				return 0
			}
			root, err := measurementRoot()
			if err != nil {
				cellAlert(err.Error())
				return 0
			}
			n, skipped, e := exportHistory(root, path)
			if e != nil {
				cellAlert(e.Error())
			} else {
				themedMessage(h, fmt.Sprintf(display("Historie gespeichert: %d Phasen, %d fehlerhafte Archive übersprungen.\n%s"), n, skipped, path), "BatteryLab", 0x40)
				ccall(syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW"), h, ptr("open"), ptr(path), 0, 0, 1)
			}
		case 13:
			path := chooseReport(h)
			if path != "" {
				r, e := loadReport(path)
				if e == nil {
					e = exportReport(r, h)
				}
				if e != nil {
					cellAlert(e.Error())
				}
			}
		case 14:
			settings := cellSettings
			settings.Selected = CellSetup{}
			if e := saveCells(settings); e != nil {
				cellAlert(e.Error())
				break
			}
			if e := ctrl.selectCell(CellSetup{}); e != nil {
				cellAlert(e.Error())
				break
			}
			cellSettings = settings
			ccall(up("DestroyWindow"), h)
		}
		return 0
	case 0x10:
		ccall(up("DestroyWindow"), h)
		return 0
	case 0x2:
		cellWin = 0
		ccall(enable, hwnd, 1)
		ccall(up("SetForegroundWindow"), hwnd)
		return 0
	case 0x133, 0x134, 0x138:
		ccall(setcolor, w, ink)
		bg, br := white, editBrush
		if m == 0x138 {
			bg, br = paper, controlBrush
		}
		ccall(gp("SetBkColor"), w, bg)
		return br
	case 0xf:
		var p paint
		dc := ccall(up("BeginPaint"), h, uintptr(unsafe.Pointer(&p)))
		var r rect
		ccall(getrect, h, uintptr(unsafe.Pointer(&r)))
		fill(dc, 0, 0, int(r.R), int(r.B), paper)
		ccall(up("EndPaint"), h, uintptr(unsafe.Pointer(&p)))
		return 0
	}
	return ccall(defproc, h, uintptr(m), w, l)
}
func showCells() {
	if cellWin != 0 {
		return
	}
	v := ctrl.view(false)
	if v.Running || v.ResetPending {
		alert("Profil erst nach Testende ändern")
		return
	}
	class := "BatteryLabCellProfiles"
	wc := wndclass{Size: uint32(unsafe.Sizeof(wndclass{})), Proc: cellCallback, Instance: inst, Cursor: ccall(up("LoadCursorW"), 0, 32512), Class: ptr(class)}
	ccall(up("RegisterClassExW"), uintptr(unsafe.Pointer(&wc)))
	cellControls = map[int]uintptr{}
	cellWin = ccall(create, 0, ptr(class), ptr(tr("Zellprofil und Prüfarchiv")), 0x00c80000, 0x80000000, 0x80000000, 730, 610, hwnd, 0, inst, 0)
	if cellWin == 0 {
		alert("Profilfenster konnte nicht geöffnet werden")
		return
	}
	cellLabel(20, "LiFePO4-Einzelzelle – Profil für den NÄCHSTEN Test", 18, 12, 660, 23)
	cellChild(1, "COMBOBOX", "", 18, 40, 680, 320, 0x10000|0x200000|3)
	cellList = append(cellCatalog(), cellSettings.Custom...)
	for i, p := range cellList {
		name := p.Name
		if i < len(cellCatalog()) {
			name = display(name)
		}
		ccall(sendmsg, cellControls[1], 0x143, 0, ptr(fmt.Sprintf("%s | %g Ah / %g V", name, p.Ah, p.V)))
	}
	ccall(sendmsg, cellControls[1], 0x143, 0, ptr(tr("Eigenes Profil anlegen")))
	cellLabel(21, "Hersteller / Modell (editierbar)", 18, 81, 270, 24)
	cellEdit(2, "", 300, 78, 398, 27)
	cellLabel(22, "Nennkapazität (Ah)", 18, 115, 270, 24)
	cellEdit(3, "", 300, 112, 130, 27)
	cellLabel(23, "Nennspannung (V)", 448, 115, 150, 24)
	cellEdit(4, "3,2", 600, 112, 98, 27)
	cellLabel(11, "", 18, 146, 680, 23)
	cellLabel(24, "Zell-ID / Seriennummer", 18, 177, 270, 24)
	cellEdit(5, "", 300, 174, 398, 27)
	cellLabel(25, "Notiz / Temperatur / Zustand", 18, 211, 270, 24)
	cellEdit(6, "", 300, 208, 398, 27)
	cellLabel(26, "OPTIONAL: GEMESSENE NEUZELL-REFERENZ", 18, 251, 680, 24)
	cellLabel(27, "Referenzkapazität (Ah)", 18, 282, 270, 24)
	cellEdit(7, "", 300, 279, 130, 27)
	cellButton(12, "Aus Archiv übernehmen", 448, 278, 250, 29)
	cellLabel(28, "Referenz-ID / Testbedingungen", 18, 316, 280, 24)
	cellEdit(8, "", 300, 313, 398, 27)
	cellLabel(29, "Profile ändern keine Lade-/Entladegrenzen. Datenblatt vor Test prüfen.", 18, 354, 680, 24)
	cellLabel(30, "Kapazitätsvergleich nur bei vergleichbaren Messbedingungen.", 18, 379, 680, 24)
	cellLabel(31, "Die Zuordnung vorhandener Messungen wird nicht nachträglich geändert.", 18, 404, 680, 24)
	cellButton(13, "Archiv-PDF öffnen", 18, 446, 220, 34)
	cellButton(15, "Zellenhistorie CSV", 248, 446, 220, 34)
	cellButton(14, "Ohne Zellprofil", 478, 446, 220, 34)
	cellButton(9, "Profil speichern / übernehmen", 18, 496, 430, 36)
	cellButton(10, "Abbrechen", 460, 496, 238, 36)
	s := cellSettings.Selected
	idx := len(cellList)
	for i, p := range cellList {
		if p == s.Profile {
			idx = i
			break
		}
	}
	ccall(sendmsg, cellControls[1], 0x14e, uintptr(idx), 0)
	p := s.Profile
	if !p.valid() {
		p = CellProfile{V: 3.2}
	}
	cellFill(p)
	cellSet(5, s.CellID)
	cellSet(6, s.Notes)
	cellSet(7, cellNum(s.ReferenceAh))
	cellSet(8, s.Reference)
	for id, n := range map[int]int{2: 90, 3: numericMaxLen, 4: numericMaxLen, 5: 80, 6: 240, 7: numericMaxLen, 8: 180} {
		ccall(sendmsg, cellControls[id], 0xc5, uintptr(n), 0)
	}
	if numericCallback == 0 {
		numericCallback = syscall.NewCallback(numericEditProc)
	}
	for _, id := range []int{3, 4, 7} {
		if ccall(commonControls.NewProc("SetWindowSubclass"), cellControls[id], numericCallback, 1, 0) == 0 {
			cellAlert("Zahlenfilter konnte nicht initialisiert werden.")
			ccall(up("DestroyWindow"), cellWin)
			return
		}
	}
	ccall(enable, hwnd, 0)
	themeTitle(cellWin)
	ccall(up("ShowWindow"), cellWin, 5)
	ccall(up("SetForegroundWindow"), cellWin)
}
