//go:build windows

package main

import (
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"syscall"
	"unsafe"
)

type openfilename struct {
	Size                                       uint32
	Owner, Instance, Filter, CustomFilter      uintptr
	MaxCustomFilter, FilterIndex               uint32
	File                                       uintptr
	MaxFile                                    uint32
	FileTitle                                  uintptr
	MaxFileTitle                               uint32
	InitialDir, Title                          uintptr
	Flags                                      uint32
	FileOffset, FileExtension                  uint16
	DefExt, CustData, Hook, Template, Reserved uintptr
	Reserved2, FlagsEx                         uint32
}

func chooseFile() string {
	dir, err := measurementRoot()
	if err != nil {
		alert(err.Error())
		return ""
	}
	f := make([]uint16, 32768)
	filter := []uint16{}
	for _, s := range []string{tr("Messdaten"), "*.csv;*.txt", tr("Alle"), "*.*", ""} {
		v, _ := syscall.UTF16FromString(s)
		filter = append(filter, v...)
	}
	of := openfilename{Size: uint32(unsafe.Sizeof(openfilename{})), Owner: hwnd, Filter: uintptr(unsafe.Pointer(&filter[0])), FilterIndex: 1, File: uintptr(unsafe.Pointer(&f[0])), MaxFile: uint32(len(f)), InitialDir: ptr(dir), Title: ptr(tr("Messdatei öffnen")), Flags: 0x1000 | 0x800 | 0x8 | 0x80000}
	r := ccall(syscall.NewLazyDLL("comdlg32.dll").NewProc("GetOpenFileNameW"), uintptr(unsafe.Pointer(&of)))
	if r == 0 {
		return ""
	}
	return syscall.UTF16ToString(f)
}

type bitmapInfo struct {
	Size                   uint32
	Width, Height          int32
	Planes, BitCount       uint16
	Compression, SizeImage uint32
	XPels, YPels           int32
	ClrUsed, ClrImportant  uint32
	Colors                 [4]byte
}

func savePNG(path string, v View) error {
	if len(v.Points) == 0 {
		return fmt.Errorf("Keine Kurven")
	}
	const w, h = 1440, 1000
	dc := ccall(gp("CreateCompatibleDC"), 0)
	if dc == 0 {
		return fmt.Errorf("GDI-Fehler")
	}
	defer ccall(gp("DeleteDC"), dc)
	info := bitmapInfo{Size: 40, Width: w, Height: -h, Planes: 1, BitCount: 32}
	var bits uintptr
	bmp := ccall(gp("CreateDIBSection"), dc, uintptr(unsafe.Pointer(&info)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bmp == 0 || bits == 0 {
		return fmt.Errorf("Bitmap konnte nicht erstellt werden")
	}
	defer ccall(deleteobj, bmp)
	old := ccall(selectobj, dc, bmp)
	defer ccall(selectobj, dc, old)
	fill(dc, 0, 0, w, h, paper)
	fill(dc, 0, 0, w, 64, header)
	txt(dc, 20, 12, "MadPlayer’s BatteryLab · Zyklusdiagramm", fontTitle, headerText)
	s := "Messdaten"
	if v.Demo {
		s = "DEMO / IMPORT – keine Live-Messung"
	}
	txt(dc, 20, 40, s, fontSmall, headerText)
	txt(dc, 20, 78, v.GraphLabel, font, ink)
	xm := math.Max(1, v.Points[len(v.Points)-1].T)
	if combined {
		overlayChart(dc, 20, 108, w-40, h-128, v, xm)
	} else {
		for i := 0; i < 4; i++ {
			chart(dc, 20, 108+i*216, w-40, 208, v, i, xm)
		}
	}
	ccall(gp("GdiFlush"))
	raw := unsafe.Slice((*byte)(unsafe.Pointer(bits)), w*h*4)
	im := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(raw); i += 4 {
		im.Pix[i] = raw[i+2]
		im.Pix[i+1] = raw[i+1]
		im.Pix[i+2] = raw[i]
		im.Pix[i+3] = 255
	}
	f, e := os.Create(path)
	if e != nil {
		return e
	}
	defer f.Close()
	return png.Encode(f, im)
}
