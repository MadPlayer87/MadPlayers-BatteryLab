//go:build windows

package main

func companionSavedCode(d espDevice) string {
	if key := espCodeKey(d); key != "" {
		if code := storedCode(key); validPairCode(code) {
			return code
		}
	}
	if key := espCodeKey(espDevice{Address: d.Address}); key != "" {
		if code := storedCode(key); validPairCode(code) {
			return code
		}
	}
	last := loadLastESP()
	if last.Address == d.Address {
		if key := espCodeKey(last); key != "" {
			return storedCode(key)
		}
	}
	return ""
}
