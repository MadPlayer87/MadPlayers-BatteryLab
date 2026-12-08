package main

import (
	"net"
	"strings"
	"testing"
	"time"
)

func TestDirectedBroadcast(t *testing.T) {
	for _, tc := range []struct{ cidr, want string }{{"192.168.1.52/24", "192.168.1.255"}, {"10.1.5.100/23", "10.1.5.255"}, {"10.0.0.1/31", ""}, {"10.0.0.1/32", ""}, {"2001:db8::1/64", ""}} {
		ip, n, e := net.ParseCIDR(tc.cidr)
		if e != nil {
			t.Fatal(e)
		}
		n.IP = ip
		got := directedBroadcast(n)
		if tc.want == "" {
			if got != nil {
				t.Fatal(tc, got)
			}
		} else if got.String() != tc.want {
			t.Fatal(tc, got)
		}
	}
}
func TestManualESPAddress(t *testing.T) {
	for _, s := range []string{"192.168.1.144", " 192.168.1.144:5000 ", "10.0.0.2"} {
		a, e := normalizeESPAddress(s)
		if e != nil || !strings.HasSuffix(a, ":5000") {
			t.Fatal(s, a, e)
		}
	}
	for _, s := range []string{"", "127.0.0.1", "0.0.0.0", "255.255.255.255", "224.0.0.1", "example.org", "192.168.1.144:80", "[::1]:5000", "192.168.1.999"} {
		if _, e := normalizeESPAddress(s); e == nil {
			t.Fatal(s)
		}
	}
}
func TestRememberedESP(t *testing.T) {
	last := espDevice{"BatteryLab-CC93D", "192.168.1.144:5000", "READY"}
	got := mergeLastESP(nil, last)
	if len(got) != 1 || got[0].State != "UNVERIFIED" || discoveryStatusError(got[0].State) != nil {
		t.Fatal(got)
	}
	other := espDevice{"BatteryLab-CC93D", "192.168.1.145:5000", "READY"}
	got = mergeLastESP([]espDevice{other}, last)
	if len(got) != 1 || got[0] != other {
		t.Fatal(got)
	}
	other.Name = "BatteryLab-OTHER"
	got = mergeLastESP([]espDevice{other}, last)
	if len(got) != 2 {
		t.Fatal(got)
	}
	if espCodeKey(last) != "BatteryLab-CC93D" || espCodeKey(espDevice{Address: last.Address}) != "IP-192.168.1.144" || espCodeKey(espDevice{Address: "../../bad"}) != "" {
		t.Fatal("unsafe key")
	}
}
func TestStatusMatchesManual(t *testing.T) {
	s := espStatus{Name: "BatteryLab-CC93D", Address: "192.168.1.144:5000"}
	if !espStatusMatches(s, espDevice{Address: s.Address}) || espStatusMatches(s, espDevice{Name: "BatteryLab-OTHER", Address: s.Address}) || espStatusMatches(s, espDevice{Address: "192.168.1.145:5000"}) {
		t.Fatal(s)
	}
}
func TestDirectDiscoverySocket(t *testing.T) {
	// Loopback fixture: tests a real source-bound UDP socket and nonce exchange,
	// not Windows firewall behavior or actual LAN broadcast delivery.
	listener, e := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: discoveryPort})
	if e != nil {
		t.Fatal(e)
	}
	defer listener.Close()
	done := make(chan error, 1)
	go func() {
		for i := 0; i < 2; i++ {
			_ = listener.SetReadDeadline(time.Now().Add(4 * time.Second))
			b := make([]byte, 128)
			n, a, e := listener.ReadFromUDP(b)
			if e != nil {
				done <- e
				return
			}
			parts := strings.Fields(string(b[:n]))
			if len(parts) != 2 || parts[0] != "BLDISCOVER1" {
				done <- net.ErrClosed
				return
			}
			_, e = listener.WriteToUDP([]byte("BLDEVICE1 "+parts[1]+" BatteryLab-TEST READY"), a)
			if e != nil {
				done <- e
				return
			}
		}
		done <- nil
	}()
	r := scanRoute(discoveryRoute{Name: "test", Source: net.IPv4(127, 0, 0, 1)}, "127.0.0.1:5000")
	if e := <-done; e != nil {
		t.Fatal(e)
	}
	if !r.sent || len(r.devices) != 1 || r.devices[0].Name != "BatteryLab-TEST" || !strings.Contains(r.line, "RX 1") {
		t.Fatal(r)
	}
}
