# 2.7.22 – Windows Wi-Fi indicator

- Match the Android-style rounded Wi-Fi icon and four colored signal bars in both Windows views; show dBm and quality, suppress stale data and distinguish LAN/PoE.
- No firmware or tester-control changes.

# 2.7.21 – Shared early-stop decision

- Companion foreground decision dialog with explicit continue/abort and Later. Shared PC decision ID, fresh idle and single-use ticket validation. Windows review closes when resolved elsewhere. Firmware unchanged.

# 2.7.20 – Companion device connection repair

- PC-side direct ESP32 discovery, remembered device name and exact locally selected credential; no code transmitted to Android. Bounded read-only readiness wait, single authenticated connect attempt. Specific connection failures, readable device choices, preferred PC selection. Existing safety and signing unchanged, firmware 2.7.12. Physical validation pending.

# 2.7.19 – ESP Wi-Fi reception and LED legend

- Restore visible coloured RSSI bars and dBm in the Windows header without overlapping Updates. Android shows the same ESP Wi-Fi signal and animated RGB LED legend. Missing and stale data are not presented as live. Firmware unchanged.

# 2.7.18 – GitHub release updates

- Automatic and manual Windows/Android stable release checks, SHA-256 and size verification. Windows portable side-by-side installation, disconnected tester required; Android same-signer APK validation and system installer confirmation. No firmware change.

# 2.7.17 – Android layout and live cycle protocol

- System bar-safe Android scroll viewport.
- Shared live cycle protocol, constant Windows status text color.
- PC-only ESP32 pairing credentials; remote discovery and USB/COM connection remain supported.
- ESP32 firmware 2.7.12 unchanged.

# 2.7.16 – Automatic PDF test reports

- Automatic PDF report on real logged test completion, including measured aborted runs; saved alongside the original CSV and JSON, no viewer popup. Manual report export remains. No automatic demo or passive-monitor reports. Atomic PDF file writes, visible export errors. Firmware 2.7.12 and Android signing unchanged.

# 2.7.15 – Animated ESP32 header and repository branding

- Windows header: READY steady green; CONNECTED green 2 Hz; USB-WAIT red 1 Hz. Status text remains readable. No physical LED synchronization.
- Repository title identifies the YPSDZ-0550 battery tester. Android signing and ESP32 firmware 2.7.12 unchanged.

# 2.7.14 – Android device selection and live ESP status

- PC-side ESP32 discovery and USB enumeration, manual private IPv4, TCP monitor and legacy watchdog selection; unauthenticated TCP monitoring/STOP only via companion.
- Live connected endpoint and ESP diagnostics, stale data expiration; desktop diagnostics follow actual authenticated connection.
- Same Android signing key, same firmware 2.7.12. Hardware and APK UI tests pending.

# 2.7.13 – ESP32 connection from Android and retained remote grant

- Authenticated Android clients can connect the ESP32 last configured on the PC, or disconnect after stopping the test. The PC retains its transport and pairing code; neither can be supplied by the app. No automatic test starts.
- Local remote-control grant survives tester disconnect/reconnect. Windows can retain the grant across PC application restarts when DPAPI login and autostart are enabled; revoke it directly in App settings. Stopping app access revokes the grant. Linux retains it in the current process.
- Connection epochs invalidate old command tickets. Fresh idle/plan/CLEAR safeguards remain; remote connection is blocked during firmware programming. Firmware stays at 2.7.12. Android application ID and permanent signing key unchanged.
- Requires matching PC and APK versions and a supervised device test.

# 2.7.12 – ESP32 diagnostics and Android branding

- Restore heartbeat, uptime, connection losses and USB reopens at all supported Windows widths; display live firmware version and bundled target in Windows/Linux and the live diagnostics dialog.
- Backward-compatible BLSTATUS3 adds a firmware version. Older firmware remains usable and reports unknown. Firmware 2.7.12 must be flashed to expose its version. No changes to tester commands or safety state machine.
- Android: original large logo, full application title, versionCode 20712. Signing and app ID unchanged.
- ESP-IDF build and native Windows/Android GUI validation pending.

# 2.7.11 – Live ESP32 diagnostics

- Windows and Linux: live modeless ESP32 details, refreshed from the existing read-only polling; stale or missing values displayed as unavailable. Main controls remain available. No change to tester control or ESP32 firmware.

# 2.7.10 – Live companion clients and Windows access restore

- Authenticated snapshot heartbeat, 12-second expiry, unique Android installation ID.
- Restore enabled Windows app/web access with protected stored credentials, monitoring only; explicit stop clears restore flag.
- VPN timeout diagnostics; firmware unchanged.

# 2.7.9 – Android presets and signed release

- Complete LiFePO4 single-cell defaults for all three start dialogs; valid previous plans reused. Selectable and editable fields. Standard 50 A / 5 A termination and gentle 5 A / 0.5 A termination templates.
- Permanent Android release signing with maintainer-owned key; debug/test builds remain separate. Existing debug APK may require one final uninstall.
- Automatic public release includes the signed APK and certificate information. Firmware and physical control safety checks unchanged. Maintainer reports successful 2.7.8 remote control; 2.7.9 on-device validation pending.

# 2.7.8 – Android remote control (test version)

- Dedicated TLS companion API with optional PC-local authorization bound to the current tester connection. Start cycle/charge/discharge with explicit plan and confirmation, STOP, CLEAR, skip rest. Controller safety checks unchanged; no automatic retry, no raw commands, firmware or remote early-stop override.
- Custom username/password, masked/revealable. Optional encrypted Windows DPAPI and Android Keystore credential storage; Linux session memory only. Reauthorization after tester reconnection.
- Single-use state-bound command tickets; authentication, stale-data, replay, CLEAR/start and connection-change tests. Android UI/device and actual battery operation still require validation. ESP32 firmware unchanged.

# 2.7.7 – Android Companion and AppImage preparation

- Separate opt-in read-only TLS companion server; certificate fingerprint and password, no direct ESP32 session or commands.
- Native Android project, Windows/Linux App settings, prepared AppDirs and CI packaging.
- Dated logs outside mounted AppImage, no change to firmware or cycle control.
- Windows/Linux binaries built; Android APK and AppImage packaging still require external toolchain, hardware/UI validation pending.

# 2.7.5 – Phase display and log scrolling

- Phase-local Ah/Wh, zero on rest and initial idle connection; completed results preserved.
- Passive monitoring integrates observed samples, not the cumulative device registers.
- Windows and Linux log auto-scroll; adaptive Windows log height.
- Windows x64, Linux x64 and ARM64; firmware unchanged.

## 2.7.4 – Restart rediscovery

**2.7.4 – Restart rediscovery:** After a manual ESP32 restart, Windows searches for the same device name for up to 60 seconds, including changed DHCP addresses. The previous address is unverified. Connect is disabled during rediscovery; no automatic test restart. Firmware reports READY only when the TCP listener is available, closes USB/server before manual reboot and logs bind failures. Reflash required for firmware changes; full ESP-IDF build and hardware test pending.

## 2.7.3 – Ladeende-Prüfung und WLAN-Roaming

- Eine bereits beendete erste Zyklus-Ladephase kann auch bei einer zuletzt gemessenen Spitze bis 30 mV oberhalb des Sollwerts zur manuellen Prüfung angeboten werden, sofern ein Nullstrom-Stopp mit Spannung innerhalb der bisherigen 20-mV-Prüfgrenze vorliegt. Es gelten weiterhin das 5-Minuten-Fenster und zeitnahe Messwerte. STOPP und zwei zeitlich getrennte Stillstandsmeldungen sind erforderlich. Keine Erhöhung der programmierten Ladespannung, keine automatische Fortsetzung, keine Anerkennung als reguläre Vollladung. Bei mehr als 20 mV Überschreitung weist der Dialog ausdrücklich auf die nötige Überprüfung von Tester, Zelle und Spannungsmessung hin.
- WLAN-Roaming: maximal 3 s Toleranz für einen authentifizierten bestehenden ESP32-TCP-Kanal bei kurzzeitigem WLAN-Verlust und Rückkehr zur selben IP. Kein neuer Client, keine Befehlswiederholung und keine automatische Wiederaufnahme eines gestoppten Tests. Ein echter TCP-Fehler, andere IP/Schnittstelle oder Timeout führt weiterhin zur Sicherheitsabschaltung. Windows wiederholt ausschließlich einen fehlgeschlagenen Ein-Byte-Heartbeat (0 gesendete Bytes, Timeout), maximal 3 s; die Watchdogs bleiben bei 5 s Heartbeat und 8 s Messdaten. Neue Startbefehle während der ESP32-Wartephase werden verweigert; veraltete Daten werden nicht als aktueller Messwert angezeigt.
- Firmware neu flashen, um auch den ESP32-seitigen Netzwerkwechsel zu tolerieren. Ein echter ESP-IDF-WLAN-Disconnect kann TCP-Sockets trotz Toleranz schließen; keine Garantie für unterbrechungsfreien AP-Wechsel. Tester-Stillstand und unabhängige Schutzabschaltung vor Tests prüfen.

## 2.7.2 – Stop-status measurement echo

- Recognize an exact copy of the preceding active measurement with a changed idle mode at a plausible endpoint. Send STOP immediately; do not infer zero current from the mode byte.
- Route the initial-charge voltage cutoff into the existing operator review before the generic residual-current abort. Up to eight seconds for matching echo transitions, requiring two time-separated idle reports (at most 0.05 A). Non-increasing residual only; persistent current, renewed current after zero, active mode, lost data and unsafe voltage still abort.
- Also handle a matching echo at an independently verified normal endpoint (e.g. discharge cutoff). Unconfirmed precharge is never counted as verified capacity-test preparation.
- Regression tests use the recorded stop-frame pattern; firmware and setpoints unchanged.

## 2.7.1 – Early charge stop review

- Review initial charge stops near the voltage target even when the target current was reached.
- Extend the review window to five minutes; require recent voltage evidence, retain the previous upper review margin, STOP and two fresh idle frames.
- Update bilingual decision text. No automatic continuation, no changes to charge setpoints, firmware or protection limits.

## 2.7.0

- Dated portable measurement archive, created on startup and before new outputs. History includes previous dated folders and legacy primary reports.
- Shared graphical confirmation and notification dialogs; actual data cards for early charge stop, start, CLEAR, ESP diagnostics and saved exports.
- Firmware unchanged; battery thresholds and approval rules retained.

# Changelog

## 2.6.9 – Early charge stop review

- Manual continue/abort dialog after an observed early voltage cutoff in the initial charge of a full cycle. STOP and two fresh idle reports required.
- Continue enters the configured rest period; no automatic continuation while awaiting review. Early charge is recorded separately, never counted as verified full precharge.
- German/English themed dialog, unchanged ESP32 firmware.

## 2.6.8 – Compact RGB legend and mode-specific approval

- Labelled and compact animated RGB legend.
- Separate charge, discharge and cycle approval summaries in German and English, including local web approval.
- Retain all safety limits, CLEAR selection and firmware from 2.6.7.

## 2.6.7 – Themed dialogs, RGB legend, CLEAR and Wi-Fi

- Application settings dialogs (web, firmware, cell profiles), confirmation and information dialogs follow the selected dark/light theme. Windows file pickers remain system-managed.
- Animated header RGB legend reflects the actual firmware patterns: solid yellow (startup/sync/no network), red 1 Hz (missing tester or fault), solid green (ready), green 2 Hz (authenticated client connected, including idle). It is explanatory, not a physical LED sensor.
- Before a cycle, charge or discharge: safety approval, then CLEAR & start, without CLEAR, or cancel. Command 08 is sent to the tester; previous measurements are archived. Two fresh idle frames with zero Ah and Wh are required before the start. A 10 s timeout, STOP or loss of connection prevents starting. For web starts the choice is stored with the single-use local approval.
- Rest can be skipped locally after confirmation and fresh idle checks.
- Actual ESP32 Wi-Fi RSSI in dBm and four signal bars, updated about every two seconds. LAN/PoE shows no RSSI; older firmware shows unavailable. Reflash only for RSSI; other changes work with firmware 2.6.5.
- Watchdog and operating limits unchanged. Full ESP-IDF build and practical Windows/hardware validation remain outstanding.

## 2.6.6 — Network discovery / Netzwerksuche

- Source-bound IPv4 interface discovery in background, direct UDP query and cached endpoint fallback.
- Manual authenticated ESP32 IP mode, read-only adapter diagnostics, separate indication of missing UDP status.
- Remember last successfully authenticated device; no auto-start, no session takeover. Existing firmware and battery control unchanged.
- DE: Bei bereits installierter Firmware 2.6.5 kein neues Flashen nötig.

## 2.6.5 — ESP-IDF build fix / Compilerkorrektur

- Fix misleading indentation in `discovery()` reported by ESP-IDF 5.5.6 (`-Werror=misleading-indentation`).
- Define the Ethernet handle only for the Waveshare hardware profile.
- No change to diagnostics, watchdog timing, charging logic or network protocol. Reflash required for 2.6.4 features.
- DE: Compilerfehler behoben; vollständiger ESP-IDF-Build und Hardwaretest noch ausstehend.

## 2.6.4 — Live ESP32 diagnostics and guarded restart

- Background read-only UDP status, heartbeat age, uptime, session loss and USB reinitialization counters; detailed dialog and colored header.
- Authenticated manual restart only in confirmed idle; no automatic reconnect or test restart.
- One recovery reboot after 60 s of continued USB trouble after prior READY; no reboot on missing handle. Separate 15 s task watchdog.
- Windows and firmware update required. Full ESP-IDF build and practical hardware test pending.

## 2.6.3 — ESP32 reconnection / Wiederverbindung

- Serialize the final guarded TCP disconnect with heartbeat writes; close the old session on DISCONNECT, EOF or timeout.
- Preserve the idle-confirmation counter across USB synchronization retries; retry at 3 s intervals, attempt CH340 close/reopen after 12 s without readiness. Never accept a new test without fresh idle confirmation.
- New discovery state RECOVERING and separate BUSY / USB-WAIT diagnostics in Windows. No automatic test restart. Reflash ESP32/Waveshare using 2.6.3.
- DE: Verwaiste Verbindungen werden freigegeben; bei Bedarf USB-Verbindung automatisch neu initialisieren. STOPP bleibt aktiv, keine Übernahme eines anderen Clients.
- Host tests and Windows cross-build passed. Complete ESP-IDF build and practical recovery test pending.

## 2.6.2 — Endpoint transition fix / Phasenwechsel

- At a plausible endpoint, send STOP if a residual current is reported with idle status; allow up to five seconds for two consecutive idle frames (≤ 0.05 A). No new phase until confirmation.
- Charge endpoint tolerance: last active current at most 0.25 A above end current; voltage within 0.03 V below target; idle current must be consistent with endpoint. Residual reports bounded to end current + 0.25 A (never above charge setpoint); discharge residual bounded to 0.5 A (never above discharge setpoint).
- Persistent or excessive residual, unexpected reactivation, missing data and voltage violations abort. CSV preserves reported current, including inactive-status reports. Residual samples are not integrated into phase capacity.
- Firmware 2.6, CLEAR and support links unchanged.

## 2.6.1 — Voluntary support / Freiwillige Unterstützung

- Buy Me a Coffee link in desktop header, web interface, PDF footer, README and GitHub funding configuration.
- No license limits, tracking, automatic external requests or firmware changes.

## 2.6 — Initial public beta / Erste öffentliche Beta

- Waveshare board profile, W5500 Ethernet/PoE and optional Wi-Fi fallback.
- Selectable RGB/GRB order, GPIO38 default for Waveshare; GPIO48 for DevKit (depending on board revision).
- Native ESP32-S3 bridge, automatic discovery, authenticated TCP and watchdog stop requests.
- German and English interface, local Web interface with optional control and ETA.
- Portable measurements, cell catalogue, capacity comparison, PDF reports, CSV/PNG export.
- Cycle control, CLEAR in confirmed idle state, phase charts and mouse tooltips.

Maintainer reports a successful Waveshare remote test and RGB state check. Broader independent hardware testing, signed public binaries and automated ESP-IDF firmware builds remain open.

## 2.7.6

- Dynamic voltage and current chart axes based on the test plan; preserve voltage/current extrema when downsampling.
- Windows, Linux, mobile web and PDF/PNG presentation updated; firmware and control limits unchanged.
