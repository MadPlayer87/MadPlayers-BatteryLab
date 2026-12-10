//go:build linux

package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"syscall"
	"time"
	"unsafe"
)

type port struct{ f *os.File }

var ttyName = regexp.MustCompile(`^/dev/(tty(USB|ACM|S)[0-9]+|serial/by-id/[^/\r\n]+|pts/[0-9]+)$`)

func validLinuxPort(name string) bool { return ttyName.MatchString(name) }
func ttyIoctl(fd uintptr, cmd uintptr, data unsafe.Pointer) error {
	_, _, e := syscall.Syscall(syscall.SYS_IOCTL, fd, cmd, uintptr(data))
	if e != 0 {
		return e
	}
	return nil
}
func openPort(name string) (*port, error) {
	if !validLinuxPort(name) {
		return nil, fmt.Errorf("Ungültiger Linux-Geräteport")
	}
	f, e := os.OpenFile(name, os.O_RDWR|syscall.O_NOCTTY|syscall.O_NONBLOCK, 0)
	if e != nil {
		return nil, e
	}
	fail := func(e error) (*port, error) { f.Close(); return nil, e }
	// Hold an advisory exclusive lock against another BatteryLab process.
	if e = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); e != nil {
		return fail(e)
	}
	var t syscall.Termios
	if e = ttyIoctl(f.Fd(), syscall.TCGETS, unsafe.Pointer(&t)); e != nil {
		return fail(e)
	}
	// Fd() may set the descriptor to blocking mode. VMIN=0, VTIME=1
	// guarantees bounded reads even when poll support is unavailable.
	t.Iflag = syscall.INPCK
	t.Oflag = 0
	t.Lflag = 0
	t.Cflag = syscall.B9600 | syscall.CS8 | syscall.PARENB | syscall.CLOCAL | syscall.CREAD
	t.Ispeed = syscall.B9600
	t.Ospeed = syscall.B9600
	t.Cc[syscall.VMIN] = 0
	t.Cc[syscall.VTIME] = 1
	if e = ttyIoctl(f.Fd(), syscall.TCSETS, unsafe.Pointer(&t)); e != nil {
		return fail(e)
	}
	// os.File.Read maps a zero-length tty timeout to EOF. Direct nonblocking
	// syscalls preserve the difference, while bounding write/read polling.
	if e = syscall.SetNonblock(int(f.Fd()), true); e != nil {
		return fail(e)
	}
	return &port{f}, nil
}
func (p *port) Read(b []byte) (int, error) {
	// SyscallConn protects fd lifetime against concurrent close.
	rc, e := p.f.SyscallConn()
	if e != nil {
		return 0, e
	}
	end := time.Now().Add(100 * time.Millisecond)
	for {
		var n int
		var err error
		e = rc.Control(func(fd uintptr) { n, err = syscall.Read(int(fd), b) })
		if e != nil {
			return 0, e
		}
		if err == nil && n > 0 {
			return n, nil
		}
		if err != nil && !errors.Is(err, syscall.EAGAIN) && !errors.Is(err, syscall.EINTR) {
			return 0, err
		}
		if time.Now().After(end) {
			return 0, nil
		}
		time.Sleep(10 * time.Millisecond)
	}
}
func (p *port) Write(b []byte) (int, error) {
	rc, e := p.f.SyscallConn()
	if e != nil {
		return 0, e
	}
	end := time.Now().Add(200 * time.Millisecond)
	sent := 0
	for sent < len(b) {
		var n int
		var err error
		e = rc.Control(func(fd uintptr) { n, err = syscall.Write(int(fd), b[sent:]) })
		if e != nil {
			return sent, e
		}
		if n > 0 {
			sent += n
		}
		if err != nil && !errors.Is(err, syscall.EAGAIN) && !errors.Is(err, syscall.EINTR) {
			return sent, err
		}
		if sent == len(b) {
			return sent, nil
		}
		if time.Now().After(end) {
			return sent, fmt.Errorf("USB write timeout")
		}
		time.Sleep(10 * time.Millisecond)
	}
	return sent, nil
}
func (p *port) Close() error { return p.f.Close() }
func ports() []string {
	out := []string{}
	for _, pattern := range []string{"/dev/ttyUSB*", "/dev/ttyACM*", "/dev/serial/by-id/*"} {
		a, _ := filepath.Glob(pattern)
		for _, p := range a {
			if validLinuxPort(p) {
				out = append(out, p)
			}
		}
	}
	sort.Strings(out)
	return out
}
func dataDir() string {
	p, e := os.UserConfigDir()
	if e != nil {
		p = os.TempDir()
	}
	return filepath.Join(p, "MadPlayer BatteryLab")
}
