package main

import (
	"fmt"
	"strconv"
	"strings"
)

// Editable presets are suggestions, not additional device limits.
const numericMaxLen = 12

var parameterFields = []struct {
	label, initial string
	integer        bool
	presets        []string
}{
	{"Ladestrom (A)", "50,0", false, []string{"0,1", "0,5", "1,0", "2,0", "5,0", "10,0", "15,0", "20,0", "25,0", "30,0", "35,0", "40,0", "45,0", "50,0"}},
	{"Ladeschluss (V)", "3,650", false, []string{"3,400", "3,450", "3,500", "3,550", "3,600", "3,650"}},
	{"Endstrom (A)", "5,0", false, []string{"0,1", "0,2", "0,5", "1,0", "2,0", "3,0", "4,0", "5,0", "6,0", "8,0", "10,0"}},
	{"Entladestrom (A)", "50,0", false, []string{"0,1", "0,5", "1,0", "2,0", "5,0", "10,0", "15,0", "20,0", "25,0", "30,0", "35,0", "40,0", "45,0", "50,0"}},
	{"Entladeschluss (V)", "2,500", false, []string{"2,500", "2,550", "2,600", "2,650", "2,700", "2,750", "2,800", "2,900", "3,000", "3,100", "3,200"}},
	{"Ruhepause (min)", "5", false, []string{"0", "1", "2", "5", "10", "15", "20", "30", "60", "120"}},
	{"Entladezyklen", "1", true, []string{"1", "2", "3", "4", "5", "10", "15", "20"}},
	{"Max. Phase (h)", "48", false, []string{"1", "2", "4", "8", "12", "24", "48", "72", "96", "168"}},
}

// Empty and comma-only intermediate text is allowed while editing, never at start.
func numericSyntax(s string, integer bool) bool {
	if len(s) > numericMaxLen {
		return false
	}
	comma := false
	for _, c := range s {
		if c >= '0' && c <= '9' {
			continue
		}
		if c == ',' && !integer && !comma {
			comma = true
			continue
		}
		return false
	}
	return true
}
func numericReplacement(old string, start, end int, insert string, integer bool) bool {
	if start < 0 || end < start || end > len(old) {
		return false
	}
	return numericSyntax(old[:start]+insert+old[end:], integer)
}
func numericValue(s string, integer bool) (float64, error) {
	if !numericSyntax(s, integer) || s == "" || s == "," || strings.HasSuffix(s, ",") {
		return 0, fmt.Errorf("Nur Ziffern%s und vollständige Zahl eingeben", map[bool]string{true: "", false: " und ein Komma"}[integer])
	}
	return strconv.ParseFloat(strings.ReplaceAll(s, ",", "."), 64)
}
