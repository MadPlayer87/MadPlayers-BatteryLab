package main

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
	"time"
)

type transport interface {
	Read([]byte) (int, error)
	Write([]byte) (int, error)
	Close() error
}

const bridgeMagic = "BLBRIDGE1\n"

type tcpPort struct {
	net.Conn
	guarded        bool
	authenticated  bool
	lastBeat       time.Time
	beatRetrySince time.Time
	writeMu        sync.Mutex
	closing        bool
}

func openTCP(address string, guarded bool) (*tcpPort, error) {
	return openTCPCode(address, guarded, "")
}
func openTCPCode(address string, guarded bool, code string) (*tcpPort, error) {
	address = strings.TrimSpace(address)
	host, port, err := net.SplitHostPort(address)
	if err != nil || host == "" || port == "" {
		return nil, fmt.Errorf("Adresse als IP:Port eingeben (z. B. 192.168.1.50:5000)")
	}
	conn, err := net.DialTimeout("tcp", address, 2*time.Second)
	if err != nil {
		return nil, err
	}
	p := &tcpPort{Conn: conn, guarded: guarded}
	if t, ok := conn.(*net.TCPConn); ok {
		_ = t.SetNoDelay(true)
		_ = t.SetKeepAlive(true)
		_ = t.SetKeepAlivePeriod(3 * time.Second)
	}
	if guarded {
		_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
		if code != "" {
			if !validPairCode(code) {
				conn.Close()
				return nil, fmt.Errorf("ESP32-Code: 64 Hexzeichen erforderlich")
			}
			challenge := make([]byte, 75) // BLBRIDGE2 + newline + 64 hex + newline
			if _, err = io.ReadFull(conn, challenge); err != nil || string(challenge[:10]) != "BLBRIDGE2\n" || challenge[74] != '\n' {
				conn.Close()
				return nil, fmt.Errorf("ESP32-Authentifizierung nicht erkannt")
			}
			raw, e := hex.DecodeString(string(challenge[10:74]))
			if e != nil {
				conn.Close()
				return nil, e
			}
			key, _ := hex.DecodeString(code)
			mac := hmac.New(sha256.New, key)
			var cn [32]byte
			if _, e = rand.Read(cn[:]); e != nil {
				conn.Close()
				return nil, e
			}
			mac.Write(raw)
			mac.Write(cn[:])
			mac.Write([]byte("client"))
			proof := hex.EncodeToString(cn[:]) + hex.EncodeToString(mac.Sum(nil)) + "\n"
			_ = conn.SetWriteDeadline(time.Now().Add(time.Second))
			if _, e = io.WriteString(conn, proof); e != nil {
				conn.Close()
				return nil, e
			}
			verify := make([]byte, 65)
			_, e = io.ReadFull(conn, verify)
			mac.Reset()
			mac.Write(raw)
			mac.Write(cn[:])
			mac.Write([]byte("server"))
			expected := hex.EncodeToString(mac.Sum(nil)) + "\n"
			if e != nil || !hmac.Equal(verify, []byte(expected)) {
				conn.Close()
				return nil, fmt.Errorf("ESP32-Code falsch oder Gegenstelle nicht authentifiziert")
			}
		}
		b := make([]byte, len(bridgeMagic))
		_, err = io.ReadFull(conn, b)
		if err != nil || string(b) != bridgeMagic {
			conn.Close()
			return nil, fmt.Errorf("BatteryLab-Watchdog-Bridge nicht erkannt (kein gültiger Handshake)")
		}
	}
	p.authenticated = guarded && code != ""
	return p, nil
}
func retryHeartbeat(authenticated bool, n int, err error, elapsed time.Duration) bool {
	e, ok := err.(net.Error)
	return authenticated && n == 0 && ok && e.Timeout() && elapsed < 3*time.Second
}

func (p *tcpPort) Read(b []byte) (int, error) {
	if p.guarded && time.Since(p.lastBeat) >= time.Second {
		n, e := p.Write([]byte{0})
		now := time.Now()
		if e != nil {
			// Only a zero-byte heartbeat timeout on the same authenticated
			// TCP session is retryable. Never retry a tester command or EOF.
			if p.beatRetrySince.IsZero() {
				p.beatRetrySince = now
			}
			if !retryHeartbeat(p.authenticated, n, e, now.Sub(p.beatRetrySince)) {
				return 0, e
			}
		} else if n != 1 {
			return 0, io.ErrShortWrite
		} else {
			p.lastBeat = now
			p.beatRetrySince = time.Time{}
		}
	}
	if e := p.SetReadDeadline(time.Now().Add(150 * time.Millisecond)); e != nil {
		return 0, e
	}
	n, e := p.Conn.Read(b)
	if t, ok := e.(net.Error); ok && t.Timeout() {
		return n, nil
	}
	return n, e
}
func (p *tcpPort) Write(b []byte) (int, error) {
	p.writeMu.Lock()
	defer p.writeMu.Unlock()
	if p.closing {
		return 0, net.ErrClosed
	}
	if e := p.SetWriteDeadline(time.Now().Add(500 * time.Millisecond)); e != nil {
		return 0, e
	}
	return p.Conn.Write(b)
}

// Final disconnect is serialized with the heartbeat writer. The bridge also
// handles EOF or lost heartbeats, so delivery is not required for recovery.
func (p *tcpPort) disconnect() error {
	p.writeMu.Lock()
	defer p.writeMu.Unlock()
	if p.closing {
		return nil
	}
	p.closing = true
	_ = p.Conn.SetWriteDeadline(time.Now().Add(500 * time.Millisecond))
	b := frame(6, 0, 0, 0)
	n, err := p.Conn.Write(b)
	if err == nil && n != len(b) {
		err = io.ErrShortWrite
	}
	if tcp, ok := p.Conn.(*net.TCPConn); ok {
		_ = tcp.CloseWrite()
	}
	closeErr := p.Conn.Close()
	if err != nil {
		return err
	}
	return closeErr
}

func tcpDialTimeout(err error) bool {
	var e *net.OpError
	return errors.As(err, &e) && e.Op == "dial" && e.Timeout()
}

// Close the old session without appending another command after RESTART.
func (p *tcpPort) closeAfterRestart() error {
	p.writeMu.Lock()
	defer p.writeMu.Unlock()
	p.closing = true
	return p.Conn.Close()
}
