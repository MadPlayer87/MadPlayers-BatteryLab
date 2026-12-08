package main

import (
	"net"
	"os"
	"testing"
)

func TestRestartFindNewIP(t *testing.T) {
	target := espDevice{"BatteryLab-ABCDEF", "192.168.1.10:5000", "UNVERIFIED"}
	other := espDevice{"BatteryLab-123456", target.Address, "READY"}
	if _, ok := restartCandidate([]espDevice{other}, target); ok {
		t.Fatal("wrong board")
	}
	fresh := espDevice{target.Name, "192.168.1.99:5000", "READY"}
	if got, ok := restartCandidate([]espDevice{other, fresh}, target); !ok || got != fresh {
		t.Fatal(got, ok)
	}
	if _, ok := restartCandidate([]espDevice{fresh, target}, target); ok {
		t.Fatal("ambiguous name")
	}
	if _, ok := restartCandidate(nil, target); ok {
		t.Fatal("cached entry not live")
	}
}
func TestTCPDialTimeout(t *testing.T) {
	if !tcpDialTimeout(&net.OpError{Op: "dial", Err: os.ErrDeadlineExceeded}) {
		t.Fatal("dial timeout")
	}
	if tcpDialTimeout(&net.OpError{Op: "read", Err: os.ErrDeadlineExceeded}) {
		t.Fatal("handshake timeout")
	}
}
