# ESP32-S3 and Waveshare – flashing guide

[User guide](USER-GUIDE.md) · [Deutsch](../de/FLASH.md)

## 1. Select the hardware

| Setting | ESP32-S3 N16R8F DevKit | Waveshare ESP32-S3-POE-ETH-8DI-8DO |
|---|---|---|
| Flash | 16 MB | 16 MB |
| Network | 2.4 GHz Wi-Fi | Ethernet/PoE, Wi-Fi or LAN preferred + Wi-Fi |
| RGB | GPIO48 or 38 depending on board, GRB | GPIO38, RGB |
| USB | Native OTG host, correct VBUS | USB-OTG jumper per manufacturer guide |
| Tester | CH340 VID 1A86 PID 7523 | same |

![Connection diagram](../images/wiring-en.png)

*Functional diagram, not a circuit schematic. Check the manufacturer documentation before connecting.*

**Waveshare: remove the OTG jumper before connecting to the PC.** Stop and disconnect the tester. Avoid backfeeding between PC and USB host power sources. After flashing, disconnect the PC and restore host configuration according to the [Waveshare instructions](https://docs.waveshare.com/ESP32-S3-POE-ETH-8DI-8DO/Instructions-For-Use). On a DevKit, do not use the USB-UART programming port as host; suitable 5 V VBUS circuitry is required. Do not connect PC and tester at the same time.

## 2. Install ESP-IDF

Firmware is compiled locally for your board and unique pairing code. This release does not provide a preconfigured personal BIN. Install [ESP-IDF 5.5.x for ESP32-S3](https://docs.espressif.com/projects/esp-idf/en/v5.5/esp32s3/get-started/) once (Internet required for the initial build). Open ESP-IDF CMD and run `idf.py --version`. ESP-IDF 5.5.6 and Python 3.11 were used successfully in the earlier project build. Do not arbitrarily upgrade to IDF 6.

## 3. Flash from the Windows GUI

Brand-new blank ESP32-S3 boards are supported. Firmware source is embedded in the EXE; the wizard requires the installed ESP-IDF toolchain. Use USB-C COM/UART for flashing and native USB OTG for the tester.

1. Disconnect the tester; remove the Waveshare OTG jumper. Connect ESP32's programming port with a data-capable USB cable.
2. In Device Manager → Ports (COM & LPT), identify the newly appearing COM port.
3. Open BatteryLab → **ESP32 Firmware**. Choose board; for Waveshare choose **Ethernet / PoE** (no Wi-Fi credentials) or Wi-Fi/fallback. Verify GPIO38/RGB. For DevKit, verify actual LED GPIO and GRB.
4. Choose the programming COM port and locate the ESP-IDF 5.5.x folder. Enter SSID and password only for Wi-Fi/fallback.
5. Click the build/flash button. The assistant checks the COM port/chip, compiles, writes and verifies the firmware. Disconnect only after successful completion. If it fails, check the log (see troubleshooting). Flashing overwrites previous ESP32 firmware.
6. Keep the new pairing code private. Do not publish screenshots containing it. The assistant can associate it with the device and save it encrypted in your Windows account.

![Firmware assistant](../images/flash-en.png)

*Source-based illustration with example path/port and simulated log; no real credentials.*

## 4. Alternative: standalone ESP-IDF project

In ESP-IDF Command Prompt, navigate to `ESP32-S3`. Run `Build-ESP32.cmd` and choose board, network, LED and optional Wi-Fi configuration. Run `Flash-ESP32.cmd` and choose the correct port. Alternatively: `idf.py set-target esp32s3`, `idf.py menuconfig`, configure hardware/network in the BatteryLab menu, set a private random 64-character hexadecimal pairing code, `idf.py build`, `idf.py -p COMx flash`. Replace COMx. Optional serial monitor: `idf.py -p COMx monitor`, exit with `Ctrl+]`. `sdkconfig`, `sdkconfig.local`, the pairing-code file and generated firmware contain secrets. **Never publish them.** Review existing local config before reconfiguring.

## 5. Connect and discover

Disconnect the PC. Power the board correctly. Configure Waveshare USB host according to manufacturer documentation, then connect CH340/YPSDZ to host. Provide Ethernet/PoE or Wi-Fi with DHCP. Keep PC and ESP32 on the same broadcast network. In BatteryLab choose **ESP32-S3 · automatic**, select the device, enter its pairing code and connect. If USB WAIT persists, check USB and VBUS first.

![LED states](../images/led-en.png)

| LED | State |
|---|---|
| Steady yellow | Boot / initialization / connecting |
| Blinking red (500 ms on/off) | USB WAIT, invalid tester measurements or fault |
| Steady green | Network and tester ready, no active session |
| Fast blinking green (250 ms on/off) | Authenticated active BatteryLab session |

The LED starts with the firmware, not in ROM download mode. If red/green are swapped, correct RGB/GRB order. It is not a safety confirmation.

## 6. LAN fallback, watchdog and first test

In LAN-preferred mode, Wi-Fi is the alternative if LAN is unavailable. A network change terminates the session and requests STOP; there is no automatic restart. If PoE is the only power supply, unplugging Ethernet also cuts power; fallback then requires a suitable continuing supply. Do not combine power sources unless the manufacturer permits it.

First check discovery, LED and readings without a cell. Then test at low permitted current under supervision and confirm STOP and idle CLEAR. Test communications loss and independent protection in a controlled manner. The watchdog attempts STOP after missing heartbeat (>5 s) or valid USB data (>8 s); no guarantee after USB/power loss. Waveshare DI/DO, SD, RTC and buzzer are not controlled in 2.6.

[Troubleshooting](TROUBLESHOOTING.md) · [Firmware source](../../ESP32-S3/)

## 2.6.7 – Themed dialogs, RGB legend, CLEAR and Wi-Fi

- Application settings dialogs (web, firmware, cell profiles), confirmation and information dialogs follow the selected dark/light theme. Windows file pickers remain system-managed.
- Animated header RGB legend reflects the actual firmware patterns: solid yellow (startup/sync/no network), red 1 Hz (missing tester or fault), solid green (ready), green 2 Hz (authenticated client connected, including idle). It is explanatory, not a physical LED sensor.
- Before a cycle, charge or discharge: safety approval, then CLEAR & start, without CLEAR, or cancel. Command 08 is sent to the tester; previous measurements are archived. Two fresh idle frames with zero Ah and Wh are required before the start. A 10 s timeout, STOP or loss of connection prevents starting. For web starts the choice is stored with the single-use local approval.
- Rest can be skipped locally after confirmation and fresh idle checks.
- Actual ESP32 Wi-Fi RSSI in dBm and four signal bars, updated about every two seconds. LAN/PoE shows no RSSI; older firmware shows unavailable. Reflash only for RSSI; other changes work with firmware 2.6.5.
- Watchdog and operating limits unchanged. Full ESP-IDF build and practical Windows/hardware validation remain outstanding.

## Connection overview

[Diagram](CONNECTION.md)
