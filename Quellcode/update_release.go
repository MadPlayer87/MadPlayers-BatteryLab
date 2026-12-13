package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const updateRepo = "MadPlayer87/MadPlayers-BatteryLab-for-YPSDZ-0550-Battery-Tester"
const updateAPI = "https://api.github.com/repos/" + updateRepo + "/releases/latest"
const updateMaxAsset = 100 * 1024 * 1024

var updateVersionRE = regexp.MustCompile(`^(0|[1-9][0-9]{0,5})\.(0|[1-9][0-9]{0,5})\.(0|[1-9][0-9]{0,5})$`)
var updateHashRE = regexp.MustCompile(`^[0-9a-fA-F]{64}$`)

type updateAsset struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
	Size int64  `json:"size"`
}
type releaseInfo struct {
	Tag        string        `json:"tag_name"`
	Draft      bool          `json:"draft"`
	Prerelease bool          `json:"prerelease"`
	Assets     []updateAsset `json:"assets"`
}
type updateRelease struct {
	Version           string
	Binary, Checksums updateAsset
}

func newerVersion(candidate, current string) bool {
	a, b := updateVersionRE.FindStringSubmatch(candidate), updateVersionRE.FindStringSubmatch(current)
	if a == nil || b == nil {
		return false
	}
	for i := 1; i <= 3; i++ {
		x, _ := strconv.Atoi(a[i])
		y, _ := strconv.Atoi(b[i])
		if x != y {
			return x > y
		}
	}
	return false
}
func allowedUpdateURL(u *url.URL) bool {
	if u.Scheme != "https" || u.User != nil || u.Port() != "" {
		return false
	}
	switch u.Hostname() {
	case "api.github.com", "github.com", "release-assets.githubusercontent.com", "objects.githubusercontent.com", "github-releases.githubusercontent.com":
		return true
	}
	return false
}
func updateHTTP() *http.Client {
	return &http.Client{Timeout: 90 * time.Second, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) > 5 || !allowedUpdateURL(r.URL) {
			return fmt.Errorf("Untrusted update redirect")
		}
		return nil
	}}
}
func fetchUpdate(ctx context.Context, client *http.Client, address string) (*http.Response, error) {
	u, e := url.Parse(address)
	if e != nil || !allowedUpdateURL(u) {
		return nil, fmt.Errorf("Invalid update URL")
	}
	r, e := http.NewRequestWithContext(ctx, "GET", address, nil)
	if e != nil {
		return nil, e
	}
	r.Header.Set("User-Agent", "MadPlayers-BatteryLab/"+appVersion)
	r.Header.Set("Accept", "application/vnd.github+json, application/octet-stream, */*")
	resp, e := client.Do(r)
	if e != nil {
		return nil, e
	}
	if resp.StatusCode != 200 {
		resp.Body.Close()
		return nil, fmt.Errorf("GitHub HTTP %d", resp.StatusCode)
	}
	return resp, nil
}
func selectUpdate(info releaseInfo, current string) (*updateRelease, error) {
	v := strings.TrimPrefix(info.Tag, "v")
	if !updateVersionRE.MatchString(v) || info.Draft || info.Prerelease {
		return nil, fmt.Errorf("Invalid stable release")
	}
	if !newerVersion(v, current) {
		return nil, nil
	}
	names := []string{"MadPlayers_BatteryLab_" + v + ".exe", "SHA256SUMS.txt"}
	found := make([]updateAsset, 2)
	for _, a := range info.Assets {
		for i, n := range names {
			if a.Name != n {
				continue
			}
			if found[i].Name != "" || a.URL != "https://github.com/"+updateRepo+"/releases/download/"+info.Tag+"/"+n || a.Size <= 0 || a.Size > updateMaxAsset || i == 1 && a.Size > 256*1024 {
				return nil, fmt.Errorf("Invalid release asset")
			}
			found[i] = a
		}
	}
	if found[0].Name == "" || found[1].Name == "" {
		return nil, fmt.Errorf("Release assets incomplete")
	}
	return &updateRelease{v, found[0], found[1]}, nil
}
func checkRelease(ctx context.Context) (*updateRelease, error) {
	resp, e := fetchUpdate(ctx, updateHTTP(), updateAPI)
	if e != nil {
		return nil, e
	}
	defer resp.Body.Close()
	raw, e := io.ReadAll(io.LimitReader(resp.Body, 1024*1024+1))
	if e != nil {
		return nil, e
	}
	if len(raw) > 1024*1024 {
		return nil, fmt.Errorf("Release metadata too large")
	}
	var info releaseInfo
	if e = json.Unmarshal(raw, &info); e != nil {
		return nil, e
	}
	return selectUpdate(info, appVersion)
}
func checksumFor(raw, name string) (string, error) {
	result := ""
	for _, line := range strings.Split(raw, "\n") {
		f := strings.Fields(line)
		if len(f) == 2 && strings.TrimPrefix(f[1], "*") == name {
			if result != "" || !updateHashRE.MatchString(f[0]) {
				return "", fmt.Errorf("Invalid checksum entry")
			}
			result = strings.ToLower(f[0])
		}
	}
	if result == "" {
		return "", fmt.Errorf("Missing SHA-256 for %s", name)
	}
	return result, nil
}
func verifyUpdateFile(path string, asset updateAsset, expected string) error {
	info, e := os.Lstat(path)
	if e != nil {
		return e
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("Update must be a regular file")
	}
	f, e := os.Open(path)
	if e != nil {
		return e
	}
	defer f.Close()
	h := sha256.New()
	n, e := io.Copy(h, io.LimitReader(f, asset.Size+1))
	if e != nil {
		return e
	}
	if n != asset.Size || hex.EncodeToString(h.Sum(nil)) != expected {
		return fmt.Errorf("SHA-256 or size mismatch")
	}
	return nil
}

type verifiedUpdate struct{ Path, Hash string }

func downloadUpdate(ctx context.Context, r updateRelease, dir string) (verifiedUpdate, error) {
	return downloadUpdateWithClient(ctx, r, dir, updateHTTP())
}

func downloadUpdateWithClient(ctx context.Context, r updateRelease, dir string, client *http.Client) (verifiedUpdate, error) {
	resp, e := fetchUpdate(ctx, client, r.Checksums.URL)
	if e != nil {
		return verifiedUpdate{}, e
	}
	raw, e := io.ReadAll(io.LimitReader(resp.Body, 256*1024+1))
	resp.Body.Close()
	if e != nil {
		return verifiedUpdate{}, e
	}
	if int64(len(raw)) != r.Checksums.Size || len(raw) > 256*1024 {
		return verifiedUpdate{}, fmt.Errorf("Invalid checksum size")
	}
	sum, e := checksumFor(string(raw), r.Binary.Name)
	if e != nil {
		return verifiedUpdate{}, e
	}
	// Portable side-by-side install: never overwrite the current EXE or an unrelated file.
	path := filepath.Join(dir, r.Binary.Name)
	if _, e = os.Lstat(path); e == nil {
		if e = verifyUpdateFile(path, r.Binary, sum); e != nil {
			return verifiedUpdate{}, fmt.Errorf("Existing update file differs; remove it manually: %w", e)
		}
		return verifiedUpdate{path, sum}, nil
	} else if !os.IsNotExist(e) {
		return verifiedUpdate{}, e
	}
	f, e := os.CreateTemp(dir, ".BatteryLab-update-*.tmp")
	if e != nil {
		return verifiedUpdate{}, e
	}
	temp := f.Name()
	defer os.Remove(temp)
	defer f.Close()
	resp, e = fetchUpdate(ctx, client, r.Binary.URL)
	if e != nil {
		return verifiedUpdate{}, e
	}
	defer resp.Body.Close()
	h := sha256.New()
	n, e := io.Copy(io.MultiWriter(f, h), io.LimitReader(resp.Body, r.Binary.Size+1))
	if e != nil {
		return verifiedUpdate{}, e
	}
	if n != r.Binary.Size || hex.EncodeToString(h.Sum(nil)) != sum {
		return verifiedUpdate{}, fmt.Errorf("SHA-256 or size mismatch")
	}
	if e = f.Sync(); e != nil {
		return verifiedUpdate{}, e
	}
	if e = f.Close(); e != nil {
		return verifiedUpdate{}, e
	}
	if _, e = os.Lstat(path); !os.IsNotExist(e) {
		return verifiedUpdate{}, fmt.Errorf("Update destination already exists")
	}
	if e = os.Rename(temp, path); e != nil {
		return verifiedUpdate{}, e
	}
	return verifiedUpdate{path, sum}, nil
}

func (c *Controller) reserveSoftwareUpdate() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.p != nil || c.e.Running || c.resetPending || c.stopUnconfirmed || c.maintenance {
		return false
	}
	c.maintenance = true
	c.connectionEpoch++
	return true
}
