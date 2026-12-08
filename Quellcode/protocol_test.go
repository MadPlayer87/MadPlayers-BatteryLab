package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"math"
	"os"
	"strings"
	"testing"
)

func TestOriginalLogs(t *testing.T) {
	b, _ := os.ReadFile("trace.json")
	var rows []struct{ Direction, Hex string }
	if e := json.Unmarshal(b, &rows); e != nil {
		t.Fatal(e)
	}
	rx, tx := 0, 0
	for _, r := range rows {
		p, e := hex.DecodeString(strings.ReplaceAll(r.Hex, " ", ""))
		if e != nil {
			t.Fatal(e)
		}
		if r.Direction == "RX" {
			if _, e = decode(p); e != nil {
				t.Fatal(r.Hex, e)
			}
			rx++
		} else {
			if len(p) != 10 || bcc(p[1:8]) != p[8] {
				t.Fatal(r.Hex)
			}
			tx++
		}
	}
	if rx != 369 || tx != 27 {
		t.Fatal(rx, tx)
	}
	t.Logf("%d RX und %d TX validiert", rx, tx)
}
func TestCommands(t *testing.T) {
	cases := []struct {
		mode      string
		a, v, end float64
		want      string
	}{{"charge", 2, 3.64, 1, "FA2100C8017C006400F8"}, {"charge", 2.5, 3.64, 1, "FA21010A017C006433F8"}, {"discharge", 50, 2.55, 0, "FA0114C8010F0000D3F8"}}
	for _, c := range cases {
		b, e := startFrame(10, c.mode, c.a, c.v, c.end)
		if e != nil || !strings.EqualFold(hex.EncodeToString(b), c.want) {
			t.Fatal(c, b, e)
		}
	}
	if _, e := startFrame(10, "charge", 51, 3.65, 1); e == nil {
		t.Fatal("limit")
	}
	if _, e := startFrame(10, "charge", 2, 3.65, 2); e == nil {
		t.Fatal("end")
	}
}
func TestParse(t *testing.T) {
	b, _ := hex.DecodeString("FA0A14C81109003000C714C8010F00002AC1F8")
	s, e := decode(b)
	if e != nil || s.A != 50 || math.Abs(s.V-4.089) > 1e-8 || s.Ah != .48 {
		t.Fatal(s, e)
	}
	count := 0
	fn := func(Sample) { count++ }
	r := consume(append([]byte{3, 5}, b[:8]...), fn)
	r = consume(append(r, b[8:]...), fn)
	if count != 1 || len(r) != 0 {
		t.Fatal(count, r)
	}
	bad := append([]byte{}, b...)
	bad[17] ^= 1
	consume(append(bad, b...), fn)
	if count != 2 {
		t.Fatal(count)
	}
	if !bytes.Equal(frame(5, 0, 0, 0), []byte{250, 5, 0, 0, 0, 0, 0, 0, 5, 248}) {
		t.Fatal("connect")
	}
}

// Actual historical log: STOP retains counters; 08 clears Ah while idle.
// This older trace has a residual Wh field; it does not prove a full zero reset.
func TestOriginalClearTrace(t *testing.T) {
	var rows []struct{ Direction, Hex string }
	if err := json.Unmarshal(trace, &rows); err != nil {
		t.Fatal(err)
	}
	if rows[119].Direction != "TX" || rows[121].Direction != "TX" {
		t.Fatal("trace order")
	}
	parse := func(i int) Sample {
		b, e := hex.DecodeString(strings.ReplaceAll(rows[i].Hex, " ", ""))
		if e != nil {
			t.Fatal(e)
		}
		s, e := decode(b)
		if e != nil {
			t.Fatal(e)
		}
		return s
	}
	if rows[119].Hex != "FA 02 00 00 00 00 00 00 02 F8" || rows[121].Hex != "FA 08 00 00 00 00 00 00 08 F8" {
		t.Fatal("command mismatch")
	}
	before, after := parse(120), parse(122)
	if !idleSample(before) || !idleSample(after) || before.Ah <= 0 || after.Ah != 0 {
		t.Fatal(before, after)
	}
}
