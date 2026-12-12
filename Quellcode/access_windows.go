//go:build windows

package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func accessFlagPath(name string) string { return filepath.Join(dataDir(), name+"-autostart") }
func accessEnabled(name string) bool {
	b, e := os.ReadFile(accessFlagPath(name))
	return e == nil && string(b) == "1"
}
func setAccessEnabled(name string, on bool) error {
	p := accessFlagPath(name)
	if !on {
		e := os.Remove(p)
		if os.IsNotExist(e) {
			return nil
		}
		return e
	}
	if e := os.MkdirAll(dataDir(), 0700); e != nil {
		return e
	}
	return os.WriteFile(p, []byte("1"), 0600)
}
func restoreAccess() {
	if accessEnabled("Companion") {
		if cfg, ok := appStoredLogin(); ok {
			if e := companion.startConfig(&ctrl, cfg.User, cfg.Password, accessEnabled("Companion-control")); e != nil {
				alert(fmt.Sprintf("App-Autostart: %v", e))
			}
		} else {
			alert("App-Autostart: gespeicherte Zugangsdaten fehlen. App-Zugang erneut einrichten.")
		}
	}
	if accessEnabled("Web") {
		if cfg, ok := storedWebConfig(); ok {
			cfg.Control = false
			if e := mobile.start(&ctrl, cfg); e != nil {
				alert(fmt.Sprintf("Web-Autostart: %v", e))
			}
		} else {
			alert("Web-Autostart: gespeicherte Zugangsdaten fehlen. Web-Zugang erneut einrichten.")
		}
	}
}
