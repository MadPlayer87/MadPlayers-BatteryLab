package main

import (
	"os"
	"strings"
	"testing"
)

func TestSupportLinks(t *testing.T) {
	for _, file := range []string{"mobile.html", "mobile_en.html"} {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		s := string(data)
		if !strings.Contains(s, `href="`+supportURL+`"`) || !strings.Contains(s, `rel="noopener noreferrer"`) {
			t.Fatal(file)
		}
	}
	p := &pdfPage{}
	footer(p, 1, 1)
	if !strings.Contains(p.String(), supportURL) {
		t.Fatal("Missing PDF support URL")
	}
}
