<p align="center"><img src="docs/images/logo.png" alt="MadPlayer’s BatteryLab" width="720"></p>

# MadPlayer’s BatteryLab for YPSDZ-0550 Battery Tester

**Free, open-source battery testing software for the YPSDZ-0550.**

![Version](https://img.shields.io/badge/version-2.7.22-blue) ![Platform](https://img.shields.io/badge/Windows-10%20%2F%2011%20x64-0078D4) ![License](https://img.shields.io/badge/license-MIT-green) ![Status](https://img.shields.io/badge/status-update%20in%20validation-blue)

[🇩🇪 Deutsch](README.de.md) · [User guide (EN)](docs/en/USER-GUIDE.md) · [Firmware / flashing (EN)](docs/en/FLASH.md) · [Troubleshooting](docs/en/TROUBLESHOOTING.md) · [Support the project](SUPPORT.md)

BatteryLab is an independent native Windows application for single-cell battery testing. No browser, Home Assistant or ESPHome is needed for the desktop program or the native ESP32-S3 bridge. An optional browser interface provides monitoring and locally authorised control.

[![Buy Me a Coffee](https://img.shields.io/badge/Buy%20me%20a%20coffee-FFDD00?logo=buymeacoffee&logoColor=black)](https://buymeacoffee.com/madplayer)

[Support BatteryLab voluntarily](https://buymeacoffee.com/madplayer)

[Code signing policy](docs/CODE-SIGNING.md) · Windows Authenticode signing is prepared for approved SignPath releases. Check the actual release notes and signature; earlier unsigned builds stay unsigned.

<!-- batterylab-video-tutorial-start -->
## Video tutorials - BatteryLab 2.7.16

| English | Deutsch |
| --- | --- |
| [![Watch the English tutorial on YouTube](https://i.ytimg.com/vi/flbhmcWDVpc/hqdefault.jpg)](https://www.youtube.com/watch?v=flbhmcWDVpc) | [![Deutsches Tutorial auf YouTube ansehen](https://i.ytimg.com/vi/pKLMwne7C6I/hqdefault.jpg)](https://www.youtube.com/watch?v=pKLMwne7C6I) |
| [**Watch in English**](https://www.youtube.com/watch?v=flbhmcWDVpc) | [**Auf Deutsch ansehen**](https://www.youtube.com/watch?v=pKLMwne7C6I) |

3:36 each - ESP32 flashing, connection setup, simulated battery test, historical real discharge recording, Android app and PDF reports. AI narration; some sequences are simulated. The English edition retains the original German interface footage.
<!-- batterylab-video-tutorial-end -->

**2.6.2:** Bounded phase-end transition check for transient current reports after a plausible charge/discharge endpoint. Two idle frames within five seconds are required; STOP and safety limits remain active. Firmware 2.6 unchanged.

**2.6.5:** Automatic bridge recovery after client disconnect or lost heartbeat. Reopens CH340 if idle confirmation cannot be obtained; reflash required. No test auto-resume.

**2.7.4 – Restart rediscovery:** After a manual ESP32 restart, Windows searches for the same device name for up to 60 seconds, including changed DHCP addresses. The previous address is unverified. Connect is disabled during rediscovery; no automatic test restart. Firmware reports READY only when the TCP listener is available, closes USB/server before manual reboot and logs bind failures. Reflash required for firmware changes; maintainer reports successful practical testing of 2.7.4 on his setup.


## Real-world walkthrough: version 2.7.4

These screenshots come from an actual screen recording on 8 December 2026, showing an EVE LF100LA cell being discharged at approximately 50 A. The maintainer reports successful practical testing of 2.7.4 on his setup. This is not independent safety certification. Local network identifiers, credential fields and filesystem paths have been masked.

![Live discharge](docs/images/video-274/01-live-discharge.png)

![Animated chart and hover measurements](docs/images/video-274/live-discharge.gif)

| Feature | Original capture |
|---|---|
| Interactive chart tooltip | [Screenshot](docs/images/video-274/02-hover-tooltip.png) |
| ESP32 diagnostics and Wi-Fi RSSI | [Screenshot](docs/images/video-274/03-esp32-diagnostics.png) |
| Web interface settings | [Screenshot](docs/images/video-274/04-web-interface.png) |
| Network diagnostics | [Screenshot](docs/images/video-274/05-network-diagnostics.png) |

[ESP32-S3 connection overview](docs/en/CONNECTION.md)

## New in 2.7.22: Windows Wi-Fi indicator

- Rounded Wi-Fi arcs, four colored bars, dBm and signal quality in the Windows header and live ESP32 status window. Existing Android indicator and firmware 2.7.12 unchanged.

## New in 2.7.21: Early-stop decision in the Android app

- The early-charge-stop review is shown in the foreground app with measured peak/target values, end current and safety warning. Continue or abort only with explicit PC permission and fresh confirmed idle data. Later/closing does not decide anything.
- Both interfaces share one authoritative PC decision. Stale or duplicate answers are rejected; the Windows dialog closes when the decision is resolved elsewhere. Local settings, flashing and administrative dialogs remain on the PC. No automatic restart or retry. Firmware 2.7.12 unchanged; update app and PC together. Practical UI/hardware validation pending.

## New in 2.7.20: Android-to-PC ESP32 connection repair

- PC discovery also probes the selected/last known ESP32 IP directly, with named remembered entries retained when UDP discovery fails. Android shows the whole device name, IP, and PC-code availability, and prefers the PC's current selection.
- The PC uses the valid code currently entered in the local Windows selection for that exact address, or the previously authenticated/saved code; no code is sent to or entered in Android. A brief read-only readiness wait is allowed for recovery, followed by at most one authenticated connection attempt. No test starts automatically.
- Specific safe error identifiers distinguish unavailable USB/COM, TCP reachability, ESP32 readiness, pairing and stale authorization. Existing TLS pin, remote grant, idle/STOP and single-use command safeguards stay in force. Firmware 2.7.12 unchanged; Windows and Android update together. Physical-device validation pending.

## New in 2.7.19: ESP Wi-Fi reception and LED legend

- Windows Wi-Fi icon, four coloured RSSI bars and dBm value are visible again beside the header controls. Narrow windows use the diagnostics strip. Android displays the same ESP-reported signal and animated LED legend, not the phone’s Wi-Fi. Stale or missing RSSI is grey; LAN/PoE has no Wi-Fi bars. Firmware 2.7.12 unchanged.

## New in 2.7.18: GitHub updates

- Windows and Android automatically check GitHub Latest on launch and every six hours while running. The Updates button also supports a manual check. Only newer stable releases with the expected assets are accepted. Downloads use HTTPS, verified SHA-256 and exact sizes. Windows EXEs are unsigned; the checksum is integrity checking, not independent code signing.
- Windows installs the new version alongside the old EXE in the same writable directory and launches it after the current process closes. The old EXE remains as a fallback; shortcuts to the old filename are not changed. Installation requires a disconnected tester and confirmed safe state. Logs and settings are retained.
- Android validates package ID, higher version code and the existing signing certificate before invoking the Android installation dialog. Allow installation from this app if Android requests it. No silent install. Monitoring pauses during installation; finish the test first. No firmware or Linux updater changes.

## New in 2.7.17: Android layout, live cycle log and PC-only ESP32 credentials

- Android system-bar/cutout insets now protect the scrolling viewport. The cycle protocol includes live phase and completed results, including rest periods.
- The Windows ESP32 status square alone blinks; the status text keeps its state color.
- Android requests discovery and connection on the PC (ESP32, USB/COM, manual private IPv4, TCP monitor/watchdog). Pairing codes are entered and saved on the PC only; Windows reuses DPAPI-stored codes, Linux the last code in memory. New or unsaved devices require local setup. No pairing code is transmitted by the app. Existing PC access credentials and safety checks remain required.
- Update desktop and Android together. ESP32 firmware stays at 2.7.12. Device validation pending.

## New in 2.7.16: Automatic PDF test reports

- On completion of a real charge, discharge or entire cycle test, BatteryLab automatically saves the PDF report beside its measurement CSV, result CSV and JSON report. Stopped/aborted runs with recorded measurements are also saved, labelled with their actual status. No PDF for passive monitoring or demos; manual export remains available. No additional PDF viewer opens.
- Firmware 2.7.12 and Android signing unchanged.

## New in 2.7.15: Animated ESP32 header status

- Windows header mirrors the reported ESP32 LED pattern: green steady when READY, green 2 Hz when CONNECTED, red 1 Hz in USB-WAIT; yellow during sync/search. The text remains readable in the off phase. Not a physical LED sensor.
- Desktop and Android 2.7.15, unchanged ESP32 firmware 2.7.12. Repository name identifies the YPSDZ-0550 tester.

## New in 2.7.14: Complete Android device connection and ESP diagnostics

- Device discovery and USB/COM enumeration run on the PC. Select automatic ESP32, manual private IPv4 ESP32, USB/COM, TCP monitor or legacy watchdog. TCP modes use port 5000; legacy unauthenticated connections are monitor/STOP only via the app. A new ESP32 requires its 64-hex pairing code; the previous code may be reused for the same address only.
- Live device name (UDP-reported), address, mode, heartbeat, uptime, link/RSSI, drops, USB reopens and firmware comparison. Stale diagnostics disappear. Firmware target remains 2.7.12. Existing explicit PC remote grant and single-use commands remain in force. No automatic test start. Stop and confirm idle before disconnecting.
- Android and desktop both use 2.7.14; existing Android application ID and signing key remain unchanged. Hardware and Android UI validation pending.

## New in 2.7.13: ESP32 connection from Android

- **Connect ESP32 / Disconnect ESP32** in the Android app. The PC reconnects to its last authenticated ESP32; configure it once locally and save its pairing code on Windows if reconnecting after a program restart. No direct phone-to-ESP32 connection or automatic test start.
- The local remote-control grant stays active across tester disconnects/reconnections. Revoke it directly in App settings. On Windows, remembering credentials + autostart also restores an explicitly saved grant; Linux keeps the grant for the running service. Stopping app access revokes it.
- Disconnect is blocked while a test or CLEAR is pending; STOP and verify idle first. Old command tokens are invalidated on link changes. Firmware remains **2.7.12**. Update PC and signed APK together; device validation pending.

## New in 2.7.12: ESP32 diagnostics and Android branding

- Main Windows window: dedicated live status line for heartbeat, uptime, connection drops, USB reopens and firmware comparison, including on narrow windows. Linux status and live dialog show the firmware too.
- New read-only BLSTATUS3 response reports the installed firmware version; old firmware remains compatible but shows `unknown`. The bundled ESP32 firmware is 2.7.12. To report its version, stop the test safely, disconnect the tester and flash the new firmware using the existing guide. No tester command, watchdog or charging limit changes. Comparison is against the firmware bundled with the desktop, not an online update check. UDP diagnostics are informational, not cryptographic proof.
- Android 2.7.12 uses the original full-size Windows logo and the full MadPlayer's Battery Lab title. Application ID and permanent signing setup unchanged.

## 2.7.11: Live ESP32 status

- ESP32 status window updates automatically using the existing read-only status polling (approximately every two seconds). Stale values are replaced by dashes after five seconds. The window is non-modal so the main controls remain accessible. Windows and Linux; firmware unchanged.

## New in 2.7.10: Live clients and Windows access restore

- Live app client count based on successful authenticated snapshots in the last 12 seconds.
- Windows restores enabled app/web access using DPAPI-stored credentials in monitoring mode at startup. At that version remote control still required local session authorization (changed in 2.7.13). Remember app password + autostart to restore. Explicit stop disables restore. Enable access once after upgrading.
- VPN: use reachable PC LAN IP, TCP 8766 (app) or 8765 (web); no internet port forwarding. Linux credentials remain in memory.

## New in 2.7.9: Android remote control and presets

- Native Android app (Android 8+) over pinned HTTPS (TCP 8766). Live readings, power, phase Ah/Wh, ETA, graph and cycle results. Connect to the PC, not directly to the ESP32.
- Optional PC-authorized control of the connected tester: cycle, charge, discharge, test parameters, CLEAR before start, STOP and skip rest. PC/controller checks and CLEAR acknowledgement remain mandatory. No remote firmware, transport changes or early-stop continuation; those remain local. At that version control was revoked on tester reconnection (changed in 2.7.13). Phone commands are never automatically repeated.
- Choose your own username and password (12–128 UTF-8 bytes), reveal or hide the password. Optional protected storage on Windows (DPAPI) and Android (Android Keystore); Linux keeps the password in the running process only. The app listener remains disabled by default after PC restart.
- LiFePO₄ single-cell presets: 3.65 V charge, 2.50 V discharge, 50 A charge/discharge and 5 A termination. Gentle preset: 5 A and 0.5 A termination. Every value is selectable and editable; valid previous plans are reused. 50 A is not a universal safe limit.
- Public APK signed with a persistent maintainer key. A previous debug installation may require one final uninstall; subsequent updates with the same key and increasing versionCode retain app data.
- Linux AppImages for x86-64 and ARM64. Maintainer reports the 2.7.8 remote control test worked on his setup; 2.7.9 presets and signed updates still need on-device verification. Firmware unchanged. [Android guide](Android/README.md) · [AppImage guide](docs/APPIMAGE.md).

## Download and start

1. Open **Releases** in this repository and download `MadPlayers_BatteryLab_2.7.19.exe` and `SHA256SUMS.txt`.
2. Save the EXE to a writable folder such as `D:\BatteryLab`. Verify the SHA-256 hash against the release checksum (`Get-FileHash -Algorithm SHA256 .\MadPlayers_BatteryLab_2.7.19.exe`). Check the release notes and Authenticode signature. A hash is not a trusted digital signature.
3. Open BatteryLab. Try **Cycle demo** without connecting any battery first. Choose English or German in the header.
4. For direct USB, choose **USB / COM** and the tester's CH340 COM port. Close the vendor software before connecting. For remote use, follow the [firmware guide](docs/en/FLASH.md).

> **Safety:** BatteryLab controls real charge/discharge equipment. Use an independent hardware protection system, a suitable single cell and rated wiring. Start at low current under supervision. Never rely on the PC, network, LED or software watchdog as your only protection. The 50 A defaults are not safe limits for every cell.

## Flash a brand-new ESP32-S3 directly from Windows

A blank dual-USB ESP32-S3 N16R8F can be configured from BatteryLab's built-in firmware wizard. Firmware source is embedded in the EXE. Install ESP-IDF 5.5.x once (5.5.6 recommended); no Arduino IDE or preinstalled BatteryLab firmware required.

1. Stop and disconnect the tester. Connect the ESP32 USB-C COM/USB-UART programming port to the PC.
2. Open **ESP32 Firmware**, select the board, COM port, ESP-IDF and Wi-Fi credentials if applicable.
3. Build and flash the firmware. The wizard compiles, writes and verifies the device-specific firmware. Keep the pairing code private.
4. Unplug the PC, configure host power per board instructions and connect the tester to native USB OTG host.
5. Discover the device or enter its IP and authenticate in BatteryLab.

[Dual USB connection overview](docs/en/CONNECTION.md). LAN/PoE requires suitable hardware such as Waveshare; the web server runs on Windows.

## Features

| Area | Features |
|---|---|
| Testing | CC discharge, CC/CV charge, charge → discharge → recharge; up to 20 discharge cycles |
| Charts | Combined voltage/current with two axes, four individual charts, phase selection, hover measurements, ETA |
| Records | CSV/PNG export, PDF reports, start/end voltage, cell catalogue, custom profiles and capacity comparison |
| Connectivity | USB CH340 (9600 8E1), ESP32-S3 discovery, Waveshare W5500 Ethernet/PoE, optional Wi-Fi fallback |
| Interface | German/English, light/dark mode, optional LAN web interface |

![Historical demo chart from BatteryLab 1.4](docs/images/chart-real.png)

*Actual screenshot of an earlier version (1.4), showing simulated data. The 2.6 menu diagrams in the guides are source-based illustrations, not live Windows screenshots.*

![Main window illustration](docs/images/main-en.png)

## Hardware and maturity

- YPSDZ-0550 with CH340 USB-serial, VID `1A86`, PID `7523`. Other YPSDZ models are not confirmed.
- ESP32-S3 N16R8F development board: native USB host and appropriate VBUS supply required.
- Waveshare ESP32-S3-POE-ETH-8DI-8DO: Wi-Fi or W5500 Ethernet, GPIO38 RGB. The maintainer reports successful remote operation and correct RGB states on a Waveshare unit with 2.6. This is not a full safety certification or broad compatibility test.
- See [test status](docs/TEST-STATUS.md), [known limitations](docs/en/TROUBLESHOOTING.md) and [security](SECURITY.md).

## Build and contribute

Go 1.23+; run `Build-Windows.cmd` or see [build instructions](docs/BUILD.md). Native bridge source: `ESP32-S3/`; its embedded copy is in `Quellcode/esp32firmware/`. ESP-IDF 5.5.x is required for firmware builds. The included GitHub Actions workflow runs host tests, builds the Windows artifact, and submits it for signing when configured.

## ❤️ Support BatteryLab

BatteryLab is free to use, study, modify and share under the MIT license. No activation, subscription or artificial capacity limit. Voluntary donations are very welcome! Every contribution helps fund development, hardware testing, documentation and potential code-signing costs. [Buy me a coffee](https://buymeacoffee.com/madplayer). GitHub stars, bug reports and feedback are also welcome. See [SUPPORT.md](SUPPORT.md) for the funding status. Contributions are optional and do not unlock features.

Independent project; not affiliated with YPSDZ, WCH, Espressif or Waveshare. Third-party components retain their own licenses; see [THIRD-PARTY-NOTICES.md](THIRD-PARTY-NOTICES.md).



## ESP32 live diagnostics (2.6.5)

Select a device in **ESP32-S3 · automatic** mode. Read-only UDP status polling runs every two seconds; old status becomes invalid after five seconds. It does not open a second control session. If the IP changes, use Search again. **ESP32 status** shows full diagnostics. **Restart ESP32** requires an authenticated active session, fresh confirmed idle, no running cycle and no pending CLEAR; the bridge independently checks idle. Reconnect manually after restart.

READY / own CONNECTED: green; SYNC / RECOVERING / BUSY: amber; USB-WAIT / OFFLINE: red. HB indicates age of last received heartbeat; Up is uptime; Drops counts unexpected authenticated-session losses; USB counts successful USB handle closures for reinitialization or unplugging. Counters reset on reboot. UDP diagnostics are advisory only, not safety authorization.

Recovery: 5 s heartbeat timeout, 3 s resynchronization, CH340 reopen after 12 s. One automatic recovery restart after 60 s of USB trouble, only after previously confirmed READY during this boot and with a USB handle currently present; short reopen gaps are tolerated. No repeated restart until READY is established again. A powered-off tester can still expose its USB converter. A separate 15 s ESP-IDF task watchdog restarts a blocked main loop; a persistent firmware fault may cause repeated watchdog resets. No automatic test resumption. A restart is not proof of safe current interruption; independent hardware protection is necessary.

Update the Windows EXE and reflash the ESP32/Waveshare. Stop and disconnect the tester first; observe the OTG jumper precautions. Older firmware only reports basic status, without detailed diagnostics or manual restart.

## Network discovery and manual ESP32 connection (2.6.6)

- **ESP32-S3 · automatic** discovers devices in the background using active IPv4 interfaces. The last successfully authenticated IP is additionally queried directly via UDP.
- If no UDP reply arrives, the last device remains selectable as `UNVERIFIED`. Clicking **Connect** attempts authenticated TCP access once. No automatic test start or session takeover.
- Choose **ESP32-S3 · manual IP**, enter the current IPv4 address (port 5000 optional) and the device's 64-character pairing code. This uses the same HMAC watchdog handshake as automatic mode; legacy TCP Monitor is not a substitute.
- After a successful connection the address and name are remembered in the user profile. The pairing code is saved only with consent via Windows DPAPI. A new tablet has a separate credential store; copy the device's code from the original flashing PC, never publish it.
- **Network diagnostics** at the bottom left lists source IPs, broadcast destinations, send attempts and replies per interface. A copy is saved to `MadPlayers Battery Lab Logs\YYYY\MM\DD\<timestamp>_Netzwerkdiagnose.txt`. `TX` is not proof of delivery; `RX` counts unique device replies on each interface. No TCP control session is opened. Redact network details before sharing logs.
- When UDP status is unavailable but TCP remains connected, the header shows that distinction. UDP diagnostics never authorize a battery operation.
- If manual access also fails, check the trusted private network profile, Windows Firewall application exception for this EXE, IP address, VLAN routing and client isolation. TCP 5000 must be reachable; UDP 5001 is used for discovery and status. Do not expose ports publicly. End other BatteryLab sessions and verify idle first.

Firmware is byte-identical to 2.6.5. No reflash needed if it is already installed.

## 2.6.7 – Themed dialogs, RGB legend, CLEAR and Wi-Fi

- Application settings dialogs (web, firmware, cell profiles), confirmation and information dialogs follow the selected dark/light theme. Windows file pickers remain system-managed.
- Animated header RGB legend reflects the actual firmware patterns: solid yellow (startup/sync/no network), red 1 Hz (missing tester or fault), solid green (ready), green 2 Hz (authenticated client connected, including idle). It is explanatory, not a physical LED sensor.
- Before a cycle, charge or discharge: safety approval, then CLEAR & start, without CLEAR, or cancel. Command 08 is sent to the tester; previous measurements are archived. Two fresh idle frames with zero Ah and Wh are required before the start. A 10 s timeout, STOP or loss of connection prevents starting. For web starts the choice is stored with the single-use local approval.
- Rest can be skipped locally after confirmation and fresh idle checks.
- Actual ESP32 Wi-Fi RSSI in dBm and four signal bars, updated about every two seconds. LAN/PoE shows no RSSI; older firmware shows unavailable. Reflash only for RSSI; other changes work with firmware 2.6.5.
- Watchdog and operating limits unchanged. Full ESP-IDF build and practical Windows/hardware validation remain outstanding.

## 2.6.9 – Early charge stop review

A narrow exception for an observed stop without confirmed end current during the first five minutes of the initial cycle charge, including after full target current was reached. Recent voltage evidence within 20 mV below target and a measured peak no more than 20 mV above target are required. After STOP and two fresh idle frames, the local app asks whether to continue via the configured rest period and discharge or abort. No automatic start while waiting. The accepted phase is marked “Early stop accepted”, not a confirmed full precharge. Voltage alone does not establish state of charge. Invalid data, residual current, incorrect mode, lost communication or larger voltage excursions still abort. Firmware unchanged.

## 2.6.8 – Compact RGB legend and start approval

The animated header legend is now labelled ESP-RGB-LED. Start approval shows only the selected mode’s settings; cycle mode also explains charging, discharging and recharging, with rest intervals if configured. The phase time limit remains active. CLEAR selection, control logic and firmware are unchanged from 2.6.7. No reflash needed when already using that firmware.

## 2.7.0 – Dated archive and graphical dialogs

Measurements, CLEAR and network diagnostics, CSV/PNG exports and PDF/JSON reports are stored in `MadPlayers Battery Lab Logs/YYYY/MM/DD` beside the EXE. The same day reuses the same folder. A running cycle retains its start-date folder; new exports use today’s date. Profiles, settings and encrypted credentials remain in the user profile. Messages use drawn icons, colored action buttons and, when meaningful, data cards and bars. Native Windows file pickers remain system-managed. On very small screens cards may be omitted to keep the full scrollable text accessible. No firmware update required.

### Stop-status measurement echo (2.7.2)

At a plausible endpoint, an exact copy of the previous active measurement with an idle mode triggers an immediate STOP and a bounded idle check rather than a premature abort. Up to eight seconds, with two time-separated samples at no more than 0.05 A. Persistent or renewed current, invalid voltage/mode and communication failure still abort. Initial charge without a confirmed end current requires explicit operator approval; the firmware is unchanged.

## 2.7.3 – Charge stop review and Wi-Fi roaming

- Retrospective review of the initial cycle charge may include a recent measured peak up to 30 mV above target only after a zero-current stop with voltage within the previous 20 mV review limit. Immediate STOP and two time-separated idle confirmations remain required. Programmed cutoff and active protection are unchanged; manual approval is required, and this is not a verified full charge. Peaks over 20 mV above target trigger an explicit warning to check the tester, cell and voltage measurement.
- Allow up to 3 s for a brief Wi-Fi link event in the same authenticated TCP session with the same IP. Only a zero-byte timed-out heartbeat may be retried on Windows for up to 3 s. A broken TCP socket, changed IP/interface or timeout still stops the test. No start commands during ESP32 roaming wait, no automatic restart or command replay. Existing 5 s heartbeat and 8 s telemetry watchdogs remain unchanged.
- Reflash for the ESP32-side change. Actual ESP-IDF disconnect events can close TCP sockets; roaming is best-effort, not a guarantee of uninterrupted operation. Full firmware build and real access-point handover are not validated here.

## 2.7.5 – Phase counters and cycle log

Live Ah/Wh are phase-local; rest displays zero while completed results remain archived. Idle connections no longer import cumulative hardware counters. Manual monitoring integrates observed samples only and starts at zero for each new operation. No automatic CLEAR commands. The cycle log follows new text and is taller on larger windows. Windows x64 and Linux x64/ARM64: [Linux guide](docs/LINUX.md). Firmware remains 2.7.4. This update still requires hardware validation.

## 2.7.6 – Dynamic chart axes

Voltage axes follow the configured charge/discharge cutoffs and combined current axes start at zero and follow target current. Observed excursions expand the axes; separate current panels retain the sign. PDF, PNG and browser charts use the new scale. No changes to safety limits or firmware.
