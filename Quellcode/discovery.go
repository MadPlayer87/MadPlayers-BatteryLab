package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net"
	"sort"
	"strings"
	"sync"
	"time"
)

const discoveryPort = 5001
const espTCPPort = "5000"

type espDevice struct{ Name, Address, State string }

func (d espDevice) label() string {
	name := d.Name
	if name == "" {
		name = "ESP32"
	}
	return name + " · " + d.State + " · " + strings.TrimSuffix(d.Address, ":5000")
}
func validESPName(s string) bool {
	if len(s) > 48 || !strings.HasPrefix(s, "BatteryLab-") || len(s) == len("BatteryLab-") {
		return false
	}
	for _, c := range s {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-') {
			return false
		}
	}
	return true
}
func parseDiscovery(s, nonce string, from net.IP) (espDevice, bool) {
	p := strings.Fields(s)
	if len(p) != 4 || p[0] != "BLDEVICE1" || p[1] != nonce || !validESPName(p[2]) || from.To4() == nil {
		return espDevice{}, false
	}
	switch p[3] {
	case "READY", "BUSY", "USB-WAIT", "RECOVERING":
	default:
		return espDevice{}, false
	}
	return espDevice{p[2], net.JoinHostPort(from.String(), espTCPPort), p[3]}, true
}

type discoveryRoute struct {
	Name    string
	Source  net.IP
	Targets []net.IP
}

func directedBroadcast(n *net.IPNet) net.IP {
	ip := n.IP.To4()
	if ip == nil || len(n.Mask) != 4 {
		return nil
	}
	ones, bits := n.Mask.Size()
	if bits != 32 || ones >= 31 {
		return nil
	}
	b := make(net.IP, 4)
	for k := range b {
		b[k] = ip[k] | ^n.Mask[k]
	}
	return b
}
func discoveryRoutes() []discoveryRoute {
	routes := []discoveryRoute{{Name: "Default route", Source: net.IPv4zero, Targets: []net.IP{net.IPv4bcast}}}
	ifaces, _ := net.Interfaces()
	for _, i := range ifaces {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 {
			continue
		}
		as, _ := i.Addrs()
		for _, a := range as {
			n, ok := a.(*net.IPNet)
			if !ok || n.IP.To4() == nil || n.IP.IsUnspecified() {
				continue
			}
			targets := []net.IP{}
			if i.Flags&net.FlagBroadcast != 0 {
				targets = append(targets, net.IPv4bcast)
				if b := directedBroadcast(n); b != nil {
					targets = append(targets, b)
				}
			}
			routes = append(routes, discoveryRoute{i.Name, n.IP.To4(), targets})
		}
	}
	return routes
}

type discoveryReport struct {
	Devices []espDevice
	Lines   []string
	Sent    bool
}
type routeReport struct {
	devices []espDevice
	line    string
	sent    bool
}

func scanRoute(route discoveryRoute, direct string) routeReport {
	var r routeReport
	targets := append([]net.IP(nil), route.Targets...)
	if direct != "" {
		host, _, _ := net.SplitHostPort(direct)
		if ip := net.ParseIP(host).To4(); ip != nil {
			targets = append(targets, ip)
		}
	}
	prefix := fmt.Sprintf("%s [%s]", route.Name, route.Source)
	if len(targets) == 0 {
		r.line = prefix + ": no IPv4 broadcast / target"
		return r
	}
	var nonceBytes [12]byte
	if _, e := rand.Read(nonceBytes[:]); e != nil {
		r.line = prefix + ": " + e.Error()
		return r
	}
	nonce := hex.EncodeToString(nonceBytes[:])
	c, e := net.ListenUDP("udp4", &net.UDPAddr{IP: route.Source})
	if e != nil {
		r.line = prefix + ": bind: " + e.Error()
		return r
	}
	defer c.Close()
	if e = enableBroadcast(c); e != nil {
		r.line = prefix + ": broadcast: " + e.Error()
		return r
	}
	var sent, failed int
	var errs []string
	seen := map[string]bool{}
	dests := []string{}
	found := map[string]espDevice{}
	for round := 0; round < 2; round++ {
		for _, ip := range targets {
			if round == 0 && !seen[ip.String()] {
				dests = append(dests, ip.String())
				seen[ip.String()] = true
			}
			_ = c.SetWriteDeadline(time.Now().Add(250 * time.Millisecond))
			if _, e = c.WriteToUDP([]byte("BLDISCOVER1 "+nonce), &net.UDPAddr{IP: ip, Port: discoveryPort}); e == nil {
				sent++
			} else {
				failed++
				if len(errs) < 2 {
					errs = append(errs, e.Error())
				}
			}
		}
		_ = c.SetReadDeadline(time.Now().Add(750 * time.Millisecond))
		for {
			var b [512]byte
			n, a, e := c.ReadFromUDP(b[:])
			if e != nil {
				break
			}
			if a.Port != discoveryPort {
				continue
			}
			if d, ok := parseDiscovery(string(b[:n]), nonce, a.IP); ok {
				found[d.Address] = d
			}
		}
	}
	for _, d := range found {
		r.devices = append(r.devices, d)
	}
	r.sent = sent > 0
	r.line = fmt.Sprintf("%s → %s | TX %d / ERR %d / RX %d", prefix, strings.Join(dests, ", "), sent, failed, len(found))
	if len(errs) > 0 {
		r.line += " | " + strings.Join(errs, "; ")
	}
	return r
}
func scanESP(direct string) discoveryReport {
	routes := discoveryRoutes()
	results := make([]routeReport, len(routes))
	var wg sync.WaitGroup
	for i, route := range routes {
		wg.Add(1)
		go func(i int, route discoveryRoute) { defer wg.Done(); results[i] = scanRoute(route, direct) }(i, route)
	}
	wg.Wait()
	var out discoveryReport
	found := map[string]espDevice{}
	for _, r := range results {
		out.Lines = append(out.Lines, r.line)
		out.Sent = out.Sent || r.sent
		for _, d := range r.devices {
			found[d.Address] = d
		}
	}
	for _, d := range found {
		out.Devices = append(out.Devices, d)
	}
	sort.Slice(out.Devices, func(i, j int) bool { return out.Devices[i].label() < out.Devices[j].label() })
	return out
}
func discoverESP() ([]espDevice, error) {
	r := scanESP("")
	if !r.Sent {
		return r.Devices, fmt.Errorf("UDP-Suche konnte nicht gesendet werden")
	}
	return r.Devices, nil
}
func validPairCode(s string) bool { b, e := hex.DecodeString(s); return e == nil && len(b) == 32 }
func discoveryStatusError(state string) error {
	switch state {
	case "READY", "UNVERIFIED":
		return nil // UNVERIFIED only permits authenticated handshake; firmware gates idle.
	case "RECOVERING", "SYNC":
		return fmt.Errorf("ESP32 synchronisiert den Tester – Stillstand abwarten, dann erneut verbinden")
	case "BUSY", "CONNECTED":
		return fmt.Errorf("ESP32 hat einen Client – ggf. 5 Sekunden Heartbeat-Timeout abwarten, dann erneut verbinden")
	case "USB-WAIT":
		return fmt.Errorf("ESP32 wartet auf USB – Tester und USB-Verbindung prüfen, dann erneut verbinden")
	default:
		return fmt.Errorf("ESP32 nicht bereit")
	}
}
