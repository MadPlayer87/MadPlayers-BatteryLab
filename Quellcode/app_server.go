package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const appPort = "8766"

type companionServer struct {
	srv            *http.Server
	addresses      []string
	fingerprint    string
	session        *companionSession
	user, password string
	control        bool
}

func (a *companionServer) running() bool { return a.srv != nil }
func (a *companionServer) close() {
	if a.session != nil {
		a.session.close()
		a.session = nil
	}
	if a.srv != nil {
		_ = a.srv.Close()
		a.srv = nil
	}
	a.addresses = nil
	a.fingerprint = ""
	a.password = ""
	a.user = ""
	a.control = false
}
func (a *companionServer) clientCount() int {
	if a.session == nil {
		return 0
	}
	return a.session.clients.count(time.Now())
}
func (a *companionServer) caption() string {
	if !a.running() {
		if language() == "en" {
			return "App settings"
		}
		return "App-Einstellungen"
	}
	if language() == "en" {
		return fmt.Sprintf("App active · %d cl.", a.clientCount())
	}
	return fmt.Sprintf("App aktiv · %d Kl.", a.clientCount())
}
func (a *companionServer) info() string {
	if !a.running() {
		return "App-Zugang deaktiviert / App access disabled"
	}
	return strings.Join(a.addresses, "\n") + "\nSHA-256: " + a.fingerprint + "\nUser: " + a.user + fmt.Sprintf("\nRemote control: %t\nClients (live): %d", a.control, a.clientCount())
}

// A persistent per-installation key is kept in the user's private configuration
// directory. Never transmit or export it. A damaged identity is not silently replaced.
func companionIdentity(dir string) (tls.Certificate, string, error) {
	var empty tls.Certificate
	if !filepath.IsAbs(dir) {
		return empty, "", fmt.Errorf("Absolute private config directory required")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return empty, "", err
	}
	path := filepath.Join(dir, "Companion-identity.pem")
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		k, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if e != nil {
			return empty, "", e
		}
		serial, e := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
		if e != nil {
			return empty, "", e
		}
		now := time.Now()
		t := x509.Certificate{SerialNumber: serial, Subject: pkix.Name{CommonName: "BatteryLab Companion"}, NotBefore: now.Add(-time.Hour), NotAfter: now.AddDate(5, 0, 0), KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}, BasicConstraintsValid: true}
		der, e := x509.CreateCertificate(rand.Reader, &t, &t, &k.PublicKey, k)
		if e != nil {
			return empty, "", e
		}
		key, e := x509.MarshalPKCS8PrivateKey(k)
		if e != nil {
			return empty, "", e
		}
		b = append(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: key})...)
		f, e := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if e != nil {
			return empty, "", e
		}
		_, e = f.Write(b)
		ce := f.Close()
		if e == nil {
			e = ce
		}
		if e != nil {
			return empty, "", e
		}
	} else if err != nil {
		return empty, "", err
	}
	cert, e := tls.X509KeyPair(b, b)
	if e != nil {
		return empty, "", e
	}
	leaf, e := x509.ParseCertificate(cert.Certificate[0])
	if e != nil {
		return empty, "", e
	}
	if time.Now().After(leaf.NotAfter) {
		return empty, "", fmt.Errorf("App certificate expired; renew identity and re-pair")
	}
	sum := sha256.Sum256(cert.Certificate[0])
	return cert, hex.EncodeToString(sum[:]), nil
}

// Dedicated authenticated companion API. No raw tester commands, firmware or credentials.
// Return a deliberately limited snapshot; no raw frames, file paths or credentials.
type companionSnapshot struct {
	Version                                                      string
	Connected, Running, Demo, StopUnconfirmed                    bool
	State                                                        string
	Voltage, Current                                             *float64
	Ah, Wh                                                       float64
	SampleAt                                                     time.Time
	Points                                                       []Point
	Axes                                                         GraphAxes
	ETA                                                          PhaseETA
	Results                                                      []Result
	CycleProtocol                                                string
	EarlyStop                                                    *EarlyChargeStop `json:",omitempty"`
	CanReviewEarly                                               bool
	Control, CanStart, CanStop, CanClear, CanSkip                bool
	CanConnect, CanDisconnect                                    bool
	ESPConfigured                                                bool
	CanSelect                                                    bool
	ConnectionKind, ConnectionAddress, DeviceName, TargetAddress string
	ESPStatus                                                    *espStatus
	ESPDiagnostics, ESPFirmware                                  string
	Token                                                        string
	Plan                                                         Plan
	Phases                                                       []Phase
	Index                                                        int
	ResetPending                                                 bool
}

// A capability is short lived, single use and bound to the exact controller
// connection and phase observed by the phone. Commands are never retried.
type companionTicket struct {
	token                   string
	until                   time.Time
	p                       transport
	started, stage, earlyAt time.Time
	index                   int
	epoch                   uint64
}

const companionClientTTL = 12 * time.Second

type companionClients struct {
	mu   sync.Mutex
	seen map[string]time.Time
}

func (s *companionClients) prune(now time.Time) {
	for k, t := range s.seen {
		if now.Sub(t) >= companionClientTTL {
			delete(s.seen, k)
		}
	}
}
func (s *companionClients) touch(host, id string, now time.Time) {
	key := "ip:" + host
	if len(id) == 36 {
		valid := true
		for i, c := range id {
			if i == 8 || i == 13 || i == 18 || i == 23 {
				if c != '-' {
					valid = false
				}
			} else if !strings.ContainsRune("0123456789abcdef", c) {
				valid = false
			}
		}
		if valid {
			key = "id:" + id
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.prune(now)
	if s.seen == nil {
		s.seen = make(map[string]time.Time)
	}
	if _, ok := s.seen[key]; ok || len(s.seen) < 128 {
		s.seen[key] = now
	}
}
func (s *companionClients) count(now time.Time) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.prune(now)
	return len(s.seen)
}

type companionSession struct {
	clients  companionClients
	mu       sync.Mutex
	closed   bool
	control  bool
	ticket   companionTicket
	esp      espStatus
	espEpoch uint64
	espBusy  bool
	espNext  time.Time
	scanBusy bool
	scanNext time.Time
}

// Explicit PC-side grant/revoke. Invalidate all outstanding capabilities.
func (s *companionSession) setControl(on bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return
	}
	s.control = on
	s.ticket = companionTicket{}
}
func (a *companionServer) setControl(on bool) {
	if a.session != nil {
		a.session.setControl(on)
		a.control = on
	}
}
func (s *companionSession) close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	s.ticket = companionTicket{}
}
func (s *companionSession) snapshot(c *Controller, out *companionSnapshot) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	s.snapshotLocked(c, out)
}
func (s *companionSession) snapshotLocked(c *Controller, out *companionSnapshot) {
	if s.closed {
		return
	}
	out.Plan, out.Index, out.ResetPending = c.e.Plan, c.e.Index, c.resetPending
	out.EarlyStop, out.CanReviewEarly = nil, false
	earlyAt := c.earlyDecisionAtLocked()
	if !earlyAt.IsZero() {
		d := *c.e.EarlyStop
		out.EarlyStop = &d
	}
	if !s.control {
		return
	}
	out.Control = true
	out.Connected = c.p != nil
	out.CanSelect = c.companionCanSelectLocked()
	out.TargetAddress = c.companionScanAddressLocked()
	out.ESPConfigured = out.TargetAddress != "" && validPairCode(c.companionPCCodeLocked(out.TargetAddress, time.Now()))
	out.CanConnect = c.companionCanConnectLocked()
	out.CanDisconnect = c.companionCanDisconnectLocked()
	out.CanStart = c.webReadyLocked() && c.companionTestControlLocked()
	out.CanClear = out.CanStart
	out.CanStop = c.p != nil
	out.CanReviewEarly = c.companionEarlyReadyLocked(time.Now())
	out.CanSkip = c.p != nil && c.companionTestControlLocked() && c.e.Running && c.e.State == "Ruhepause" && !c.resetPending && !c.stopUnconfirmed && c.last != nil && idleSample(*c.last) && time.Since(c.last.At) >= 0 && time.Since(c.last.At) <= 5*time.Second
	// Retain a token across polling only for the same connection/phase.
	t := s.ticket
	if t.token == "" || time.Now().After(t.until) || t.p != c.p || t.epoch != c.connectionEpoch || !t.started.Equal(c.e.Started) || !t.stage.Equal(c.e.StageAt) || t.index != c.e.Index || !t.earlyAt.Equal(earlyAt) {
		var b [32]byte
		if _, err := rand.Read(b[:]); err != nil {
			s.ticket = companionTicket{}
			return
		}
		t = companionTicket{hex.EncodeToString(b[:]), time.Now().Add(5 * time.Minute), c.p, c.e.Started, c.e.StageAt, earlyAt, c.e.Index, c.connectionEpoch}
		s.ticket = t
	}
	out.Token = t.token
}

type companionCommand struct {
	Action, Token, Mode string
	Address, Code       string
	Plan                Plan
	Confirm, Clear      bool
	DecisionAt          time.Time
}

func (s *companionSession) action(c *Controller, q companionCommand) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || !s.control {
		return fmt.Errorf("Fernsteuerung am PC deaktiviert / Remote control disabled")
	}
	if !q.Confirm {
		return fmt.Errorf("Bestätigung erforderlich / Confirmation required")
	}
	t := s.ticket
	if t.token == "" || !equalSecret(t.token, q.Token) || time.Now().After(t.until) {
		return companionFailure("TICKET_EXPIRED")
	}
	s.ticket = companionTicket{} // consume before any command, even when rejected
	c.mu.Lock()
	defer c.mu.Unlock()
	if t.p != c.p || t.epoch != c.connectionEpoch {
		return companionFailure("CONNECTION_CHANGED")
	}
	if q.Code != "" {
		return fmt.Errorf("ESP32 credentials must be configured on PC")
	}
	if q.Action != "stop" && (!t.started.Equal(c.e.Started) || !t.stage.Equal(c.e.StageAt) || t.index != c.e.Index || !t.earlyAt.Equal(c.earlyDecisionAtLocked())) {
		return companionFailure("CONNECTION_CHANGED")
	}
	switch q.Action {
	case "early_continue", "early_abort":
		if q.DecisionAt.IsZero() || !q.DecisionAt.Equal(t.earlyAt) || !q.DecisionAt.Equal(c.earlyDecisionAtLocked()) {
			return companionFailure("DECISION_CHANGED")
		}
		if !c.companionEarlyReadyLocked(time.Now()) {
			return companionFailure("DECISION_UNAVAILABLE")
		}
		if err := c.reviewEarlyLocked(q.DecisionAt, q.Action == "early_continue"); err != nil {
			return companionFailure("DECISION_UNAVAILABLE")
		}
		return nil
	case "connect":
		if q.Mode != "" {
			return c.companionSelectLocked(q)
		}
		return c.companionLinkLocked(q.Action)
	case "disconnect":
		return c.companionLinkLocked(q.Action)
	case "stop":
		if c.p == nil {
			return fmt.Errorf("Not connected")
		}
		return c.stopLocked()
	case "clear":
		if !c.webReadyLocked() || !c.companionTestControlLocked() {
			return fmt.Errorf("Frischer Stillstand erforderlich / Fresh idle data required")
		}
		return c.resetLocked()
	case "start":
		if q.Mode != "cycle" && q.Mode != "charge" && q.Mode != "discharge" {
			return fmt.Errorf("Ungültiger Modus / Invalid mode")
		}
		if !c.webReadyLocked() || !c.companionTestControlLocked() {
			return fmt.Errorf("Frischer Stillstand erforderlich / Fresh idle data required")
		}
		if err := q.Plan.validate(c.last.Product); err != nil {
			return err
		}
		c.webArm = nil
		return c.startWithClearLocked(q.Plan, q.Mode, q.Clear)
	case "skip":
		if !c.companionTestControlLocked() {
			return fmt.Errorf("Raw TCP: monitoring only")
		}
		return c.skipRestLocked(t.index, t.stage)
	default:
		return fmt.Errorf("Unbekannte Aktion / Unknown action")
	}
}

// Keep the measurement snapshot and command capability on the same connection epoch.
func (s *companionSession) capture(c *Controller, lang string) companionSnapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	c.mu.Lock()
	defer c.mu.Unlock()
	raw := c.viewPhaseLocked(true, -1)
	v := localizedView(raw, lang)
	protocolView := raw
	// The native diagnostic note can include private filesystem paths.
	// Show state and phase results, plus safe report notices, not raw errors.
	protocolView.Note = raw.State
	if c.reportNotice == "PDF-Prüfbericht automatisch gespeichert" {
		protocolView.Note += " | " + c.reportNotice
	} else if c.reportNotice != "" {
		protocolView.Note += " | PDF-Export fehlgeschlagen / PDF export failed"
	}
	out := companionSnapshot{Version: appVersion, Connected: v.Connected, Running: v.Running, Demo: v.Demo, StopUnconfirmed: v.StopUnconfirmed, State: v.State, Ah: v.Ah, Wh: v.Wh, Points: sampleGraph(v.Points, 0, 1000, true), Axes: v.GraphAxes, ETA: v.ETA, Results: v.Results, CycleProtocol: strings.TrimSpace(cycleProtocol(protocolView, lang)), Phases: v.Phases, Index: v.Index, ResetPending: v.ResetPending}
	if v.Last != nil {
		voltage, current := v.Last.V, v.Last.A
		out.Voltage = &voltage
		out.Current = &current
		out.SampleAt = v.Last.At
	}
	c.companionConnectionLocked(&out)
	s.companionStatusLocked(c, &out, lang)
	s.snapshotLocked(c, &out)
	return out
}
func companionHandler(c *Controller, password string) http.Handler {
	return companionHandlerWithSession(c, "battery", password, &companionSession{})
}
func companionHandlerWithSession(c *Controller, username, password string, session *companionSession) http.Handler {
	slots := make(chan struct{}, 4)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		host, _, _ := net.SplitHostPort(r.RemoteAddr)
		if !localIP(net.ParseIP(host)) {
			http.Error(w, "LAN only", 403)
			return
		}
		if r.TLS == nil {
			http.Error(w, "TLS required", 403)
			return
		}
		snapshot := r.URL.Path == "/api/app/v1/snapshot" && r.Method == http.MethodGet
		action := r.URL.Path == "/api/app/v1/action" && r.Method == http.MethodPost
		scan := r.URL.Path == "/api/app/v1/devices" && r.Method == http.MethodGet
		if !snapshot && !action && !scan {
			http.Error(w, "Method or route not allowed", 405)
			return
		}
		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
		default:
			http.Error(w, "Busy", 429)
			return
		}
		user, pass, ok := r.BasicAuth()
		if !ok || !equalSecret(user, username) || !equalSecret(pass, password) {
			time.Sleep(250 * time.Millisecond)
			http.Error(w, "Unauthorized", 401)
			return
		}
		if scan {
			session.mu.Lock()
			if session.closed || !session.control {
				session.mu.Unlock()
				http.Error(w, "Remote control disabled", 403)
				return
			}
			c.mu.Lock()
			canScan := c.companionCanSelectLocked()
			direct := c.companionScanAddressLocked()
			c.mu.Unlock()
			if !canScan {
				session.mu.Unlock()
				http.Error(w, "Device selection unavailable", 409)
				return
			}
			if session.scanBusy || time.Now().Before(session.scanNext) {
				session.mu.Unlock()
				http.Error(w, "Scan busy", 429)
				return
			}
			session.scanBusy = true
			session.scanNext = time.Now().Add(3 * time.Second)
			session.mu.Unlock()
			defer func() { session.mu.Lock(); session.scanBusy = false; session.mu.Unlock() }()
			d := scanCompanionESP(direct)
			c.mu.Lock()
			if !c.companionCanSelectLocked() {
				c.mu.Unlock()
				http.Error(w, "Device selection unavailable", 409)
				return
			}
			devices := c.companionScanLocked(d.Devices, time.Now())
			c.mu.Unlock()
			session.mu.Lock()
			allowed := !session.closed && session.control
			session.mu.Unlock()
			if !allowed {
				http.Error(w, "Remote control disabled", 403)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(struct {
				Devices []companionDevice
				Ports   []string
				Sent    bool
			}{devices, ports(), d.Sent})
			return
		}
		if action {
			// Native client only; no cross-origin browser mutation or arbitrary RPC.
			if r.Header.Get("Origin") != "" || r.Header.Get("X-BatteryLab-Action") != "1" || r.Header.Get("Content-Type") != "application/json" {
				http.Error(w, "Invalid request headers", 403)
				return
			}
			var q companionCommand
			d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
			d.DisallowUnknownFields()
			if err := d.Decode(&q); err != nil {
				http.Error(w, "Invalid action", 400)
				return
			}
			if err := d.Decode(new(any)); err != io.EOF {
				http.Error(w, "Invalid action", 400)
				return
			}
			if err := session.action(c, q); err != nil {
				http.Error(w, companionFailureCode(err), 409)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"accepted":true}`))
			return
		}
		lang := "de"
		if r.URL.Query().Get("lang") == "en" {
			lang = "en"
		}
		out := session.capture(c, lang)
		w.Header().Set("Content-Type", "application/json")
		if json.NewEncoder(w).Encode(out) == nil {
			session.clients.touch(host, r.Header.Get("X-BatteryLab-Client"), time.Now())
		}
	})
}
func (a *companionServer) start(c *Controller, password string) error {
	return a.startConfig(c, "battery", password, false)
}
func (a *companionServer) startConfig(c *Controller, user, password string, control bool) error {
	if a.running() {
		return fmt.Errorf("App-Zugang bereits aktiv")
	}
	if e := (webConfig{User: user, Password: password}).validate(); e != nil {
		return e
	}
	cert, pin, e := companionIdentity(dataDir())
	if e != nil {
		return e
	}
	l, e := net.Listen("tcp4", ":"+appPort)
	if e != nil {
		return e
	}
	a.fingerprint = pin
	a.addresses = []string{}
	addrs, _ := net.InterfaceAddrs()
	for _, addr := range addrs {
		ip, _, _ := net.ParseCIDR(addr.String())
		if ip.To4() != nil && ip.IsPrivate() {
			a.addresses = append(a.addresses, "https://"+ip.String()+":"+appPort)
		}
	}
	if len(a.addresses) == 0 {
		a.addresses = []string{"https://127.0.0.1:" + appPort}
	}
	a.session = &companionSession{control: control}
	a.user, a.password, a.control = user, password, control
	srv := &http.Server{Handler: companionHandlerWithSession(c, user, password, a.session), TLSConfig: &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12}, ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 5 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 10 * time.Second, MaxHeaderBytes: 4096}
	a.srv = srv
	go func() { _ = srv.ServeTLS(l, "", "") }()
	return nil
}
