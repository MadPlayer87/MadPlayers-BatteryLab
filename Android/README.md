# MadPlayer's BatteryLab Companion 2.7.22

Android 8.0+ (API 26), German/English, native monitoring and optional remote control app. No cloud. The maintainer reports successful remote control with 2.7.8; 2.7.9 presets and signing migration still require an on-device check.

## Verbindung / Connection

1. Start BatteryLab 2.7.22 for Windows or Linux. Open **App-Einstellungen / App settings**. Choose a username (1–64 printable ASCII characters without spaces or colon) and password (12–128 UTF-8 bytes, no control characters). Optional secure password storage on Windows. The password can be revealed or hidden; Linux retains it in the running process only.
2. For monitoring, start app access without remote control. For controls, explicitly enable **Fernsteuerung bis zum Widerruf erlauben** and confirm the local physical checks. The grant remains active when the tester disconnects or reconnects; revoke it directly in PC App settings. On Windows, remember the login and enable autostart to restore the explicit grant after a PC application restart. No port forwarding; trusted LAN/authenticated VPN only, TCP 8766.
3. In the phone app, open **PC access** and enter the PC private IPv4 address, username, password and full SHA-256 certificate fingerprint from the trusted PC window. Do not enter the ESP32 address. Password visibility and optional encrypted Android Keystore storage are available in the settings.
4. View live voltage, signed current, power, phase Ah/Wh, ETA, graph and phase results. With control enabled, choose Cycle/Charge/Discharge, select or edit the prefilled plan (50 A / 3.65 V / 5 A termination, 50 A / 2.50 V discharge, 5 min rest, 1 cycle, 48 h maximum phase), or select the gentle 5 A / 0.5 A termination preset, review cell limits and confirm the physical safety checks. CLEAR before start sends the real device command; start waits for confirmed zero counters. STOP, CLEAR and skip rest are separate confirmed actions. Existing controller checks apply. No commands are retried automatically; if response is lost, check the device/PC before retrying. Do not rely on phone STOP as an emergency stop.
5. Closing the app or phone Wi-Fi roaming does not stop the PC process. The PC must stay running to manage the test. Loss of the PC–ESP32 link remains subject to existing watchdogs. Use Connect to open device selection, Search for ESP32 or PC USB/COM ports, select a device or enter private IPv4 (TCP 5000). ESP32 pairing is configured on the PC only. Windows reuses DPAPI-stored device codes and the current PC-held code; Linux retains the last code in process memory. An unconfigured ESP32 must be paired locally first. No ESP32 code input or transmission in the app. The cycle protocol includes active and completed phases. Legacy TCP monitor and watchdog are monitoring/STOP only via the app. The connected ESP32 status shows its reported name, IP, uptime, heartbeat, losses, USB and firmware. STOP and verify idle before disconnecting. Firmware and unusual early-stop continuation remain local. Use independent hardware protection and supervise the tester.
6. To change the server password, stop app access on the PC (not the test), enter a new password and restart the app service; then update the phone's connection settings. Do not publish or share credentials or private keys. Stopping the service revokes control; Windows restores access only if the autostart option was enabled.

HTTPS with a per-installation certificate pinned by its full SHA-256 fingerprint. The certificate/private key is kept in the user's configuration directory (`Companion-identity.pem`). Never accept unverified replacement fingerprints. No public IPv4, redirects or unencrypted fallback. Android 16+ local network protection may require OS configuration.

## APK build

JDK 17, Android SDK 35, Build Tools 35.0.0, Gradle 8.9, Android Gradle Plugin 8.7.3. Android Studio can open `Android/`. Run `gradle :app:assembleDebug` or `Build-APK.cmd` / `bash Build-APK.sh`. Output: `app/build/outputs/apk/debug/app-debug.apk`. The CI workflow **Android companion and Linux AppImages** uploads `BatteryLab-Android-debug`. Debug signing may differ between builds; an older debug installation may require uninstalling (saved settings will be lost). Official main builds use `bash Build-APK.sh release` and upload `BatteryLab-Android-release`. The publisher provisions a permanent PKCS#12 key in GitHub Actions secrets, never in the repository. An existing debug APK may require one final reinstall. Future signed APKs require the same key and increasing versionCode; keep an offline backup of the key and password. PC app credentials are independent of the Android signing password.

## Validation

Test the 2.7.22 APK and PC version together. Verify TLS pin, custom login, password reveal, background/resume, disabled control, token replay, stale samples, start with and without CLEAR, STOP confirmation, rest skip and tester reconnection. Start with a supervised low-current test and independent protective cutoff. No hardware/device validation is claimed by passing CI alone.

### VPN and live clients
Use the PC LAN IPv4 address (not the phone tunnel address), TCP 8766. Allow this destination over WireGuard and the host firewall. No public port forwarding. A successfully authenticated snapshot counts for 12 seconds. Windows restores explicitly saved control if credentials and autostart are enabled. Revoke control any time in App settings.

The 2.7.12 header uses the original desktop logo and full application name. The existing app ID and signing key must be retained for in-place updates.

## In-app updates

The app checks GitHub Latest on startup and every six hours in the foreground. Use the update button to download the matching signed APK. SHA-256, size, package ID, version code and signer must match. Allow installation from BatteryLab when Android asks; tap Updates again afterwards, then confirm the system installer. Finish the test first. A debug APK with a different signature cannot update to the release APK in place.

2.7.20: Discovery probes the PC-selected/last known ESP32 address directly. The selected Windows code can be used without persisting it (exact address only); saved/authenticated codes remain available. Connection errors are shown in a dialog. No automatic test start or command retry.

2.7.21: The foreground app displays the pending early-charge-stop review and can explicitly continue or abort with PC permission and fresh idle data. Closing or Later leaves the decision pending. No remote firmware/admin dialogs.
