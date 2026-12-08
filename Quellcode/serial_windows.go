//go:build windows

package main

import (
	"fmt"
	"os"
	"regexp"
	"sort"
	"syscall"
	"unsafe"
)

var kernel = syscall.NewLazyDLL("kernel32.dll")
var getState = kernel.NewProc("GetCommState")
var setState = kernel.NewProc("SetCommState")
var setTimeouts = kernel.NewProc("SetCommTimeouts")
var purge = kernel.NewProc("PurgeComm")
var queryDOS = kernel.NewProc("QueryDosDeviceW")

type dcb struct {
	Length, Baud, Flags                                                        uint32
	Reserved, XonLim, XoffLim                                                  uint16
	ByteSize, Parity, StopBits, XonChar, XoffChar, ErrorChar, EofChar, EvtChar byte
	Reserved1                                                                  uint16
}
type commTimeouts struct{ Interval, ReadMultiplier, ReadConstant, WriteMultiplier, WriteConstant uint32 }
type port struct{ h syscall.Handle }

func openPort(name string) (*port, error) {
	if !regexp.MustCompile(`^COM[1-9][0-9]{0,3}$`).MatchString(name) {
		return nil, fmt.Errorf("Ungültiger COM-Port")
	}
	p, _ := syscall.UTF16PtrFromString(`\\.\` + name)
	h, e := syscall.CreateFile(p, syscall.GENERIC_READ|syscall.GENERIC_WRITE, 0, nil, syscall.OPEN_EXISTING, 0, 0)
	if e != nil {
		return nil, e
	}
	fail := func(e error) (*port, error) { syscall.CloseHandle(h); return nil, e }
	d := dcb{Length: uint32(unsafe.Sizeof(dcb{}))}
	if r, _, e := getState.Call(uintptr(h), uintptr(unsafe.Pointer(&d))); r == 0 {
		return fail(e)
	}
	d.Baud = 9600
	d.Flags = 3
	d.ByteSize = 8
	d.Parity = 2
	d.StopBits = 0
	if r, _, e := setState.Call(uintptr(h), uintptr(unsafe.Pointer(&d))); r == 0 {
		return fail(e)
	}
	t := commTimeouts{0xffffffff, 0, 100, 0, 200}
	if r, _, e := setTimeouts.Call(uintptr(h), uintptr(unsafe.Pointer(&t))); r == 0 {
		return fail(e)
	}
	purge.Call(uintptr(h), 12)
	return &port{h}, nil
}
func (p *port) Read(b []byte) (int, error) {
	var n uint32
	e := syscall.ReadFile(p.h, b, &n, nil)
	return int(n), e
}
func (p *port) Write(b []byte) (int, error) {
	var n uint32
	e := syscall.WriteFile(p.h, b, &n, nil)
	return int(n), e
}
func (p *port) Close() error { return syscall.CloseHandle(p.h) }
func ports() []string {
	buf := make([]uint16, 65536)
	n, _, _ := queryDOS.Call(0, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	out := []string{}
	if n == 0 {
		return out
	}
	re := regexp.MustCompile(`^COM[1-9][0-9]*$`)
	start := 0
	for i := 0; i < int(n); i++ {
		if buf[i] == 0 {
			name := syscall.UTF16ToString(buf[start:i])
			if re.MatchString(name) {
				out = append(out, name)
			}
			start = i + 1
		}
	}
	sort.Strings(out)
	return out
}
func dataDir() string {
	p, e := os.UserConfigDir()
	if e != nil {
		return "."
	}
	return p + `\MadPlayer BatteryLab`
}
