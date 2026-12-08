package main

import (
	"fmt"
	"math"
	"time"
)

type Sample struct {
	At      time.Time `json:"at"`
	Mode    byte      `json:"mode"`
	Product byte      `json:"product"`
	V       float64   `json:"v"`
	A       float64   `json:"a"`
	Ah      float64   `json:"ah"`
	Wh      float64   `json:"wh"`
	SetA    float64   `json:"setA"`
	SetV    float64   `json:"setV"`
	End     float64   `json:"end"`
	Raw     string    `json:"raw"`
}

func bcc(p []byte) byte {
	var x byte
	for _, b := range p {
		x ^= b
	}
	return x % 240
}
func frame(cmd byte, a, b, c int) []byte {
	p := []byte{cmd, byte(a / 240), byte(a % 240), byte(b / 240), byte(b % 240), byte(c / 240), byte(c % 240)}
	return append(append([]byte{0xfa}, p...), bcc(p), 0xf8)
}
func decode(p []byte) (Sample, error) {
	s := Sample{}
	if len(p) != 19 || p[0] != 0xfa || p[18] != 0xf8 || bcc(p[1:17]) != p[17] {
		return s, fmt.Errorf("Ungültiger Rahmen / BCC")
	}
	n := func(i int) float64 { return float64(int(p[i])*240 + int(p[i+1])) }
	scale := 10.
	if p[16]&0xf0 >= 32 {
		scale = 100
	}
	s = Sample{time.Now(), p[1], p[16] & 15, n(4) / 1000, n(2) / 100, n(6) / scale, n(8) / scale, n(10) / 100, n(12) / 100, n(14) / 100, fmt.Sprintf("% X", p)}
	return s, nil
}
func active(m byte) bool { return m >= 10 && m <= 12 }
func startFrame(product byte, mode string, a, v, end float64) ([]byte, error) {
	maxA, maxV, maxEnd, minA := 50., 5., 10., .1
	if product == 11 {
		maxA, maxV, maxEnd, minA = 10, 30, 2, .5
	} else if product != 10 {
		return nil, fmt.Errorf("Unbekanntes Modell")
	}
	if math.IsNaN(a) || math.IsNaN(v) || math.IsNaN(end) || a < minA || a > maxA || v <= 0 || v > maxV {
		return nil, fmt.Errorf("Werte außerhalb Modellgrenzen")
	}
	if math.Abs(a*10-math.Round(a*10)) > 1e-7 || math.Abs(v*100-math.Round(v*100)) > 1e-7 {
		return nil, fmt.Errorf("Strom in 0,1 A und Spannung in 0,01 V Schritten eingeben")
	}
	switch mode {
	case "discharge":
		if end < 0 || end > 999 || end != math.Trunc(end) {
			return nil, fmt.Errorf("Zeitlimit: 0–999 ganze Minuten")
		}
		return frame(1, int(math.Round(a*100)), int(math.Round(v*100)), int(end)), nil
	case "charge":
		if end < .1 || end > maxEnd || end >= a || math.Abs(end*10-math.Round(end*10)) > 1e-7 {
			return nil, fmt.Errorf("Abschaltstrom muss kleiner als Ladestrom und innerhalb Modellgrenzen sein (0,1 A Schritte)")
		}
		return frame(0x21, int(math.Round(a*100)), int(math.Round(v*100)), int(math.Round(end*100))), nil
	default:
		return nil, fmt.Errorf("Modus nicht freigegeben")
	}
}

// Fixed length parser, preserving fragments and resynchronizing on a bad frame.
func consume(buf []byte, add func(Sample)) []byte {
	for len(buf) > 0 {
		if buf[0] != 0xfa {
			buf = buf[1:]
			continue
		}
		if len(buf) < 19 {
			break
		}
		s, e := decode(buf[:19])
		if e != nil {
			buf = buf[1:]
			continue
		}
		add(s)
		buf = buf[19:]
	}
	return buf
}
