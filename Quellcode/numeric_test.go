package main

import "testing"

func TestNumericSyntax(t *testing.T) {
	for _, s := range []string{"", "0", "50,0", "3,650", ",", "2,", ",5"} {
		if !numericSyntax(s, false) {
			t.Errorf("rejected %q", s)
		}
	}
	for _, s := range []string{"50A", "abc", "2.5", "1,,2", "-1", "+5", "3 5", "1e2", "3\n", "3\t", "３", "²", "1234567890123", "3,5 V"} {
		if numericSyntax(s, false) {
			t.Errorf("accepted %q", s)
		}
	}
	if numericSyntax("1,0", true) || !numericSyntax("20", true) {
		t.Fatal("integer syntax")
	}
}
func TestNumericReplacement(t *testing.T) {
	for _, c := range []struct {
		old    string
		a, b   int
		insert string
		ok     bool
	}{{"3,650", 0, 5, "2,500", true}, {"3,650", 2, 2, ",", false}, {"3,650", 1, 2, ",", true}, {"50,0", 0, 4, "50A", false}, {"50,0", 4, 4, ".0", false}, {"50,0", 0, 4, "", true}, {"3,650", -1, 1, "0", false}, {"3,650", 2, 6, "0", false}} {
		if got := numericReplacement(c.old, c.a, c.b, c.insert, false); got != c.ok {
			t.Errorf("replacement %+v = %v", c, got)
		}
	}
}
func TestNumericValue(t *testing.T) {
	for _, s := range []string{"", ",", "3,", "2.5", "NaN", "1e2", " 5"} {
		if _, e := numericValue(s, false); e == nil {
			t.Errorf("parsed %q", s)
		}
	}
	for s, want := range map[string]float64{"3,650": 3.65, "2,500": 2.5, "50,0": 50, ",5": .5} {
		v, e := numericValue(s, false)
		if e != nil || v != want {
			t.Errorf("%q: %v %v", s, v, e)
		}
	}
	if _, e := numericValue("1,0", true); e == nil {
		t.Fatal("fractional cycles accepted")
	}
}
func TestNumericPresets(t *testing.T) {
	if len(parameterFields) != 8 {
		t.Fatal("field count")
	}
	a := make([]float64, 8)
	for i, f := range parameterFields {
		found := false
		for _, p := range f.presets {
			if p == f.initial {
				found = true
			}
			if _, e := numericValue(p, f.integer); e != nil {
				t.Errorf("%s: %v", f.label, e)
			}
		}
		if !found {
			t.Errorf("default missing: %s", f.label)
		}
		a[i], _ = numericValue(f.initial, f.integer)
	}
	p := Plan{a[0], a[1], a[2], a[3], a[4], a[5], a[7], int(a[6])}
	if e := p.validate(10); e != nil {
		t.Fatal(e)
	}
	if p.ChargeA != 50 || p.DischargeA != 50 || p.ChargeV != 3.65 || p.DischargeV != 2.5 || p.EndA != 5 {
		t.Fatal("changed user defaults")
	}
}
