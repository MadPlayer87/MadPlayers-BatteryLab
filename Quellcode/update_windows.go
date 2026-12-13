//go:build windows

package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
	"time"
)

type updateEvent struct {
	release          *updateRelease
	file             verifiedUpdate
	err              error
	download, manual bool
}

var updaterEvents = make(chan updateEvent, 1)
var updaterBusy bool
var updaterLatest *updateRelease
var updaterFile verifiedUpdate
var updaterClosing bool
var updaterChecked time.Time

func updateCaption() {
	s := "Updates"
	if updaterBusy {
		s = "Update …"
	} else if updaterLatest != nil {
		s = "↑ " + updaterLatest.Version
	}
	if get(idUpdate) != s {
		set(idUpdate, s)
		ccall(invalidate, controls[idUpdate], 0, 1)
	}
}
func requestUpdateCheck(manual bool) {
	if updaterBusy {
		return
	}
	updaterBusy = true
	updateCaption()
	go func() {
		r, e := checkRelease(context.Background())
		updaterEvents <- updateEvent{release: r, err: e, manual: manual}
	}()
}
func updateTick() {
	if updaterClosing || modalDialogOpen() || earlyDialogOpen {
		return
	}
	select {
	case ev := <-updaterEvents:
		updaterBusy = false
		updaterChecked = time.Now()
		if ev.err != nil {
			if ev.manual || ev.download {
				alert(bilingual("Update fehlgeschlagen: ", "Update failed: ") + ev.err.Error())
			}
		} else if ev.download {
			updaterFile = ev.file
			finishUpdate()
		} else {
			updaterLatest = ev.release
			updaterFile = verifiedUpdate{}
			if ev.manual && ev.release == nil {
				alert(bilingual("BatteryLab ist aktuell.", "BatteryLab is up to date."))
			}
		}
	default:
	}
	if updaterClosing {
		return
	}
	if !updaterBusy && (updaterChecked.IsZero() || time.Since(updaterChecked) >= 6*time.Hour) {
		requestUpdateCheck(false)
	}
	updateCaption()
}
func updateSafe() bool {
	ctrl.mu.Lock()
	defer ctrl.mu.Unlock()
	return ctrl.p == nil && !ctrl.e.Running && !ctrl.resetPending && !ctrl.stopUnconfirmed && !ctrl.maintenance
}
func openUpdate() {
	if updaterBusy {
		return
	}
	if updaterLatest == nil {
		requestUpdateCheck(true)
		return
	}
	if !updateSafe() {
		alert(bilingual("Test zuerst beenden, Stillstand bestätigen und Gerät trennen.", "Finish the test, confirm idle and disconnect the device first."))
		return
	}
	if updaterFile.Path != "" {
		finishUpdate()
		return
	}
	if !confirm(fmt.Sprintf(bilingual("Version %s von GitHub herunterladen? SHA-256 wird geprüft; die Windows-EXE ist nicht Authenticode-signiert. Die neue EXE bleibt im bisherigen Ordner, die alte bleibt als Rückfallversion erhalten.", "Download version %s from GitHub? SHA-256 is checked; the Windows EXE is not Authenticode signed. The new EXE stays in the same folder and the old one is retained."), updaterLatest.Version)) {
		return
	}
	path, e := os.Executable()
	if e != nil {
		alert(e.Error())
		return
	}
	r := *updaterLatest
	dir := filepath.Dir(path)
	updaterBusy = true
	updateCaption()
	go func() {
		p, e := downloadUpdate(context.Background(), r, dir)
		updaterEvents <- updateEvent{file: p, err: e, download: true, manual: true}
	}()
}
func finishUpdate() {
	if !updateSafe() {
		alert(bilingual("Update heruntergeladen. Gerät trennen und erneut auf Updates klicken.", "Update downloaded. Disconnect the device and click Updates again."))
		return
	}
	if !confirm(bilingual("Geprüfte neue Version jetzt starten und die bisherige Software schließen? Kein Test wird automatisch gestartet.", "Launch the verified new version and close the current app? No test will automatically start.")) {
		return
	}
	if !ctrl.reserveSoftwareUpdate() {
		alert(bilingual("Verbindung oder Test aktiv. Update verschoben.", "Connection or test active. Update deferred."))
		return
	}
	if e := verifyUpdateFile(updaterFile.Path, updaterLatest.Binary, updaterFile.Hash); e != nil {
		ctrl.endMaintenance()
		updaterFile = verifiedUpdate{}
		alert(e.Error())
		return
	}
	cmd := exec.Command(updaterFile.Path, "--update-wait-parent", strconv.Itoa(os.Getpid()))
	cmd.Dir = filepath.Dir(updaterFile.Path)
	if e := cmd.Start(); e != nil {
		ctrl.endMaintenance()
		alert(e.Error())
		return
	}
	_ = cmd.Process.Release()
	updaterClosing = true
	mobile.close()
	companion.close()
	ctrl.disconnect()
	ccall(up("DestroyWindow"), hwnd)
}
func waitUpdateParent() bool {
	if len(os.Args) != 3 || os.Args[1] != "--update-wait-parent" {
		return true
	}
	pid, e := strconv.ParseUint(os.Args[2], 10, 32)
	if e != nil || pid == 0 {
		return false
	}
	h, _, err := kernel.NewProc("OpenProcess").Call(0x00100000, 0, uintptr(pid))
	if h == 0 {
		return err == syscall.Errno(87)
	}
	defer kernel.NewProc("CloseHandle").Call(h)
	r, _, _ := kernel.NewProc("WaitForSingleObject").Call(h, 60000)
	return r == 0
}
