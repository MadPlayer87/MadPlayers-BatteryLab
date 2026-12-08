package main

import (
	"fmt"
	"io"
	"net"
	"os"
	"testing"
	"time"
)

func TestRecordedOvershootStoppedAtZero(t *testing.T) {
	n := time.Now()
	s := Sample{At: n, Product: 10, V: 3.488}
	e := &Engine{}
	cmds := []byte{}
	send := func(b []byte) error { cmds = append(cmds, b[1]); return nil }
	if err := e.start(Plan{50, 3.65, 5, 50, 2.5, 5, 48, 1}, "cycle", s, n, send); err != nil {
		t.Fatal(err)
	}
	rows := []struct {
		ms  int
		raw string
	}{
		{590, "FA 0C 00 00 0E 80 00 00 00 00 14 C8 01 7D 02 14 2A 1E F8"},
		{2609, "FA 0C 02 2A 0E 84 00 00 00 00 14 C8 01 7D 02 14 2A 32 F8"},
		{4608, "FA 0C 07 43 0E 9B 00 01 00 03 14 C8 01 7D 02 14 2A 43 F8"},
		{6628, "FA 0C 0B 06 0E B9 00 02 00 07 14 C8 01 7D 02 14 2A 2F F8"},
		{8668, "FA 0C 0D 78 0E E3 00 04 00 0E 14 C8 01 7D 02 14 2A 02 F8"},
		{10668, "FA 0C 0E 77 0F 1B 00 06 00 14 14 C8 01 7D 02 14 2A EF F8"},
		{12657, "FA 0C 0E 15 0F 46 00 08 00 1C 14 C8 01 7D 02 14 2A D6 F8"},
		{12768, "FA 0C 0E 14 0F 4B 00 08 00 1C 14 C8 01 7D 02 14 2A DA F8"},
		{14768, "FA 02 00 00 0F 27 00 08 00 1C 14 C8 01 7D 02 14 2A A2 F8"},
	}
	for _, r := range rows {
		s = echoFrame(t, r.raw, n.Add(time.Duration(r.ms)*time.Millisecond))
		e.add(s, send)
	}
	if e.State != earlyCheckState || !e.Running || len(cmds) != 2 || cmds[1] != 2 || e.EarlyStop.PeakV != 3.675 {
		t.Fatal(e.State, e.Note, cmds)
	}
	// The actual log ends here. Subsequent idle frames are simulated.
	s.V = 3.60
	s.At = s.At.Add(2 * time.Second)
	e.add(s, send)
	s.At = s.At.Add(time.Millisecond)
	e.add(s, send)
	if e.State != earlyCheckState {
		t.Fatal("same-batch confirmation", e.State)
	}
	s.At = s.At.Add(2 * time.Second)
	e.add(s, send)
	if e.State != earlyDecisionState {
		t.Fatal(e.State, e.Note)
	}
	if err := e.reviewEarly(s.At, e.EarlyStop.DecisionAt, true, send); err != nil {
		t.Fatal(err)
	}
	if e.State != "Ruhepause" || e.Results[0].Status != earlyResult || len(cmds) != 2 {
		t.Fatal(e.State, e.Results, cmds)
	}
}

func TestHeartbeatRoamingRetryPolicy(t *testing.T) {
	for _, v := range []struct {
		auth bool
		n    int
		err  error
		d    time.Duration
		want bool
	}{
		{true, 0, os.ErrDeadlineExceeded, time.Second, true},
		{true, 0, os.ErrDeadlineExceeded, 3 * time.Second, false},
		{false, 0, os.ErrDeadlineExceeded, time.Second, false},
		{true, 1, os.ErrDeadlineExceeded, time.Second, false},
		{true, 0, io.EOF, time.Second, false},
	} {
		if retryHeartbeat(v.auth, v.n, v.err, v.d) != v.want {
			t.Fatal(v)
		}
	}
}

// A real timed-out heartbeat on the same connection must not tear it down;
// when the peer reads again the heartbeat and subsequent telemetry work.
func TestHeartbeatTimeoutThenSameSessionRecovers(t *testing.T) {
	client, server := net.Pipe()
	defer client.Close()
	defer server.Close()
	p := &tcpPort{Conn: client, guarded: true, authenticated: true}
	b := make([]byte, 1)
	if n, err := p.Read(b); n != 0 || err != nil || p.beatRetrySince.IsZero() {
		t.Fatalf("transient read = %d %v", n, err)
	}
	done := make(chan error, 1)
	go func() {
		_ = server.SetDeadline(time.Now().Add(2 * time.Second))
		var x [1]byte
		_, err := io.ReadFull(server, x[:])
		if err == nil && x[0] != 0 {
			err = fmt.Errorf("not heartbeat: %x", x)
		}
		if err == nil {
			_, err = server.Write([]byte{42})
		}
		done <- err
	}()
	if n, err := p.Read(b); n != 1 || err != nil || b[0] != 42 || !p.beatRetrySince.IsZero() {
		t.Fatalf("recovered read = %d %v %v", n, err, b)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestPeakReviewDoesNotAllowUnsafeIdleVoltage(t *testing.T) {
	e, _, _, _, _ := rampStop(t, "cycle", 33.8, 3.675, 3.675)
	if e.Running || e.State != "Abbruch" {
		t.Fatal(e.State, e.Note)
	}
}
