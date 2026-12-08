package main

// Four approximate quality bands for visual orientation, not a link guarantee.
func wifiBars(rssi int) int {
	switch {
	case rssi >= -55:
		return 4
	case rssi >= -67:
		return 3
	case rssi >= -75:
		return 2
	default:
		return 1
	}
}
