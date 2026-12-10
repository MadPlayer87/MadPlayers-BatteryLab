package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

const measurementFolder = "MadPlayers Battery Lab Logs"

var measurementExecutable = os.Executable
var measurementNow = time.Now

func measurementBase() (string, error) {
	if runtime.GOOS == "linux" {
		if image := os.Getenv("APPIMAGE"); filepath.IsAbs(image) {
			return filepath.Dir(image), nil
		}
		if dir := os.Getenv("BATTERYLAB_PORTABLE_DIR"); filepath.IsAbs(dir) {
			return dir, nil
		}
	}
	exe, err := measurementExecutable()
	if err != nil {
		return "", fmt.Errorf("EXE-Pfad konnte nicht ermittelt werden: %w", err)
	}
	if !filepath.IsAbs(exe) {
		return "", fmt.Errorf("EXE-Pfad ist nicht absolut: %s", exe)
	}
	return filepath.Dir(exe), nil
}
func measurementRoot() (string, error) {
	base, err := measurementBase()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, measurementFolder), nil
}
func measurementDirAt(now time.Time) (string, error) {
	root, err := measurementRoot()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, now.Format("2006"), now.Format("01"), now.Format("02")), nil
}
func measurementDir() (string, error) { return measurementDirAt(measurementNow()) }
func ensureMeasurementDir() (string, error) {
	dir, err := measurementDir()
	if err != nil {
		return "", err
	}
	if err = os.MkdirAll(dir, 0700); err != nil {
		return "", fmt.Errorf("Messordner %s: %w", dir, err)
	}
	return dir, nil
}

// All individual exports have unique sub-second timestamps. An ongoing test
// retains its original path so its CSV and result/report stay together.
func measurementFile(suffix string) (string, error) {
	now := measurementNow()
	dir, err := measurementDirAt(now)
	if err != nil {
		return "", err
	}
	if err = os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	return filepath.Join(dir, now.Format("2006-01-02_15-04-05.000000000")+suffix), nil
}
