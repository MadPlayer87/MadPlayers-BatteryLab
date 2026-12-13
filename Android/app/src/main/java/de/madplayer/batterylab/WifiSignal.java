package de.madplayer.batterylab;

// ESP-reported RSSI, never the phone's own Wi-Fi signal.
final class WifiSignal {
    static int bars(String link, boolean detailed, boolean hasRssi, int rssi) {
        if (!"WLAN".equals(link) || !detailed || !hasRssi || rssi < -127 || rssi >= 0) return 0;
        if (rssi >= -55) return 4;
        if (rssi >= -67) return 3;
        if (rssi >= -75) return 2;
        return 1;
    }
}
