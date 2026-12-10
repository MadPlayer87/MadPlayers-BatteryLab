# Test status / Teststand

Version 2.6 development records are included in [examples](examples/). The original development record reports 81 Go tests, five Python bridge tests and three standalone C++ test programs. These are host tests, not a safety validation or proof of the complete ESP-IDF build.

The maintainer reported successful actual Waveshare remote operation: without tester the LED blinks red, after the tester is connected and ready it is steady green, and with an active session it blinks green rapidly. The maintainer also reported successful CLEAR on version 1.6. This is a limited practical report, not independent testing of every network mode, fallback or failure scenario.

The release EXE is a new Windows cross-build of 2.6.1. Firmware and tester control are unchanged from 2.6. No public certificate is attached. Windows UI screenshots of current version, extended hardware compatibility, complete failure-mode testing and public signing are outstanding. Example PDF is from 1.7 and uses simulated data.

Deutsch: Hosttests und bisheriger Praxistest sind kein Sicherheitszertifikat. Ein vollständiger unabhängiger Hardwaretest steht aus.

## Repository preparation / Veröffentlichungsvorbereitung

The host test suite was rerun on the prepared source tree: 81 Go tests (race detector), 5 Python tests, 3 standalone C++ programs passed. A Windows x64 cross-build of the prepared source tree also succeeded. The original 2.6 checks are historical. The 2.6.1 support-only update was cross-built; 82 Go tests with race detector, 5 Python tests and 3 C++ host test programs passed. The new Windows button, browser navigation and PDF link have not been manually tested on Windows. This repository preparation did not run Windows GUI or ESP-IDF firmware builds. The included GitHub Actions workflow has not yet run on GitHub.

## 2.6.2 endpoint fix

92 Go tests including 10 new endpoint regression tests passed with the race detector. Windows x64 cross-build passed. Hardware validation of this transition fix remains outstanding. The new tests cover the reported charging pattern, persistent and excessive residual, missing frames, interrupted idle confirmation, reactivation, discharge, voltage protection and unexpected current during rest. Firmware unchanged.

## 2.6.3 bridge recovery

94 Go tests with race detector, 5 Python bridge tests and 4 C++ host test programs passed. New tests cover discovery recovery status, final TCP disconnect, heartbeat expiry, delayed idle frames, stale frames, timeout/reopen policy and no client takeover. Windows x64 cross-build passed. No ESP-IDF toolchain or hardware available here; complete firmware build and real USB reopen/reconnect tests pending. The tests do not exercise the physical USB driver.

## 2.6.4
98 Go tests (race detector), five C++ host test programs (including restart policy), and Windows cross-build passed. Full ESP-IDF compilation, physical USB/W5500 recovery, task watchdog behavior and Windows GUI interaction are not verified on hardware. Firmware must be reflashed. UDP status is advisory. Counters reset on boot.

## 2.6.5 compiler fix

98 Go tests with race detector, 5 Python bridge tests and 5 C++ host test programs passed. The exact corrected discovery statement was separately compiled with GCC and `-Werror=misleading-indentation` and executed. Windows x64 cross-build passed. Embedded and standalone firmware copies are identical. Full ESP-IDF build and hardware verification have not been performed in this environment. No watchdog or battery-control behavior has been changed in this patch.

## 2.6.6 network discovery

103 Go tests with race detector passed (five new tests including a real loopback UDP responder), five Python tests and five C++ host test programs passed. Windows x64 cross-build passed. Embedded/standalone firmware match each other and the previous 2.6.5 firmware. No actual Windows tablet or LAN/firewall testing performed. No full ESP-IDF build performed.

## 2.6.7

109 top-level Go tests (117 including subtests) passed with race detector, 5 Python bridge tests and 5 C++ host test programs passed. Windows x64 cross-build passed. New tests cover CLEAR-before-start, cancellation and timeout, web approval, rest skipping and RSSI parsing. Standalone and embedded firmware source trees match. Full ESP-IDF firmware build, Windows GUI rendering/interaction and physical tester CLEAR/phase switching, RSSI and hardware tests are not verified here. EXE unsigned. Previous illustrations are historical.

## 2.6.8

111 top-level Go tests passed with race detector, including mode-specific German and English approval summaries and safety notice retention. Windows x64 cross-build passed. Firmware unchanged from 2.6.7. Actual Windows rendering and hardware interaction not verified. EXE unsigned.

## 2.6.9

116 Go tests passed with race detector, including five early-stop tests covering approval, cancellation, unsafe states, stale data and stop confirmation timeout. Windows x64 cross-build passed. Both ESP32 source trees identical to 2.6.8. Physical YPSDZ and Windows GUI validation outstanding.

## 2.7.0

120 top-level Go tests passed with race detector, including dated folder reuse and year rollover, legacy history discovery and data-card checks. Windows x64 cross-build passed. Windows visual rendering, DPI behavior and physical device tests not performed here. ESP32 source unchanged. Unsigned binary.

## 2.7.3

129 top-level Go tests passed with the race detector. Regression replay uses all nine original frames from the reported short charge, with subsequent idle confirmations simulated. New tests include rejection of unsafe idle voltage, bounded heartbeat retry policy, and a real timeout/recovery on an in-memory duplex connection. Five Python bridge tests and five standalone C++ programs passed (including same-IP roaming policy, expiry, changed IP and unauthenticated session). Windows x64 cross-build passed. Embedded and standalone firmware match. Full ESP-IDF build, real Wi-Fi roaming, Windows rendering and physical tester validation are outstanding. Unsigned binary.

## 2.7.4 – Maintainer validation, 2026-12-08

The maintainer reports successful practical testing of this release. The attached recording documents a real 50 A discharge, chart tooltips, Wi-Fi RSSI and diagnostic dialogs. It does not independently verify every hardware variant or protective function. Historical test limitations above remain historical. The Windows executable is unsigned.

## 2.7.5

137 top-level Go tests (159 including subtests) with race detector passed. Five Python bridge tests and five C++ host test programs passed. Windows x64, Linux x64 and Linux ARM64 builds succeeded; Linux UI JavaScript syntax checked. New tests exercise cumulative idle counters, manual phase transitions (including CC/CV), and preservation of completed phase results during rest. Firmware implementation is unchanged; both firmware source trees match, including documentation. No physical tester or Windows GUI scroll test for 2.7.5, no new complete ESP-IDF build. Linux ARM64 not hardware-tested. Windows binary unsigned.

## 2.7.6

141 top-level Go tests passed with race detector. Windows x64, Linux x64 and Linux ARM64 builds succeeded; Linux and mobile browser JavaScript syntax checked. New tests cover nominal axes, other setpoints, excursions, phase selection and decimation extrema. Both firmware trees match and remain unchanged. Actual Windows/browser rendering and physical testing of this update are outstanding; Windows binary unsigned.

## 2.7.7

144 top-level Go tests passed with race detector. Five Python bridge tests and five C++ host test programs passed. Windows x64, Linux x64 and Linux ARM64 builds succeeded; JavaScript and YAML syntax checks passed. Pure Java endpoint/fingerprint tests and live pinned HTTPS integration against the extracted Linux AppDir passed, including wrong pin/password rejection, external log directory and disabling the companion without touching demo state. Both firmware source trees match and are unchanged from 2.7.6. No Android SDK/appimagetool available locally: no APK or Type-2 AppImage was built. CI workflow is prepared but not run; Android UI, physical tester, Windows UI and actual AppImage launch still need validation. Windows EXE unsigned.
