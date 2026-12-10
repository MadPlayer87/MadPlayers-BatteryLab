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
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const appPort = "8766"

type companionServer struct {
	srv         *http.Server
	addresses   []string
	fingerprint string
}

func (a *companionServer) running() bool { return a.srv != nil }
func (a *companionServer) close() {
	if a.srv != nil {
		_ = a.srv.Close()
		a.srv = nil
	}
	a.addresses = nil
	a.fingerprint = ""
}
func (a *companionServer) info() string {
	if !a.running() {
		return "App-Zugang deaktiviert / App access disabled"
	}
	return strings.Join(a.addresses, "\n") + "\nSHA-256: " + a.fingerprint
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

// No controller mutation or web control API is reachable through this listener.
// Return a deliberately limited snapshot; no raw frames, file paths or credentials.
type companionSnapshot struct {
	Version                                   string
	Connected, Running, Demo, StopUnconfirmed bool
	State                                     string
	Voltage, Current                          *float64
	Ah, Wh                                    float64
	SampleAt                                  time.Time
	Points                                    []Point
	Axes                                      GraphAxes
	ETA                                       PhaseETA
	Results                                   []Result
}

func companionHandler(c *Controller, password string) http.Handler {
	// Bound concurrent snapshot work, including failed authentication.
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
		if r.Method != http.MethodGet {
			http.Error(w, "Read only", 405)
			return
		}
		if r.URL.Path != "/api/app/v1/snapshot" {
			http.NotFound(w, r)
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
		if !ok || !equalSecret(user, "battery") || !equalSecret(pass, password) {
			time.Sleep(250 * time.Millisecond)
			http.Error(w, "Unauthorized", 401)
			return
		}
		lang := "de"
		if r.URL.Query().Get("lang") == "en" {
			lang = "en"
		}
		v := localizedView(c.viewPhase(true, -1), lang)
		s := companionSnapshot{Version: appVersion, Connected: v.Connected, Running: v.Running, Demo: v.Demo, StopUnconfirmed: v.StopUnconfirmed, State: v.State, Ah: v.Ah, Wh: v.Wh, Points: sampleGraph(v.Points, 0, 1000, true), Axes: v.GraphAxes, ETA: v.ETA, Results: v.Results}
		if v.Last != nil {
			voltage, current := v.Last.V, v.Last.A
			s.Voltage = &voltage
			s.Current = &current
			s.SampleAt = v.Last.At
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(s)
	})
}
func (a *companionServer) start(c *Controller, password string) error {
	if a.running() {
		return fmt.Errorf("App-Zugang bereits aktiv")
	}
	if e := (webConfig{User: "battery", Password: password}).validate(); e != nil {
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
	srv := &http.Server{Handler: companionHandler(c, password), TLSConfig: &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12}, ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 5 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 10 * time.Second, MaxHeaderBytes: 4096}
	a.srv = srv
	go func() { _ = srv.ServeTLS(l, "", "") }()
	return nil
}
