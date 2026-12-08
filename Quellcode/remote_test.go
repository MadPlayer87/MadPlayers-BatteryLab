package main

import (
	"bytes"
	"io"
	"net"
	"testing"
	"time"
)

func TestGuardedTCP(t *testing.T) {
	l, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer l.Close()
	done := make(chan error, 1)
	go func() {
		c, e := l.Accept()
		if e != nil {
			done <- e
			return
		}
		defer c.Close()
		c.SetDeadline(time.Now().Add(3 * time.Second))
		c.Write([]byte(bridgeMagic[:3]))
		c.Write([]byte(bridgeMagic[3:]))
		b := make([]byte, 11)
		_, e = io.ReadFull(c, b)
		if e == nil && !bytes.Equal(b, append(frame(5, 0, 0, 0), 0)) {
			t.Errorf("wrong frame/heartbeat %x", b)
		}
		c.Write([]byte{1, 2, 3})
		done <- e
	}()
	p, e := openTCP(l.Addr().String(), true)
	if e != nil {
		t.Fatal(e)
	}
	defer p.Close()
	if _, e = p.Write(frame(5, 0, 0, 0)); e != nil {
		t.Fatal(e)
	}
	b := make([]byte, 3)
	if _, e = io.ReadFull(p, b); e != nil || !bytes.Equal(b, []byte{1, 2, 3}) {
		t.Fatalf("read %x %v", b, e)
	}
	if e = <-done; e != nil {
		t.Fatal(e)
	}
}
func TestGuardedRejectRaw(t *testing.T) {
	l, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer l.Close()
	go func() {
		c, e := l.Accept()
		if e == nil {
			c.Write([]byte("RAW-SERVER!"))
			c.Close()
		}
	}()
	p, e := openTCP(l.Addr().String(), true)
	if e == nil {
		p.Close()
		t.Fatal("accepted raw as guarded")
	}
}
func TestRawTCPReadTimeout(t *testing.T) {
	l, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer l.Close()
	stop := make(chan struct{})
	defer close(stop)
	go func() {
		c, e := l.Accept()
		if e == nil {
			defer c.Close()
			<-stop
		}
	}()
	p, e := openTCP(l.Addr().String(), false)
	if e != nil {
		t.Fatal(e)
	}
	defer p.Close()
	n, e := p.Read(make([]byte, 10))
	if n != 0 || e != nil {
		t.Fatalf("read timeout = %d,%v", n, e)
	}
}
func TestGraphPhase(t *testing.T) {
	e, err := simulateCycles(2)
	if err != nil {
		t.Fatal(err)
	}
	if len(e.Phases) != 5 {
		t.Fatal(len(e.Phases))
	}
	for i := range e.Phases {
		p, label := graphPoints(e.Points, e.Phases, i, 20)
		if len(p) < 2 || p[0].T != 0 || label != phaseLabel(e.Phases[i], i) {
			t.Fatal(i, label)
		}
		for _, q := range p {
			if q.Phase != i {
				t.Fatal("wrong phase")
			}
		}
	}
	p, _ := graphPoints(e.Points, e.Phases, -1, 20)
	seen := map[int]bool{}
	for _, q := range p {
		seen[q.Phase] = true
	}
	for i := range e.Phases {
		if !seen[i] {
			t.Fatal("lost phase", i)
		}
	}
}

func TestGuardedFinalDisconnect(t *testing.T) {
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	done := make(chan error, 1)
	go func() {
		c, e := l.Accept()
		if e != nil {
			done <- e
			return
		}
		defer c.Close()
		_ = c.SetDeadline(time.Now().Add(3 * time.Second))
		_, e = c.Write([]byte(bridgeMagic))
		if e != nil {
			done <- e
			return
		}
		b, e := io.ReadAll(c)
		if e == nil && !bytes.Equal(b, frame(6, 0, 0, 0)) {
			t.Errorf("final frame %x", b)
		}
		done <- e
	}()
	p, e := openTCP(l.Addr().String(), true)
	if e != nil {
		t.Fatal(e)
	}
	if e = p.disconnect(); e != nil {
		t.Fatal(e)
	}
	if _, e = p.Write([]byte{0}); e == nil {
		t.Fatal("heartbeat after disconnect")
	}
	if e = <-done; e != nil {
		t.Fatal(e)
	}
}
