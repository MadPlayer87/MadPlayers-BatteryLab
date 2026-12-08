//go:build windows

package main

import (
	"os"
	"syscall"
	"unsafe"
)

var commonControls = syscall.NewLazyDLL("comctl32.dll")
var defaultSubclass = commonControls.NewProc("DefSubclassProc")
var numericCallback uintptr

type comboInfo struct {
	Size              uint32
	Item, Button      rect
	State             uint32
	Combo, Edit, List uintptr
}

func windowText(h uintptr) string {
	n := ccall(getlen, h)
	if n > 4096 {
		return "!"
	}
	buf := make([]uint16, n+2)
	ccall(gettext, h, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return syscall.UTF16ToString(buf)
}
func numericCombo(id int, index, x, y, w int) {
	if numericCallback == 0 {
		numericCallback = syscall.NewCallback(numericEditProc)
	}
	field := parameterFields[index]
	h := child(id, "COMBOBOX", "", x, y, w, 235, 0x10000|0x200000|2|0x40|0x210)
	for i, v := range field.presets {
		comboAdd(id, v)
		if v == field.initial {
			comboSelect(id, i)
		}
	}
	ccall(sendmsg, h, 0x141, numericMaxLen, 0) // CB_LIMITTEXT
	set(id, field.initial)
	info := comboInfo{Size: uint32(unsafe.Sizeof(comboInfo{}))}
	if h == 0 || ccall(up("GetComboBoxInfo"), h, uintptr(unsafe.Pointer(&info))) == 0 || info.Edit == 0 || ccall(commonControls.NewProc("SetWindowSubclass"), info.Edit, numericCallback, 1, boolnum(field.integer)) == 0 {
		alert("Numerischer Eingabefilter konnte nicht initialisiert werden. Programm wird beendet.")
		os.Exit(1)
	}
}
func editSelection(h uintptr) (int, int) {
	// All accepted inputs are ASCII and at most 12 UTF-16 code units.
	v := ccall(sendmsg, h, 0x00b0, 0, 0)
	return int(v & 0xffff), int((v >> 16) & 0xffff)
}
func clipboardNumber(h uintptr) (string, bool) {
	if ccall(up("OpenClipboard"), h) == 0 {
		return "", false
	}
	defer ccall(up("CloseClipboard"))
	handle := ccall(up("GetClipboardData"), 13) // CF_UNICODETEXT
	if handle == 0 {
		return "", false
	}
	size := ccall(kernel.NewProc("GlobalSize"), handle)
	if size < 2 || size > 1024*1024 {
		return "", false
	}
	addr := ccall(kernel.NewProc("GlobalLock"), handle)
	if addr == 0 {
		return "", false
	}
	defer ccall(kernel.NewProc("GlobalUnlock"), handle)
	buf := unsafe.Slice((*uint16)(unsafe.Pointer(addr)), int(size/2))
	for i, c := range buf {
		if c == 0 {
			return syscall.UTF16ToString(buf[:i]), true
		}
		if i >= numericMaxLen {
			return "", false
		}
	}
	return "", false
}

// Read at most the allowed number of code units from a Win32 edit message.
// A null pointer represents empty text. The sender supplies a valid LPCWSTR.
func editMessageText(p uintptr) (string, bool) {
	if p == 0 {
		return "", true
	}
	b := make([]uint16, 0, numericMaxLen)
	for i := 0; i <= numericMaxLen; i++ {
		c := *(*uint16)(unsafe.Pointer(p + uintptr(i)*2))
		if c == 0 {
			return syscall.UTF16ToString(b), true
		}
		if i == numericMaxLen {
			return "", false
		}
		b = append(b, c)
	}
	return "", false
}
func numericEditProc(h uintptr, m uint32, w, l, sub, ref uintptr) uintptr {
	// Do not read the edit text for WM_GETTEXT/WM_GETTEXTLENGTH etc.:
	// those messages themselves are delivered synchronously by windowText.
	switch m {
	case 0x0082:
		ccall(commonControls.NewProc("RemoveWindowSubclass"), h, numericCallback, sub)
		return ccall(defaultSubclass, h, uintptr(m), w, l)
	case 0x0109:
		if w == 0xffff {
			return 1
		}
		return 0
	case 0x010f, 0x0286:
		return 0
	case 0x0102, 0x0100, 0x0101, 0x0300, 0x0302, 0x0303, 0x0304, 0x00c7, 0x00c2, 0x000c:
		// These messages can modify the text.
	default:
		return ccall(defaultSubclass, h, uintptr(m), w, l)
	}
	integer := ref != 0
	old := windowText(h)
	switch m {
	case 0x000c: // WM_SETTEXT
		s, ok := editMessageText(l)
		if !ok || !numericSyntax(s, integer) {
			return 0
		}
	case 0x00c2: // EM_REPLACESEL
		s, ok := editMessageText(l)
		a, b := editSelection(h)
		if !ok || !numericReplacement(old, a, b, s, integer) {
			return 0
		}
	case 0x0100: // WM_KEYDOWN: handle Ctrl+A/V once through WM_CHAR.
		if (w == 'A' || w == 'V') && ccall(up("GetKeyState"), 0x11)&0x8000 != 0 {
			return 0
		}
	case 0x0102: // WM_CHAR
		if w == 1 {
			ccall(sendmsg, h, 0x00b1, 0, ^uintptr(0))
			return 0
		} // Ctrl+A
		if w == 22 {
			ccall(sendmsg, h, 0x0302, 0, 0)
			return 0
		} // Ctrl+V
		if w >= 32 && w != 127 {
			a, b := editSelection(h)
			if w > 127 || !numericReplacement(old, a, b, string(rune(w)), integer) {
				return 0
			}
		} else if w != 8 && w != 3 && w != 24 && w != 26 && w != 127 {
			return 0
		}
	case 0x0302: // WM_PASTE: validate the entire replacement; no partial paste
		s, ok := clipboardNumber(h)
		a, b := editSelection(h)
		if ok && numericReplacement(old, a, b, s, integer) {
			ccall(sendmsg, h, 0x00c2, 1, ptr(s))
		}
		return 0

	}
	r := ccall(defaultSubclass, h, uintptr(m), w, l)
	// Catch alternate input paths (e.g. undo, programmatic replace or drop).
	// Limit checks also run before a Plan can be started.
	switch m {
	case 0x0102, 0x0100, 0x0101, 0x0300, 0x0303, 0x0304, 0x00c7, 0x00c2, 0x000c:
		if !numericSyntax(windowText(h), integer) && numericSyntax(old, integer) {
			ccall(settext, h, ptr(old))
		}
	}
	return r
}
