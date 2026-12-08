//go:build !windows

package main

import (
	"fmt"
	"os"
)

type port struct{}

func openPort(string) (*port, error)    { return nil, fmt.Errorf("COM-Anbindung nur unter Windows") }
func (*port) Read([]byte) (int, error)  { return 0, fmt.Errorf("nicht unterstützt") }
func (*port) Write([]byte) (int, error) { return 0, fmt.Errorf("nicht unterstützt") }
func (*port) Close() error              { return nil }
func ports() []string                   { return []string{} }
func dataDir() string                   { p, _ := os.UserConfigDir(); return p + "/MadPlayer BatteryLab" }
