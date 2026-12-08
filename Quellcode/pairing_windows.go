//go:build windows

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

type dpapiBlob struct {
	size uint32
	data *byte
}

var crypt32 = syscall.NewLazyDLL("crypt32.dll")

func cryptCode(data []byte, encrypt bool) ([]byte, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("Leerer Code")
	}
	in := dpapiBlob{uint32(len(data)), &data[0]}
	out := dpapiBlob{}
	name := "CryptUnprotectData"
	if encrypt {
		name = "CryptProtectData"
	}
	r, _, e := crypt32.NewProc(name).Call(uintptr(unsafe.Pointer(&in)), 0, 0, 0, 0, 1, uintptr(unsafe.Pointer(&out)))
	if r == 0 {
		return nil, e
	}
	defer kernel.NewProc("LocalFree").Call(uintptr(unsafe.Pointer(out.data)))
	if out.data == nil || out.size == 0 {
		return nil, fmt.Errorf("DPAPI: leere Ausgabe")
	}
	return append([]byte(nil), unsafe.Slice(out.data, int(out.size))...), nil
}
func pairingPath(name string) string { return filepath.Join(dataDir(), "ESP32-Pairing", name+".dpapi") }
func storedCode(name string) string {
	b, e := os.ReadFile(pairingPath(name))
	if e != nil {
		return ""
	}
	p, e := cryptCode(b, false)
	if e != nil || !validPairCode(string(p)) {
		return ""
	}
	return string(p)
}
func storeCode(name, code string) error {
	if !validPairCode(code) {
		return fmt.Errorf("Ungültiger Code")
	}
	b, e := cryptCode([]byte(code), true)
	if e != nil {
		return e
	}
	path := pairingPath(name)
	if e = os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		return e
	}
	return os.WriteFile(path, b, 0600)
}
