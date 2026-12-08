package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net"
	"strings"
	"testing"
)

func TestESPDiscovery(t *testing.T) {
	ip := net.ParseIP("192.168.10.4")
	d, ok := parseDiscovery("BLDEVICE1 abc BatteryLab-123456 READY", "abc", ip)
	if !ok || d.Address != "192.168.10.4:5000" {
		t.Fatal(d, ok)
	}
	for _, s := range []string{"BLDEVICE1 wrong BatteryLab-123456 READY", "BLDEVICE1 abc evil READY", "BLDEVICE1 abc BatteryLab-123456 9999", "BLDEVICE1 abc BatteryLab-123456 READY extra"} {
		if _, ok := parseDiscovery(s, "abc", ip); ok {
			t.Fatal(s)
		}
	}
}
func TestESPAuth(t *testing.T) {
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer l.Close()
	code := strings.Repeat("12", 32)
	challenge := strings.Repeat("ab", 32)
	done := make(chan bool, 1)
	go func() {
		c, e := l.Accept()
		if e != nil {
			done <- false
			return
		}
		defer c.Close()
		io.WriteString(c, "BLBRIDGE2\n"+challenge+"\n")
		proof := make([]byte, 129)
		_, e = io.ReadFull(c, proof)
		key, _ := hex.DecodeString(code)
		raw, _ := hex.DecodeString(challenge)
		m := hmac.New(sha256.New, key)
		cn, ce := hex.DecodeString(string(proof[:64]))
		m.Write(raw)
		m.Write(cn)
		m.Write([]byte("client"))
		ok := e == nil && ce == nil && string(proof[64:]) == hex.EncodeToString(m.Sum(nil))+"\n"
		if ok {
			m.Reset()
			m.Write(raw)
			m.Write(cn)
			m.Write([]byte("server"))
			io.WriteString(c, hex.EncodeToString(m.Sum(nil))+"\n"+bridgeMagic)
		}
		done <- ok
	}()
	p, e := openTCPCode(l.Addr().String(), true, code)
	if e != nil {
		t.Fatal(e)
	}
	p.Close()
	if !<-done {
		t.Fatal("wrong proof")
	}
}

func TestRecoveryDiscoveryStatus(t *testing.T) {
	for _, state := range []string{"READY", "BUSY", "USB-WAIT", "RECOVERING"} {
		d, ok := parseDiscovery("BLDEVICE1 abc BatteryLab-123456 "+state, "abc", net.ParseIP("192.168.10.4"))
		if !ok || d.State != state {
			t.Fatal(state, d, ok)
		}
		if (discoveryStatusError(state) == nil) != (state == "READY") {
			t.Fatal(state)
		}
	}
}
