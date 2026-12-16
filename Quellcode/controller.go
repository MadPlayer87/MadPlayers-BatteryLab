package main

import (
	_ "embed"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed trace.json
var trace []byte

type pendingClearStart struct {
	Plan    Plan
	Mode    string
	Product byte
}

type Controller struct {
	clearStart                      *pendingClearStart
	nextCell, testCell              CellSetup
	webControl                      bool
	webArm                          *webApproval
	mu                              sync.Mutex
	p                               transport
	remoteMode                      int
	companionAddress, companionCode string    // PC-selected authenticated ESP32 only; never exported
	companionLocalTarget            espDevice // exact selection from the local Windows UI
	companionLocalCode              string    // never exported; only usable for the selected address
	connectionEpoch                 uint64
	companionDiscovered             []espDevice
	companionDiscoveredAt           time.Time
	companionSelectionEpoch         uint64
	companionSelectionMode          string
	maintenance                     bool
	reconnectAfter                  time.Time
	name, note, path                string
	reportNotice                    string
	logTestStarted                  time.Time
	last                            *Sample
	e                               Engine
	f                               *os.File
	csv                             *csv.Writer
	demo                            bool
	monitor                         []Point
	monitorAt                       time.Time
	stopUnconfirmed                 bool
	stopIdle                        int
	liveReset                       bool
	resetPending                    bool
	resetAt                         time.Time
	clearIdle                       int
	clearTrace                      string
	monitorAh, monitorWh            float64
	monitorPrev                     *Sample
	monitorMode                     byte
}

func (c *Controller) send(b []byte) error {
	if c.p == nil {
		return fmt.Errorf("Nicht verbunden")
	}
	n, err := c.p.Write(b)
	if err == nil && n != len(b) {
		err = io.ErrShortWrite
	}
	return err
}
func (c *Controller) closeLog() {
	if c.f != nil {
		c.csv.Flush()
		c.f.Close()
		if len(c.e.Results) > 0 && !c.e.Running {
			if err := writeResults(strings.TrimSuffix(c.path, ".csv")+"_Ergebnis.csv", c.e.Results); err != nil {
				c.note += " | Ergebnis-CSV: " + err.Error()
			}
		}
		if !c.e.Running {
			base := strings.TrimSuffix(c.path, ".csv")
			if err := c.archiveReportLocked(base); err != nil {
				c.note += " | Berichtsarchiv: " + err.Error()
			}
			// Only finalize the real test belonging to this log. No report for
			// passive monitoring, demo, a failed pre-start or subsequent CLEAR.
			if !c.demo && !c.logTestStarted.IsZero() && c.logTestStarted.Equal(c.e.Started) && len(c.e.Points) > 0 {
				if err := saveReportPDF(base+"_Pruefbericht.pdf", c.reportLocked()); err != nil {
					c.reportNotice = "Automatischer PDF-Export fehlgeschlagen: " + err.Error()
				} else {
					c.reportNotice = "PDF-Prüfbericht automatisch gespeichert"
				}
			}
		}
		c.f = nil
		c.csv = nil
		c.logTestStarted = time.Time{}
	}
}
func (c *Controller) logStart() error {
	c.closeLog()
	path, err := measurementFile("_Zyklus.csv")
	if err != nil {
		return err
	}
	c.path = path
	f, err := os.OpenFile(c.path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	c.f = f
	f.Write([]byte{0xef, 0xbb, 0xbf})
	c.csv = csv.NewWriter(f)
	c.csv.Comma = ';'
	c.csv.Write([]string{"Zeitstempel", "Sekunden", "Phase", "Zyklus", "Status", "Moduscode", "Spannung_V", "Strom_A_signiert", "Leistung_W_signiert", "Phase_Ah", "Phase_Wh", "Geraet_Ah", "Geraet_Wh", "Sollstrom_A", "Sollspannung_V", "Rohdaten"})
	c.csv.Flush()
	return c.csv.Error()
}
func num(x float64, n int) string               { return strconv.FormatFloat(x, 'f', n, 64) }
func (c *Controller) connect(name string) error { return c.connectMode(name, 0) }
func (c *Controller) connectMode(name string, mode int) error {
	return c.connectWithCode(name, mode, "")
}
func (c *Controller) connectWithCode(name string, mode int, code string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.connectLocked(name, mode, code)
}

func (c *Controller) connectLocked(name string, mode int, code string) error {
	if c.p != nil {
		return fmt.Errorf("Bereits verbunden")
	}
	if c.maintenance {
		return fmt.Errorf("Firmware-Flash läuft / Firmware update in progress")
	}
	c.connectionEpoch++
	var p transport
	var err error
	if mode == 0 {
		name = strings.TrimSpace(name)
		if runtime.GOOS == "windows" {
			name = strings.ToUpper(name)
		}
		p, err = openPort(name)
	} else {
		p, err = openTCPCode(name, mode == 1, code)
	}
	if err != nil {
		return err
	}
	c.p = p
	c.remoteMode = mode
	c.name = name
	c.last = nil
	c.e = Engine{}
	c.testCell = c.nextCell
	c.monitor = nil
	c.monitorAh, c.monitorWh = 0, 0
	c.monitorPrev, c.monitorMode = nil, 0
	c.monitorAt = time.Now()
	c.path = ""
	c.demo = false
	c.stopUnconfirmed = false
	c.stopIdle = 0
	c.liveReset, c.resetPending = false, false
	c.clearIdle = 0
	c.note = "Warte auf Messdaten"
	if err = c.send(frame(5, 0, 0, 0)); err != nil {
		p.Close()
		c.p = nil
		return err
	}
	if mode == 1 && validPairCode(code) {
		if address, e := normalizeESPAddress(name); e == nil {
			c.companionAddress, c.companionCode = address, code
		}
	} else {
		c.companionAddress, c.companionCode = "", ""
	}
	go c.read(p)
	return nil
}
func (c *Controller) disconnect() { c.mu.Lock(); defer c.mu.Unlock(); c.disconnectLocked() }
func (c *Controller) disconnectLocked() {
	c.connectionEpoch++
	c.webArm = nil
	if c.p != nil {
		if c.e.Running {
			c.e.abort(time.Now(), "Verbindung getrennt", c.send)
			c.stopUnconfirmed = true
			c.stopIdle = 0
		}
		if c.stopUnconfirmed || (c.last != nil && active(c.last.Mode)) {
			_ = c.send(frame(2, 0, 0, 0))
			c.stopUnconfirmed = true
			c.stopIdle = 0
		}
		if tcp, ok := c.p.(*tcpPort); ok && tcp.guarded {
			_ = tcp.disconnect()
		} else {
			_ = c.send(frame(6, 0, 0, 0))
			c.p.Close()
		}
		c.p = nil
	}
	c.closeLog()
	if c.resetPending {
		c.clearLog("Verbindung getrennt; CLEAR nicht bestätigt")
	}
	c.resetPending = false
	c.clearStart = nil
	c.note = "Getrennt"
	if c.stopUnconfirmed {
		c.note += " | STOPP nicht bestätigt: Gerät vor Ort prüfen!"
	}
}
func (c *Controller) start(p Plan, mode string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.webArm = nil
	return c.startLocked(p, mode)
}

// Choose CLEAR before start, under the same controller lock. No start is sent until the actual device counters are confirmed.
func (c *Controller) startWithClear(p Plan, mode string, clear bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.webArm = nil
	return c.startWithClearLocked(p, mode, clear)
}
func (c *Controller) startWithClearLocked(p Plan, mode string, clear bool) error {
	if !clear {
		return c.startLocked(p, mode)
	}
	if c.remoteMode == 2 || !c.webReadyLocked() {
		return fmt.Errorf("Verbindung und bestätigter Stillstand erforderlich")
	}
	if mode != "cycle" && mode != "charge" && mode != "discharge" {
		return fmt.Errorf("Ungültiger Modus")
	}
	if err := p.validate(c.last.Product); err != nil {
		return err
	}
	if c.last.V < p.DischargeV-.05 || c.last.V > p.ChargeV+.05 {
		return fmt.Errorf("Startspannung außerhalb der eingestellten Zellgrenzen")
	}
	if err := c.resetLocked(); err != nil {
		return err
	}
	c.clearStart = &pendingClearStart{p, mode, c.last.Product}
	c.note += " | Teststart erst nach CLEAR-Bestätigung"
	return nil
}

var errEarlyDecisionChanged = fmt.Errorf("Frühstopp-Entscheidung nicht mehr gültig")

func (c *Controller) earlyDecisionAtLocked() time.Time {
	if c.e.Running && c.e.State == earlyDecisionState && c.e.EarlyStop != nil {
		return c.e.EarlyStop.DecisionAt
	}
	return time.Time{}
}
func (c *Controller) earlyDecisionPending(decisionAt time.Time) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return !decisionAt.IsZero() && c.earlyDecisionAtLocked().Equal(decisionAt)
}
func (c *Controller) reviewEarly(decisionAt time.Time, proceed bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.reviewEarlyLocked(decisionAt, proceed)
}
func (c *Controller) reviewEarlyLocked(decisionAt time.Time, proceed bool) error {
	if decisionAt.IsZero() || !c.earlyDecisionAtLocked().Equal(decisionAt) {
		return errEarlyDecisionChanged
	}
	if c.p == nil || c.stopUnconfirmed || c.resetPending {
		return fmt.Errorf("Frühstopp-Entscheidung nicht mehr gültig")
	}
	err := c.e.reviewEarly(time.Now(), decisionAt, proceed, c.send)
	if !c.e.Running && c.e.State == "Abbruch" {
		c.stopUnconfirmed = true
		c.stopIdle = 0
		c.closeLog()
	}
	return err
}
func (c *Controller) skipRest(index int, since time.Time) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.skipRestLocked(index, since)
}
func (c *Controller) skipRestLocked(index int, since time.Time) error {
	now := time.Now()
	if c.p == nil || !c.e.Running || c.e.State != "Ruhepause" || c.e.Index != index || !c.e.StageAt.Equal(since) || c.stopUnconfirmed || c.resetPending || c.last == nil || !idleSample(*c.last) || now.Sub(c.last.At) > 5*time.Second || now.Before(c.last.At) || c.last.Product != c.e.Product {
		return fmt.Errorf("Ruhepause nur bei frischem bestätigtem Stillstand überspringen")
	}
	if c.last.V < c.e.Plan.DischargeV-.05 || c.last.V > c.e.Plan.ChargeV+.05 {
		return fmt.Errorf("Spannung nach Ruhepause außerhalb der Grenzen")
	}
	if err := c.e.begin(now, c.send); err != nil {
		c.stopUnconfirmed = true
		c.stopIdle = 0
		c.closeLog()
		return err
	}
	return nil
}
func (c *Controller) startLocked(p Plan, mode string) error {
	if c.p == nil || c.last == nil || c.stopUnconfirmed || c.resetPending {
		return fmt.Errorf("Verbindung und bestätigter Stillstand erforderlich")
	}
	if c.remoteMode == 2 {
		return fmt.Errorf("Raw TCP: nur Monitoring und STOPP. Für automatische Steuerung Watchdog-Bridge verwenden.")
	}
	if c.e.Running {
		return fmt.Errorf("Test läuft bereits")
	}
	if err := p.validate(c.last.Product); err != nil {
		return err
	}
	if c.last.Mode > 2 || math.Abs(c.last.A) > .05 || time.Since(c.last.At) > 5*time.Second {
		return fmt.Errorf("Frische Stillstandsdaten erforderlich")
	}
	if c.last.V < p.DischargeV-.05 || c.last.V > p.ChargeV+.05 {
		return fmt.Errorf("Startspannung außerhalb der eingestellten Zellgrenzen")
	}
	if err := c.archiveLocked(); err != nil {
		return fmt.Errorf("Archiv: %w", err)
	}
	if err := c.logStart(); err != nil {
		return err
	}
	c.demo = false
	c.liveReset = false
	c.monitor = nil
	c.monitorAh, c.monitorWh = 0, 0
	c.monitorPrev, c.monitorMode = nil, 0
	c.monitorAt = time.Now()
	c.note = ""
	c.reportNotice = ""
	c.testCell = c.nextCell
	previousStart := c.e.Started
	err := c.e.start(p, mode, *c.last, time.Now(), c.send)
	if err == nil || !c.e.Started.Equal(previousStart) {
		c.logTestStarted = c.e.Started
	}
	if err != nil {
		c.stopUnconfirmed = c.e.State == "Abbruch"
		c.stopIdle = 0
		c.closeLog()
	}
	return err
}
func (c *Controller) stop() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.stopLocked()
}
func (c *Controller) stopLocked() error {
	c.webArm = nil
	if c.p == nil {
		return fmt.Errorf("Nicht verbunden")
	}
	if c.e.Running {
		if c.e.State == "Ruhepause" && c.last != nil && idleSample(*c.last) && time.Since(c.last.At) <= 5*time.Second {
			c.e.abortState(time.Now(), "Manuell gestoppt in Ruhepause")
		} else {
			c.e.abort(time.Now(), "Manuell gestoppt", c.send)
		}
		c.stopUnconfirmed = true
		c.stopIdle = 0
		c.closeLog()
		return nil
	}
	if c.resetPending {
		c.clearStart = nil
		c.clearLog("CLEAR durch STOPP abgebrochen")
		c.resetPending = false
		c.clearIdle = 0
		c.stopUnconfirmed = true
		c.stopIdle = 0
		c.note = "CLEAR abgebrochen – STOPP gesendet"
		return c.send(frame(2, 0, 0, 0))
	}
	if !c.stopUnconfirmed && c.last != nil && idleSample(*c.last) && time.Since(c.last.At) <= 5*time.Second {
		c.note = "Gerät steht bereits – Messwerte bleiben erhalten"
		return nil
	}
	err := c.send(frame(2, 0, 0, 0))
	c.stopUnconfirmed = true
	c.stopIdle = 0
	c.note = "STOPP gesendet – Bestätigung abwarten"
	return err
}

// Original btnContinue (English label Clear, language ID 179) invokes
// Battery.Continue, frame 08. Command 02 is STOP, not CLEAR.
// Send CLEAR only while idle; require real zero-counter acknowledgement.
func idleSample(s Sample) bool { return s.Mode <= 2 && math.Abs(s.A) <= .05 }
func (c *Controller) reset() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.resetLocked()
}
func (c *Controller) resetLocked() error {
	c.webArm = nil
	if c.resetPending {
		return fmt.Errorf("CLEAR wartet bereits auf Gerät")
	}
	if c.p == nil || c.e.Running || c.stopUnconfirmed || c.last == nil || !idleSample(*c.last) || time.Since(c.last.At) > 5*time.Second {
		return fmt.Errorf("CLEAR nur bei verbundenem Gerät und bestätigtem Stillstand; zuerst STOPP")
	}
	if err := c.archiveLocked(); err != nil {
		return fmt.Errorf("Archiv: %w", err)
	}
	trace, err := measurementFile("_CLEAR_Diagnose.txt")
	if err != nil {
		return err
	}
	c.clearTrace = trace
	if err := os.WriteFile(c.clearTrace, []byte("BatteryLab "+appVersion+" CLEAR-Diagnose\n"), 0600); err != nil {
		return err
	}
	c.resetPending = true
	c.resetAt = time.Now()
	c.clearIdle = 0
	c.clearLog(fmt.Sprintf("Vorher: Modus=%d A=%.2f Ah=%.2f Wh=%.2f RX=%s", c.last.Mode, c.last.A, c.last.Ah, c.last.Wh, c.last.Raw))
	cmd := frame(8, 0, 0, 0)
	c.clearLog(fmt.Sprintf("TX % X", cmd))
	if err := c.send(cmd); err != nil {
		c.resetPending = false
		c.clearLog("Sendefehler: " + err.Error())
		c.note = "CLEAR fehlgeschlagen – Messwerte erhalten"
		return err
	}
	c.note = "CLEAR (08) gesendet – warte auf Ah/Wh = 0 am Gerät"
	return nil
}
func (c *Controller) archiveLocked() error {
	// Preserve the graph and results as separate files before discarding them.
	p := c.e.Points
	if c.e.Started.IsZero() && !c.demo {
		p = c.monitor
	}
	if len(p) > 0 || len(c.e.Results) > 0 {
		base, err := measurementFile("_Archiv")
		if err != nil {
			return err
		}
		if len(p) > 0 {
			if err := writePoints(base+".csv", p, c.e.Phases); err != nil {
				return err
			}
		}
		if len(c.e.Results) > 0 {
			if err := writeResults(base+"_Ergebnis.csv", c.e.Results); err != nil {
				return err
			}
		}
		if err := c.archiveReportLocked(base); err != nil {
			return err
		}
	}
	return nil
}
func (c *Controller) clearLog(line string) {
	if c.clearTrace == "" {
		return
	}
	f, err := os.OpenFile(c.clearTrace, os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "%s %s\n", time.Now().Format(time.RFC3339Nano), line)
}
func (c *Controller) clearLocked() {
	c.clearLog("CLEAR bestätigt: zwei Stillstandsrahmen mit Ah=0 und Wh=0")
	c.closeLog()
	c.e = Engine{State: "Bereit"}
	c.testCell = c.nextCell
	c.monitor = nil
	c.monitorAh, c.monitorWh = 0, 0
	c.monitorPrev, c.monitorMode = nil, 0
	c.monitorAt = time.Now()
	c.demo = false
	c.path = ""
	c.resetPending = false
	c.liveReset = true
	c.note = "CLEAR bestätigt: Gerätezähler null, Messansicht geleert; Archiv erhalten"
}
func (c *Controller) resetTimeout(now time.Time) {
	if c.resetPending && now.Sub(c.resetAt) > 10*time.Second {
		c.clearStart = nil
		c.resetPending = false
		c.clearLog("Timeout: keine zwei Nullrahmen; Messwerte erhalten")
		c.note = "CLEAR nicht bestätigt – Werte erhalten | Diagnose im Messordner: " + filepath.Base(c.clearTrace)
	}
}
func (c *Controller) add(s Sample) {
	if s.Mode == 100 {
		return
	}
	c.resetTimeout(s.At)
	if c.webArm != nil && (!idleSample(s) || c.last == nil || s.Product != c.last.Product || s.At.Sub(c.last.At) > 5*time.Second) {
		c.webArm = nil
	}
	c.last = &s
	if c.resetPending {
		c.clearLog(fmt.Sprintf("RX %s | Modus=%d A=%.2f Ah=%.2f Wh=%.2f", s.Raw, s.Mode, s.A, s.Ah, s.Wh))
		if !idleSample(s) || (c.clearStart != nil && s.Product != c.clearStart.Product) {
			c.clearStart = nil
			c.resetPending = false
			c.clearIdle = 0
			c.stopUnconfirmed = true
			c.stopIdle = 0
			c.clearLog("Unerwarteter Betriebszustand; STOPP-Versuch")
			c.note = "CLEAR abgebrochen: Gerät nicht im Stillstand – Gerät prüfen"
			_ = c.send(frame(2, 0, 0, 0))
		} else if !s.At.Before(c.resetAt) && s.Ah == 0 && s.Wh == 0 {
			c.clearIdle++
			if c.clearIdle >= 2 {
				pending := c.clearStart
				c.clearStart = nil
				c.clearLocked()
				if pending != nil {
					if err := c.startLocked(pending.Plan, pending.Mode); err != nil {
						c.note = "CLEAR bestätigt; Teststart fehlgeschlagen: " + err.Error()
					}
				}
				return
			}
		} else {
			c.clearIdle = 0
		}
		if c.resetPending {
			return
		}
	}
	if c.stopUnconfirmed {
		if idleSample(s) {
			c.stopIdle++
			if c.stopIdle >= 2 {
				c.stopUnconfirmed = false
				c.stopIdle = 0
				c.note = "Stillstand bestätigt – Messwerte bleiben erhalten"
			}
		} else {
			c.stopIdle = 0
		}
	}
	if !c.e.Running {
		if !idleSample(s) {
			c.liveReset = false
		}
		if c.e.Started.IsZero() && !c.liveReset {
			// Hardware counters may accumulate across multiple operations or wrap.
			// Integrate only observed samples from the same active operation.
			// An idle connection starts at zero; never import a previous device total.
			if active(s.Mode) {
				mode := s.Mode
				if mode == 12 {
					mode = 11
				} // CC and CV belong to one charge phase.
				if c.monitorMode != mode {
					c.monitorAh, c.monitorWh = 0, 0
					c.monitorPrev = nil
				}
				if prev := c.monitorPrev; prev != nil && prev.Product == s.Product {
					dt := s.At.Sub(prev.At)
					if dt > 0 && dt <= 8*time.Second {
						h := dt.Hours()
						c.monitorAh += (math.Abs(prev.A) + math.Abs(s.A)) * 0.5 * h
						c.monitorWh += (math.Abs(prev.A)*prev.V + math.Abs(s.A)*s.V) * 0.5 * h
					}
				}
				c.monitorMode, c.monitorPrev = mode, &s
			} else {
				c.monitorMode, c.monitorPrev = 0, nil
			}
			a := s.A
			if s.Mode == 10 {
				a = -a
			}
			c.monitor = append(c.monitor, Point{s.At.Sub(c.monitorAt).Seconds(), s.V, a, c.monitorAh, c.monitorWh, -1})
			if len(c.monitor) > 100000 {
				c.monitor = c.monitor[1000:]
			}
		}
		return
	}
	idx := c.e.Index
	phase := c.e.Phases[idx]
	c.e.add(s, c.send)
	if c.csv != nil {
		a := s.A
		if phase.Mode == "discharge" {
			a = -a
		}
		// Preserve the reported current for diagnostics, even if the status says idle.
		name := phase.Name
		if c.e.State == "Ruhepause" && idx == c.e.Index {
			name = "Ruhepause"
		}
		c.csv.Write([]string{s.At.Format(time.RFC3339Nano), num(s.At.Sub(c.e.Started).Seconds(), 3), name, strconv.Itoa(phase.Round), c.e.State, strconv.Itoa(int(s.Mode)), num(s.V, 3), num(a, 2), num(a*s.V, 3), num(c.e.Ah, 6), num(c.e.Wh, 6), num(s.Ah, 2), num(s.Wh, 2), num(s.SetA, 2), num(s.SetV, 2), s.Raw})
		c.csv.Flush()
		if err := c.csv.Error(); err != nil && c.e.Running {
			c.e.abort(time.Now(), "CSV-Schreibfehler: "+err.Error(), c.send)
		}
	}
	if !c.e.Running {
		c.stopUnconfirmed = c.e.State == "Abbruch"
		c.stopIdle = 0
		c.closeLog()
	}
}
func (c *Controller) read(p transport) {
	buf := []byte{}
	tmp := make([]byte, 1024)
	lastConnect := time.Now()
	for {
		n, err := p.Read(tmp)
		c.mu.Lock()
		if c.p != p {
			c.mu.Unlock()
			return
		}
		if err != nil {
			if c.e.Running {
				c.e.abort(time.Now(), "Geräteverbindung verloren", c.send)
				c.stopUnconfirmed = true
				c.stopIdle = 0
			}
			c.disconnectLocked()
			c.note = "Verbindungsfehler: " + err.Error() + " | Gerät vor Ort prüfen"
			c.mu.Unlock()
			return
		}
		if n > 0 {
			buf = consume(append(buf, tmp[:n]...), c.add)
		}
		now := time.Now()
		c.resetTimeout(now)
		if c.last == nil && now.Sub(lastConnect) > time.Second {
			_ = c.send(frame(5, 0, 0, 0))
			lastConnect = now
		}
		if c.e.Running {
			c.e.tick(now, c.send)
			if !c.e.Running {
				c.stopUnconfirmed = c.e.State == "Abbruch"
				c.stopIdle = 0
				c.closeLog()
			}
		}
		c.mu.Unlock()
	}
}

type View struct {
	ETA                                       PhaseETA
	Cell                                      CellSetup `json:"-"`
	NextCell                                  CellSetup `json:"-"`
	Connected, Running, Demo, StopUnconfirmed bool
	LiveReset, ResetPending                   bool
	HasPoints                                 bool
	Name, Note, Path, State                   string
	Last                                      *Sample
	Points                                    []Point
	Results                                   []Result
	Phases                                    []Phase
	Index                                     int
	RemoteMode                                int
	GraphLabel                                string
	GraphAxes                                 GraphAxes
	RestSince                                 time.Time        `json:"-"`
	EarlyStop                                 *EarlyChargeStop `json:"-"`
	// Full-resolution, read-only snapshot for native mouse hit testing; not exported to LAN JSON.
	hoverPoints            []Point
	hoverOrigin            float64
	Ah, Wh                 float64
	PhaseStartV, PhaseEndV *float64
}

func (c *Controller) view(graph bool) View { return c.viewPhase(graph, -1) }
func (c *Controller) viewPhase(graph bool, phase int) View {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.viewPhaseLocked(graph, phase)
}
func (c *Controller) viewPhaseLocked(graph bool, phase int) View {
	v := View{Connected: c.p != nil, Running: c.e.Running, Demo: c.demo, StopUnconfirmed: c.stopUnconfirmed, RemoteMode: c.remoteMode, Name: c.name, Note: c.note, Path: c.path, State: c.e.State, Last: c.last, Results: append([]Result{}, c.e.Results...), Phases: append([]Phase{}, c.e.Phases...), Index: c.e.Index, Ah: c.e.Ah, Wh: c.e.Wh}
	v.Cell, v.NextCell = c.testCell, c.nextCell
	if c.e.Running && c.e.State == earlyDecisionState && c.e.EarlyStop != nil {
		d := *c.e.EarlyStop
		v.EarlyStop = &d
	}
	if c.e.State == "Ruhepause" {
		v.RestSince = c.e.StageAt
	}
	if !c.demo {
		v.ETA = phaseETA(&c.e, c.testCell, time.Now())
	} else {
		v.ETA = PhaseETA{Method: "Simulation"}
	}
	v.LiveReset, v.ResetPending = c.liveReset, c.resetPending
	v.PhaseStartV, v.PhaseEndV = c.e.PhaseStartV, c.e.PhaseEndV
	if c.e.Note != "" {
		v.Note = c.e.Note
		if c.note != "" {
			v.Note += " | " + c.note
		}
	}
	if c.reportNotice != "" {
		if v.Note != "" {
			v.Note += " | "
		}
		v.Note += c.reportNotice
	}
	if !c.demo && c.e.Running && c.remoteMode == 1 && c.last != nil && time.Since(c.last.At) > 3*time.Second && time.Since(c.last.At) <= 8*time.Second {
		v.Note += " | Netzwerk/Messdaten verzögert – warte auf frische Werte"
		v.Last = nil
	}
	if !c.demo && (c.p == nil || (c.last != nil && time.Since(c.last.At) > 8*time.Second)) {
		v.Last = nil
		if c.p != nil {
			v.Note += " | Messdaten veraltet – Strom unbekannt"
		}
	}
	if c.liveReset {
		v.Ah, v.Wh = 0, 0
	} else if c.e.Running && c.e.State == "Ruhepause" {
		// The completed phase is retained in Results and historical charts.
		v.Ah, v.Wh = 0, 0
	} else if c.e.Started.IsZero() && !c.demo {
		v.Ah, v.Wh = c.monitorAh, c.monitorWh
	} else if v.Last != nil && len(v.Phases) == 0 {
		v.Ah, v.Wh = v.Last.Ah, v.Last.Wh
	}
	if c.stopUnconfirmed {
		v.Note += " | STOPP nicht bestätigt"
	}
	if v.Last != nil && v.Connected && v.Last.Mode <= 2 && !idleSample(*v.Last) && !(c.e.Running && ((c.e.State == "Stoppbestätigung" && !c.e.IdleTransitionAt.IsZero()) || (c.e.State == earlyCheckState && c.e.EchoTransition))) {
		v.Note += " | Strom trotz Stoppstatus – Gerät prüfen!"
	}
	v.HasPoints = len(c.e.Points) > 0 || (c.e.Started.IsZero() && !c.demo && len(c.monitor) > 0)
	if graph {
		p := c.e.Points
		if c.e.Started.IsZero() && !c.demo {
			p = c.monitor
		}
		v.hoverPoints, v.hoverOrigin, v.GraphLabel = graphSource(p, v.Phases, phase)
		v.GraphAxes = graphAxes(v.hoverPoints, c.e.Plan, v.Phases, phase)
		v.Points = sampleGraph(v.hoverPoints, v.hoverOrigin, 12000, true)

	}
	return v
}
func (c *Controller) demoCycle() error { return c.demoCycleN(1) }
func (c *Controller) demoCycleN(n int) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.p != nil {
		return fmt.Errorf("Zuerst Gerät trennen")
	}
	if n < 1 || n > 20 {
		return fmt.Errorf("Demo: 1–20 Zyklen")
	}
	e, err := simulateCycles(n)
	if err != nil {
		return err
	}
	c.e = e
	c.testCell = c.nextCell
	c.last = e.Latest
	c.demo = true
	c.liveReset = false
	c.note = "SIMULATION – synthetische Messwerte, kein Gerät verbunden"
	c.path = ""
	return nil
}
func (c *Controller) demoOriginal() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.p != nil {
		return fmt.Errorf("Zuerst Gerät trennen")
	}
	var rows []struct{ Direction, Hex string }
	if err := json.Unmarshal(trace, &rows); err != nil {
		return err
	}
	e := Engine{State: "Original-Log", Note: "Historische Messdaten; Zeitabstand angenommen (2 s)"}
	i := 0
	for _, r := range rows {
		if r.Direction != "RX" {
			continue
		}
		b, _ := hex.DecodeString(strings.ReplaceAll(r.Hex, " ", ""))
		s, err := decode(b)
		if err != nil || s.Mode == 100 {
			continue
		}
		a := s.A
		if s.Mode == 10 {
			a = -a
		}
		e.Points = append(e.Points, Point{float64(i * 2), s.V, a, s.Ah, s.Wh, -1})
		e.Latest = &s
		i++
	}
	c.e = e
	c.testCell = c.nextCell
	c.demo = true
	c.liveReset = false
	c.last = e.Latest
	c.note = "Original-Log – keine Live-Messung"
	c.path = ""
	return nil
}
func (c *Controller) export(path string) error {
	c.mu.Lock()
	phases := append([]Phase{}, c.e.Phases...)
	p := c.e.Points
	if c.e.Started.IsZero() && !c.demo {
		p = c.monitor
	}
	points := append([]Point{}, p...)
	c.mu.Unlock()
	return writePoints(path, points, phases)
}
func writePoints(path string, points []Point, phases []Phase) error {
	if len(points) == 0 {
		return fmt.Errorf("Keine Daten")
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	f.Write([]byte{0xef, 0xbb, 0xbf})
	w := csv.NewWriter(f)
	w.Comma = ';'
	w.Write([]string{"Sekunden", "Phase", "Spannung_V", "Strom_A_signiert", "Phase_Ah", "Phase_Wh"})
	for _, p := range points {
		name := "Ruhe/Monitor"
		if p.Phase >= 0 && p.Phase < len(phases) {
			name = fmt.Sprintf("%d %s", phases[p.Phase].Round, phases[p.Phase].Name)
		}
		w.Write([]string{num(p.T, 3), name, num(p.V, 3), num(p.A, 3), num(p.Ah, 6), num(p.Wh, 6)})
	}
	w.Flush()
	return w.Error()
}

func writeResults(path string, rs []Result) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	f.Write([]byte{0xef, 0xbb, 0xbf})
	w := csv.NewWriter(f)
	w.Comma = ';'
	w.Write([]string{"Zyklus", "Phase", "Status", "Dauer_s", "Kapazitaet_Ah", "Energie_Wh", "Sollstrom_A", "Sollspannung_V", "Endstrom_A", "Startspannung_V_Leerlauf", "Endspannung_V_letzter_Aktivwert", "Startspannung_Zeit", "Endspannung_Zeit"})
	for _, r := range rs {
		w.Write([]string{strconv.Itoa(r.Phase.Round), r.Phase.Name, r.Status, num(r.Duration.Seconds(), 3), num(r.Ah, 6), num(r.Wh, 6), num(r.Phase.A, 2), num(r.Phase.V, 2), num(r.Phase.End, 2), voltageCSV(r.StartV), voltageCSV(r.EndV), stamp(r.StartAt), stamp(r.EndAt)})
	}
	w.Flush()
	return w.Error()
}

func voltageCSV(v *float64) string {
	if v == nil {
		return ""
	}
	return num(*v, 3)
}
func voltageLabel(v *float64) string {
	if v == nil {
		return "—"
	}
	return num(*v, 3) + " V"
}
func stamp(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(time.RFC3339Nano)
}

// The bridge separately checks two fresh idle frames and authenticated session.
// This operation never sends a tester command and cannot restart an active cycle.
func (c *Controller) restartESP() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	p, ok := c.p.(*tcpPort)
	if !ok || !p.authenticated || c.e.Running || c.stopUnconfirmed || c.resetPending || c.last == nil || !idleSample(*c.last) || time.Since(c.last.At) > 3*time.Second {
		return fmt.Errorf("ESP32-Neustart nur bei bestätigtem Stillstand und aktiver ESP32-Verbindung")
	}
	c.webArm = nil
	if err := c.send(frame(0x7e, 0, 0, 0)); err != nil {
		return err
	}
	_ = p.closeAfterRestart()
	c.p = nil
	c.reconnectAfter = time.Now().Add(60 * time.Second)
	c.disconnectLocked()
	c.note = "ESP32-Neustart angefordert – Status abwarten"
	return nil
}
