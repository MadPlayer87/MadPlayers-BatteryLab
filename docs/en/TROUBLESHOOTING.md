# Troubleshooting

[Home](../../README.md) · [Deutsch](../de/FEHLERBEHEBUNG.md)

| Problem | Action |
|---|---|
| SmartScreen warning | Unsigned EXE. Verify source and SHA-256, or build from source if unsure. Do not disable security globally. |
| USB port missing/busy | Check data cable, CH340 driver, Device Manager and vendor software. No simultaneous clients. |
| Missing ESP-IDF Python / `No module named click` | Open ESP-IDF CMD, run `idf.py --version`. If installation is broken, run `install.bat esp32s3` in the correct IDF folder then `export.bat`. Set IDF tools path to match your installation. |
| `Could not open COM1` | Find newly appearing ESP32 programming port in Device Manager. Close other terminals. Hold BOOT, briefly press RESET, release BOOT (board-dependent). Remove Waveshare OTG jumper before PC connection. |
| Firmware assistant fails | Save last log lines and redact credentials/paths. Distinguish build from flash failure. Never flash during a test. |
| ESP32 not found | Check DHCP, IPv4 broadcast network, UDP 5001/TCP 5000 firewall rules, AP isolation/VLAN and network mode. No public port. |
| USB WAIT | Power tester and check data cable, host VBUS and jumper. Blinking red is expected until valid frames are available. |
| LED red/green swapped | Waveshare GPIO38 RGB; DevKit actual pin and GRB. Reflash. |
| Invalid pairing code | Use code of the device actually flashed. Use new code after reflashing. Do not post publicly. |
| CLEAR waits | Only in confirmed idle. Check `*_CLEAR_Diagnose.txt` in measurement folder; do not experiment with commands while current flows. |
| Missing/inaccurate ETA | Check cell profile and samples. Initial SOC can be unknown; ETA is not a cutoff criterion. |
| Export fails | Check write permissions beside EXE and back up measurements. |
| Web start unavailable | Enable control and local single-use authorisation (15 minutes); verify parameters locally. |

If current is flowing, first ensure safe idle independently of the PC. Do not attempt to solve hardware failures only in software. Report version, hardware, transport and redacted final log lines.

## Current despite idle device / phase end

Since 2.6.2, transient residual current at a plausible endpoint is checked for up to five seconds. STOP is sent immediately if necessary; two consecutive idle frames at no more than 0.05 A are required. Unexpected, excessive or persistent current aborts the test. If the problem recurs, retain the last 20–30 rows of the cycle CSV including the RAW column. Test with low current under supervision first.

## Cannot reconnect after closing Windows (2.6.3 onward)

Update the EXE **and** reflash the ESP32 using its firmware assistant. BUSY means an existing TCP session; lost heartbeat (>5 s) should end it. RECOVERING means USB is present but idle is not yet confirmed. USB-WAIT means missing or failed USB. Following STOP, the bridge retries synchronization and after 12 s without readiness attempts to close and reopen CH340. READY requires two fresh idle frames. Reconnect once READY appears. Tests never resume automatically. If USB-WAIT/RECOVERING persists, check the tester locally and collect the UART log; a blocked driver may still require manual intervention.

## Network discovery and manual ESP32 connection (2.6.6)

- **ESP32-S3 · automatic** discovers devices in the background using active IPv4 interfaces. The last successfully authenticated IP is additionally queried directly via UDP.
- If no UDP reply arrives, the last device remains selectable as `UNVERIFIED`. Clicking **Connect** attempts authenticated TCP access once. No automatic test start or session takeover.
- Choose **ESP32-S3 · manual IP**, enter the current IPv4 address (port 5000 optional) and the device's 64-character pairing code. This uses the same HMAC watchdog handshake as automatic mode; legacy TCP Monitor is not a substitute.
- After a successful connection the address and name are remembered in the user profile. The pairing code is saved only with consent via Windows DPAPI. A new tablet has a separate credential store; copy the device's code from the original flashing PC, never publish it.
- **Network diagnostics** at the bottom left lists source IPs, broadcast destinations, send attempts and replies per interface. A copy is saved to `MadPlayers Battery Lab Logs\YYYY\MM\DD\<timestamp>_Netzwerkdiagnose.txt`. `TX` is not proof of delivery; `RX` counts unique device replies on each interface. No TCP control session is opened. Redact network details before sharing logs.
- When UDP status is unavailable but TCP remains connected, the header shows that distinction. UDP diagnostics never authorize a battery operation.
- If manual access also fails, check the trusted private network profile, Windows Firewall application exception for this EXE, IP address, VLAN routing and client isolation. TCP 5000 must be reachable; UDP 5001 is used for discovery and status. Do not expose ports publicly. End other BatteryLab sessions and verify idle first.

Firmware is byte-identical to 2.6.5. No reflash needed if it is already installed.


**2.7.4 – Restart rediscovery:** After a manual ESP32 restart, Windows searches for the same device name for up to 60 seconds, including changed DHCP addresses. The previous address is unverified. Connect is disabled during rediscovery; no automatic test restart. Firmware reports READY only when the TCP listener is available, closes USB/server before manual reboot and logs bind failures. Reflash required for firmware changes; maintainer reports successful practical testing of 2.7.4 on his setup.
