package main

import (
	_ "embed"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync/atomic"
	"unicode"
	"unicode/utf8"
)

// The protocol, engine states and archive schema remain canonical German.
// Only presentation code uses the locale. Never translate commands or secrets.
//
//go:embed locale_en.json
var englishJSON []byte
var english = map[string]string{}
var phraseKeys []string
var phraseByByte [256][]string
var selectedLanguage atomic.Bool

func init() {
	if err := json.Unmarshal(englishJSON, &english); err != nil {
		panic(err)
	}
	for k := range english {
		if k != "" && english[k] != k && !strings.Contains(k, "%") && k != "Aus" && k != "Alle" && k != "privat" && k != "Code" {
			phraseKeys = append(phraseKeys, k)
		}
	}
	sort.Slice(phraseKeys, func(i, j int) bool {
		if len(phraseKeys[i]) == len(phraseKeys[j]) {
			return phraseKeys[i] < phraseKeys[j]
		}
		return len(phraseKeys[i]) > len(phraseKeys[j])
	})
	for _, k := range phraseKeys {
		phraseByByte[k[0]] = append(phraseByByte[k[0]], k)
	}
}
func language() string {
	if selectedLanguage.Load() {
		return "en"
	}
	return "de"
}
func setLanguage(lang string) { selectedLanguage.Store(lang == "en") }
func languageFile() string    { return filepath.Join(dataDir(), "language.txt") }
func loadLanguage()           { b, _ := os.ReadFile(languageFile()); setLanguage(strings.TrimSpace(string(b))) }
func saveLanguage(lang string) error {
	if err := os.MkdirAll(dataDir(), 0700); err != nil {
		return err
	}
	if err := os.WriteFile(languageFile(), []byte(lang), 0600); err != nil {
		return err
	}
	setLanguage(lang)
	return nil
}
func tr(s string) string { return trFor(language(), s) }
func trFor(lang, s string) string {
	if lang == "en" {
		if t, ok := english[s]; ok {
			return t
		}
	}
	return s
}
func wordRune(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' }

// For composed diagnostic strings only; translated phrases are never reprocessed.
func displayFor(lang, s string) string {
	if lang != "en" || s == "" {
		return s
	}
	if v, ok := english[s]; ok {
		return v
	}
	var b strings.Builder
	for i := 0; i < len(s); {
		matched := false
		for _, k := range phraseByByte[s[i]] {
			if !strings.HasPrefix(s[i:], k) {
				continue
			}
			first, _ := utf8.DecodeRuneInString(k)
			last, _ := utf8.DecodeLastRuneInString(k)
			if i > 0 && wordRune(first) {
				r, _ := utf8.DecodeLastRuneInString(s[:i])
				if wordRune(r) {
					continue
				}
			}
			end := i + len(k)
			if end < len(s) && wordRune(last) {
				r, _ := utf8.DecodeRuneInString(s[end:])
				if wordRune(r) {
					continue
				}
			}
			b.WriteString(english[k])
			i = end
			matched = true
			break
		}
		if !matched {
			r, n := utf8.DecodeRuneInString(s[i:])
			b.WriteRune(r)
			i += n
		}
	}
	return b.String()
}
func display(s string) string { return displayFor(language(), s) }

func localizedView(v View, lang string) View {
	if lang != "en" {
		return v
	}
	v.State = displayFor(lang, v.State)
	v.Note = displayFor(lang, v.Note)
	v.GraphLabel = displayFor(lang, v.GraphLabel)
	v.ETA.Phase = displayFor(lang, v.ETA.Phase)
	v.ETA.Method = displayFor(lang, v.ETA.Method)
	v.Phases = append([]Phase(nil), v.Phases...)
	for i := range v.Phases {
		v.Phases[i].Name = displayFor(lang, v.Phases[i].Name)
	}
	v.Results = append([]Result(nil), v.Results...)
	for i := range v.Results {
		v.Results[i].Phase.Name = displayFor(lang, v.Results[i].Phase.Name)
		v.Results[i].Status = displayFor(lang, v.Results[i].Status)
	}
	return v
}
