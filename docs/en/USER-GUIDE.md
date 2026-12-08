# User guide – BatteryLab 2.6

[Home](../../README.md) · [Firmware guide](FLASH.md) · [Deutsch](../de/BEDIENUNG.md)

## 1. Installation and first launch

Windows 10/11 x64, writable directory, YPSDZ-0550 with CH340 driver for USB. Download the EXE from Releases and compare its checksum. No installation is required. The EXE is not publicly code-signed; Windows may warn. Verify the source and checksum before deciding whether to run it. Do not disable system security globally.

First try **Cycle demo** without connecting a cell or tester. Demo values are synthetic and use smaller simulated currents; this is not a real capacity test. Select English or German in the header and choose dark/light mode.

![Main window with numbered areas](../images/main-en.png)

*Source-based illustration, not a current Windows screenshot. Example values.*

| Marker | Function |
|---|---|
| 1 | Connection type, device, search, code, connect |
| 2 | Cycle parameters and controls |
| 3 | Live readings, phase and ETA |
| 4 | Phase selection, charts and hover readings |
| 5 | Exports, cell profile and PDF report |
| 6 | Theme, web interface, firmware and language |

## 2. Direct USB connection

1. Stop the tester and check rated wiring and independent protection. Close the vendor application.
2. Connect YPSDZ to the PC via USB. Identify the newly appearing `USB-SERIAL CH340 (COMx)` in Device Manager.
3. Select **USB / COM**, click **Search**, choose the matching port and click **Connect**.
4. Compare voltage and current with the tester display. Confirm idle before any new test.

Serial settings: 9600 baud, 8 data bits, even parity, 1 stop bit. Do not access the same port from the vendor software at the same time.

## 3. ESP32 networking

![Connection menu](../images/connect-en.png)

*Illustration with fictional device name; no real pairing code.*

- Install firmware using the [flash guide](FLASH.md). Put ESP32 and PC on the same local IPv4 broadcast network.
- Choose **ESP32-S3 · automatic**. The device is discovered automatically; use Search if needed. `READY` = ready, `USB WAIT` = tester missing/not ready, `BUSY` = active session. Enter your own pairing code if it is not already stored. Click Connect.
- UDP 5001 is used for discovery and TCP 5000 for control. VLANs, AP isolation and firewalls may block discovery. Never forward these ports to the Internet.
- Legacy manual TCP modes: Monitor does not allow test starts; Watchdog is for compatible older bridges. Use automatic mode for native firmware. Only one direct controlling client per bridge.

## 4. Cell profile and test settings

Open **Cell profile** (bottom left). Select a manufacturer/model or custom template, verify nominal capacity and voltage, enter cell ID and notes (e.g. temperature). Optionally enter a measured new-cell reference or import one from the archive. Save/apply the profile.

![Cell profile dialog](../images/cell-en.png)

Profiles do not change test limits. Nominal energy = rated Ah × nominal voltage. Discharged capacity/rated capacity × 100% is a capacity ratio, not a complete SOH assessment. Compare tests performed under comparable conditions.

| Field | Default | Meaning |
|---|---:|---|
| Charge current | 50.0 A | CC charging current |
| Charge cutoff | 3.650 V | CV target voltage |
| End current | 5.0 A | Charge termination current |
| Discharge current | 50.0 A | CC discharge current |
| Discharge cutoff | 2.500 V | Lower cutoff voltage |
| Rest | 5 min | Between phases |
| Discharge cycles | 1 | 1–20 |
| Max phase | 48 h | Time limit |

**These defaults are not safe recommendations for every cell.** Check its datasheet, temperature, condition, wiring, connectors and independent hardware protection. Start the first real test at low current. Choose presets or type digits and a decimal comma; device limits and protocol resolution are validated.

## 5. Start and monitor tests

- **Charge only:** CC/CV until target voltage and end-current criterion.
- **Discharge only:** CC until cutoff voltage.
- **Start cycle:** initial charge → rest → discharge → rest → recharge; additional discharge/recharge pairs for multiple cycles.
- **STOP:** requests termination; verify actual idle on the tester. Use independent protection if communications fail. No automatic restart.
- **CLEAR:** only in confirmed idle state. Archives the current test, sends device clear and waits for reset counters. Completed and stopped results are retained normally; a new test starts a new record.

The top readings show voltage, current, power, phase Ah/Wh and estimated end time. The ETA estimates the active phase, not a guaranteed finish time. Unknown initial SOC and CV taper can make estimates inaccurate. Cutoff criteria remain independent of ETA.

## 6. Charts and analysis

![Actual historical chart screenshot](../images/chart-real.png)

*BatteryLab 1.4, demo; cropped from a genuine Windows screenshot.*

Use the overview or phase dropdown/arrows. Green = voltage (left axis); red = current magnitude (right axis); coloured backgrounds mark phases. **4 individual charts** switches to voltage, signed current, Ah and Wh. Hover over the graph to show the nearest recorded measurement rather than an invented interpolated reading.

The phase log records start voltage before load and the last valid active reading as end voltage, not subsequent relaxation voltage. Only completed discharges are appropriate for the nominal-capacity comparison.

## 7. Save, export and archive

The program creates `MadPlayers Battery Lab Logs/YYYY/MM/DD` beside the EXE at startup and when saving. The EXE directory must be writable. **Open measurement folder** opens today’s folder. A running cycle retains its original start-date folder across midnight; new exports use the current date. History scans all dated folders and legacy primary reports beside the EXE. Existing files are not moved. Export/open CSV, export PNG (selected chart page), or generate a PDF report (curves, phase data, cell profile). Cell profile → cell history CSV aggregates archived tests. Open archived PDFs from the profile dialog. See [sample PDF from version 1.7](../examples/Example-report-v1.7.pdf) (simulation).

Settings and encrypted credentials remain in `%APPDATA%\MadPlayer BatteryLab`. Old measurements in its `Messungen` subdirectory are not migrated automatically. Back up files before updating. Do not publish private cell IDs or logs without review.

## 8. Web interface

![Web interface settings](../images/web-en.png)

1. Open **Web interface**, choose a unique username and strong password.
2. Prefer read-only mode. Enable remote control only on a trusted LAN/VPN and click Save and start.
3. Open the displayed address in a browser (HTTP, usually port 8765) and authenticate. Do not forward the port from a router. HTTP is unencrypted; VPN protection only covers the tunneled part.
4. For a web start, check parameters locally on the PC and authorise the intended mode once for 15 minutes. STOP/CLEAR are available when control is enabled, with CLEAR restricted to idle. Windows remains the cycle controller; closing the browser does not stop the test.
5. Stop the web interface when not needed. Credentials use Windows DPAPI storage. Never share real passwords or pairing codes in screenshots/issues.

## 9. Safety and errors

The PC and ESP32 are not substitutes for independent hardware protection. STOP may not reach the tester after USB or power loss. Do not operate unattended. Bring the tester to a safe idle state before troubleshooting. See [troubleshooting](TROUBLESHOOTING.md) and [security](../../SECURITY.md).

## Voluntary support (since 2.6.1)
The **Support the project** header button and the links in the web interface and PDF report open the [funding page](https://buymeacoffee.com/madplayer) only when selected. All features remain free. Illustrations still show version 2.6.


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

## 2.6.8 – Compact RGB legend and start approval

The animated header legend is now labelled ESP-RGB-LED. Start approval shows only the selected mode’s settings; cycle mode also explains charging, discharging and recharging, with rest intervals if configured. The phase time limit remains active. CLEAR selection, control logic and firmware are unchanged from 2.6.7. No reflash needed when already using that firmware.


## 2.6.9 – Early charge stop review

A narrow exception for an observed stop without confirmed end current during the first five minutes of the initial cycle charge, including after full target current was reached. Recent voltage evidence within 20 mV below target and a measured peak no more than 20 mV above target are required. After STOP and two fresh idle frames, the local app asks whether to continue via the configured rest period and discharge or abort. No automatic start while waiting. The accepted phase is marked “Early stop accepted”, not a confirmed full precharge. Voltage alone does not establish state of charge. Invalid data, residual current, incorrect mode, lost communication or larger voltage excursions still abort. Firmware unchanged.
