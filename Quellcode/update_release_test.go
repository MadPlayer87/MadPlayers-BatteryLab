package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUpdateVersion(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{{"2.7.18", "2.7.17", true}, {"2.10.0", "2.9.9", true}, {"2.7.17", "2.7.17", false}, {"2.7.16", "2.7.17", false}, {"2.7.18-beta", "2.7.17", false}, {"02.7.18", "2.7.17", false}} {
		if newerVersion(c.a, c.b) != c.want {
			t.Fatal(c)
		}
	}
}
func TestUpdateRedirects(t *testing.T) {
	for _, a := range []string{"https://api.github.com/repos/a", "https://release-assets.githubusercontent.com/a"} {
		u, _ := url.Parse(a)
		if !allowedUpdateURL(u) {
			t.Fatal(a)
		}
	}
	for _, a := range []string{"https://github.com.evil.invalid/a", "https://x@github.com/a", "http://github.com/a", "https://github.com:444/a"} {
		u, _ := url.Parse(a)
		if allowedUpdateURL(u) {
			t.Fatal(a)
		}
	}
}
func TestUpdateSelect(t *testing.T) {
	n := "MadPlayers_BatteryLab_2.7.18.exe"
	base := "https://github.com/" + updateRepo + "/releases/download/v2.7.18/"
	r := releaseInfo{Tag: "v2.7.18", Assets: []updateAsset{{Name: n, URL: base + n, Size: 9}, {Name: "SHA256SUMS.txt", URL: base + "SHA256SUMS.txt", Size: 200}}}
	if x, e := selectUpdate(r, "2.7.17"); e != nil || x == nil || x.Version != "2.7.18" {
		t.Fatal(x, e)
	}
	if x, e := selectUpdate(r, "2.7.18"); e != nil || x != nil {
		t.Fatal(x, e)
	}
	r.Prerelease = true
	if _, e := selectUpdate(r, "2.7.17"); e == nil {
		t.Fatal("prerelease accepted")
	}
	r.Prerelease = false
	r.Assets[0].URL = "https://github.com/other/repo/releases/download/v2.7.18/" + n
	if _, e := selectUpdate(r, "2.7.17"); e == nil {
		t.Fatal("wrong repo accepted")
	}
}
func TestUpdateChecksum(t *testing.T) {
	b := []byte("verified")
	h := fmt.Sprintf("%x", sha256.Sum256(b))
	n := "test.exe"
	if got, e := checksumFor(h+"  "+n, n); got != h || e != nil {
		t.Fatal(got, e)
	}
	for _, s := range []string{h + "  wrong.exe", h + "  " + n + "\n" + h + "  " + n, "bad  " + n} {
		if _, e := checksumFor(s, n); e == nil {
			t.Fatal(s)
		}
	}
	p := filepath.Join(t.TempDir(), n)
	if e := os.WriteFile(p, b, 0600); e != nil {
		t.Fatal(e)
	}
	a := updateAsset{Name: n, Size: int64(len(b))}
	if e := verifyUpdateFile(p, a, h); e != nil {
		t.Fatal(e)
	}
	if e := verifyUpdateFile(p, a, strings.Repeat("0", 64)); e == nil {
		t.Fatal("bad checksum accepted")
	}
	a.Size--
	if e := verifyUpdateFile(p, a, h); e == nil {
		t.Fatal("bad size accepted")
	}
}
func TestReserveSoftwareUpdate(t *testing.T) {
	var c Controller
	c.e.Running = true
	if c.reserveSoftwareUpdate() {
		t.Fatal("running")
	}
	c.e.Running = false
	c.resetPending = true
	if c.reserveSoftwareUpdate() {
		t.Fatal("reset pending")
	}
	c.resetPending = false
	c.stopUnconfirmed = true
	if c.reserveSoftwareUpdate() {
		t.Fatal("stop unconfirmed")
	}
	c.stopUnconfirmed = false
	if !c.reserveSoftwareUpdate() || !c.maintenance || c.reserveSoftwareUpdate() {
		t.Fatal("reservation")
	}
	if c.companionCanSelectLocked() {
		t.Fatal("remote connect during update")
	}
	c.endMaintenance()
}

// Simulated GitHub responses: never contact the network during CI.
type updateMockTransport func(*http.Request) (*http.Response, error)

func (f updateMockTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestDownloadUpdateIntegrity(t *testing.T) {
	name := "MadPlayers_BatteryLab_2.7.19.exe"
	base := "https://github.com/" + updateRepo + "/releases/download/v2.7.19/"
	good := "verified EXE fixture"
	sum := fmt.Sprintf("%x  %s\n", sha256.Sum256([]byte(good)), name)
	rel := updateRelease{Version: "2.7.19", Binary: updateAsset{Name: name, URL: base + name, Size: int64(len(good))}, Checksums: updateAsset{Name: "SHA256SUMS.txt", URL: base + "SHA256SUMS.txt", Size: int64(len(sum))}}
	for _, tc := range []struct {
		name, body string
		ok         bool
	}{{"valid", good, true}, {"corrupt", strings.Repeat("x", len(good)), false}, {"short", good[:3], false}, {"oversize", good + "x", false}} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			client := &http.Client{Transport: updateMockTransport(func(r *http.Request) (*http.Response, error) {
				body := tc.body
				if r.URL.String() == rel.Checksums.URL {
					body = sum
				}
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
			})}
			f, e := downloadUpdateWithClient(context.Background(), rel, dir, client)
			if (e == nil) != tc.ok {
				t.Fatal(f, e)
			}
			entries, _ := os.ReadDir(dir)
			if tc.ok {
				if len(entries) != 1 || verifyUpdateFile(f.Path, rel.Binary, f.Hash) != nil {
					t.Fatal(entries)
				}
			} else if len(entries) != 0 {
				t.Fatal("partial file remains", entries)
			}
		})
	}
}
