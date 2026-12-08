package main

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"
)

//go:embed mobile.html
var mobileHTML []byte

//go:embed mobile_en.html
var mobileHTMLEnglish []byte

type webConfig struct {
	User, Password string
	Control        bool
}

func randomPassword() string {
	b := make([]byte, 16)
	if _, e := rand.Read(b); e != nil {
		return ""
	}
	return hex.EncodeToString(b)
}
func (s webConfig) validate() error {
	if len(s.User) < 1 || len(s.User) > 64 || strings.Contains(s.User, ":") || strings.IndexFunc(s.User, func(r rune) bool { return unicode.IsControl(r) || unicode.IsSpace(r) || r > 126 }) >= 0 {
		return fmt.Errorf("Benutzername: 1–64 ASCII-Zeichen, ohne Leerzeichen oder Doppelpunkt")
	}
	if len(s.Password) < 12 || len(s.Password) > 128 || strings.IndexFunc(s.Password, unicode.IsControl) >= 0 {
		return fmt.Errorf("Passwort: 12–128 Bytes, ohne Steuerzeichen")
	}
	return nil
}

type mobileServer struct {
	srv        *http.Server
	controller *Controller
	addresses  []string
	config     webConfig
}

func (m *mobileServer) running() bool { return m.srv != nil }
func (m *mobileServer) close() {
	if m.controller != nil {
		m.controller.setWebControl(false)
	}
	if m.srv != nil {
		_ = m.srv.Close()
		m.srv = nil
	}
	m.controller = nil
	m.config = webConfig{}
}
func (m *mobileServer) info() string {
	return "Web-Interface\n" + strings.Join(m.addresses, "\n") + "\nBenutzer: " + m.config.User + "\nHTTP unverschlüsselt; nur vertrauenswürdiges LAN / VPN."
}
func localIP(ip net.IP) bool { return ip != nil && (ip.IsPrivate() || ip.IsLoopback()) }
func mobileHandler(c *Controller, token string) http.Handler {
	return webHandler(c, webConfig{User: "battery", Password: token})
}
func equalSecret(a, b string) bool {
	x, y := sha256.Sum256([]byte(a)), sha256.Sum256([]byte(b))
	return subtle.ConstantTimeCompare(x[:], y[:]) == 1
}
func sameOrigin(r *http.Request) bool {
	if r.Header.Get("Sec-Fetch-Site") == "cross-site" {
		return false
	}
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	u, e := url.Parse(origin)
	return e == nil && u.Scheme == "http" && strings.EqualFold(u.Host, r.Host) && u.Path == "" && u.User == nil
}
func webHandler(c *Controller, cfg webConfig) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lang := r.URL.Query().Get("lang")
		if lang != "en" && lang != "de" {
			if r.URL.Path == "/" {
				lang = language()
			} else {
				lang = "de"
			}
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		host, _, _ := net.SplitHostPort(r.RemoteAddr)
		if !localIP(net.ParseIP(host)) {
			http.Error(w, trFor(lang, "LAN only"), 403)
			return
		}
		user, pass, ok := r.BasicAuth()
		if !ok || !equalSecret(user, cfg.User) || !equalSecret(pass, cfg.Password) {
			w.Header().Set("WWW-Authenticate", `Basic realm="BatteryLab", charset="UTF-8"`)
			http.Error(w, trFor(lang, "Anmeldung erforderlich"), 401)
			return
		}
		if r.Method == "POST" && r.URL.Path == "/api/v1/action" {
			if !cfg.Control || r.Header.Get("X-BatteryLab-Control") != "1" || !sameOrigin(r) || r.Header.Get("Content-Type") != "application/json" {
				http.Error(w, trFor(lang, "Steuerung nicht erlaubt"), 403)
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, 1024)
			var req struct{ Action string }
			d := json.NewDecoder(r.Body)
			d.DisallowUnknownFields()
			if d.Decode(&req) != nil {
				http.Error(w, trFor(lang, "Ungültige Anfrage"), 400)
				return
			}
			if err := c.webAction(req.Action); err != nil {
				http.Error(w, displayFor(lang, err.Error()), 409)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"ok":true}`))
			return
		}
		if r.Method != "GET" {
			http.Error(w, trFor(lang, "Methode nicht erlaubt"), 405)
			return
		}
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			if lang == "en" {
				w.Write(mobileHTMLEnglish)
			} else {
				w.Write(mobileHTML)
			}
		case "/api/v1/snapshot":
			phase := -1
			if x, e := strconv.Atoi(r.URL.Query().Get("phase")); e == nil {
				phase = x
			}
			v := localizedView(c.viewPhase(true, phase), lang)
			v.Path = ""
			v.Name = ""
			if len(v.Points) > 2000 {
				v.Points, _ = graphPoints(v.Points, v.Phases, -1, 1800)
			}
			if v.Last != nil {
				s := *v.Last
				s.Raw = ""
				v.Last = &s
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(struct {
				View
				Web webState
			}{v, c.webStatus()})
		default:
			http.NotFound(w, r)
		}
	})
}
func (m *mobileServer) start(c *Controller, cfg webConfig) error {
	if m.running() {
		return fmt.Errorf("Web-Interface bereits aktiv")
	}
	if e := cfg.validate(); e != nil {
		return e
	}
	l, e := net.Listen("tcp4", ":8765")
	if e != nil {
		return e
	}
	m.config = cfg
	m.controller = c
	c.setWebControl(cfg.Control)
	m.addresses = []string{"http://127.0.0.1:8765"}
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		ip, _, _ := net.ParseCIDR(a.String())
		if ip.To4() != nil && ip.IsPrivate() {
			m.addresses = append(m.addresses, "http://"+ip.String()+":8765")
		}
	}
	m.srv = &http.Server{Handler: webHandler(c, cfg), ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 5 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 15 * time.Second, MaxHeaderBytes: 8192}
	srv := m.srv
	go srv.Serve(l)
	return nil
}
