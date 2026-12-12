## Firmware 2.7.12 – version reporting

The read-only UDP BLSTATUS3 response appends the firmware version after RSSI. BLSTATUS1, BLSTATUS2 and BLDISCOVER1 remain compatible. No control/USB/watchdog changes. A full ESP-IDF build and device validation are required. Follow the flash guide; stop the test and disconnect the tester first.

# 2.6.3 – Session recovery / Wiederverbindung

After DISCONNECT, TCP EOF or a heartbeat timeout (>5 s), close the old session, attempt STOP and synchronize using CONNECT + STOP. Collect two fresh idle frames without resetting the counter on each retry. Retry no more often than every 3 s; if still not ready after 12 s, attempt STOP and close/reopen the CH340 handle. If opening or closing fails, remain unavailable and retry; no automatic test start. RECOVERING indicates an open USB handle without confirmed idle; USB-WAIT indicates missing/failed USB. READY requires fresh confirmed idle. A connected client cannot be displaced. No board reboot or physical USB power-cycle is implemented. An unresponsive driver may still require manual intervention; independently verify actual stop. Reflash via Windows assistant 2.6.3. Test under supervision with low current. Full ESP-IDF build and hardware recovery tests outstanding.

# Version 2.6: Waveshare-Profil (experimentell)

Im Windows-Assistenten Hardware wählen. Waveshare ESP32-S3-POE-ETH-8DI-8DO (SKU 32108): GPIO38, RGB, Ethernet/PoE als Voreinstellung. DevKit: GPIO48, GRB, WLAN. Farbreihenfolge und RGB-Pin sind einstellbar; GPIO48 ist beim Waveshare gesperrt.

- WLAN: bisheriger Betrieb, 2,4 GHz und WPA2.
- Ethernet / PoE: W5500 mit DHCP, keine WLAN-Daten nötig.
- LAN bevorzugt + WLAN: Ethernet bevorzugt; wenn 10 Sekunden keine LAN-IP verfügbar ist, wird WLAN gestartet. Bei Rückkehr von LAN wird WLAN wieder gestoppt. Wechsel, IP-Änderung oder Verlust der aktiven Schnittstelle beendet die Sitzung und versucht lokal STOPP. Erneut suchen und verbinden; kein automatischer Wiederanlauf. Bei reinem PoE ohne zusätzliche Versorgung fällt bei gezogenem LAN-Kabel auch die Stromversorgung aus; Fallback kann dann nicht funktionieren.
- Discovery UDP 5001, Steuerung TCP 5000; Gerätename weiterhin aus WLAN-MAC abgeleitet, identisch in allen Modi. Gleiche Broadcast-Domäne bzw. passende Firewall-Regeln erforderlich.
- W5500: SPI2, MOSI13, MISO14, SCLK15, CS16, IRQ12, Reset39; 20 MHz. Quelle: https://docs.waveshare.com/ESP32-S3-POE-ETH-8DI-8DO . ESP-IDF 5.5 interner W5500-Treiber. DI/DO, Summer, SD und RTC werden nicht angesteuert.
- Vor PC-Anschluss beim Waveshare USB-OTG-Jumper entfernen; Tester trennen und sicher stoppen. Nach Flashen den PC abziehen und USB-Host-Konfiguration entsprechend Herstelleranleitung wiederherstellen. Keine konkurrierenden USB-5V-Quellen verbinden.
- Erst ohne angeschlossene Zelle testen, anschließend mit kleinem Strom unter Aufsicht. Watchdog und STOPP bei LAN-/WLAN-Verlust, Wiederverbindung und USB-Abziehen prüfen; unabhängige Schutzabschaltung erforderlich.
- ESP-IDF-Build erfolgt auf dem Windows-PC, nicht in diesem Paket. W5500- und RGB-Ausgabe noch nicht auf Hardware verifiziert.

---

# MadPlayer's BatteryLab – eigenständige ESP32-S3 Bridge (1.8)

**Experimenteller Firmware-Quellcode.** Eigenständiges ESP-IDF-Projekt; kein Home Assistant, kein ESPHome, kein MQTT, kein Cloud-Dienst. Der ESP32 stellt eine USB-Host-Verbindung zum YPSDZ-0550 her. Er führt keine eigenen Ladezyklen aus: der Windows-PC berechnet und steuert den Ablauf. Die lokale Firmware überwacht die Verbindung und versucht bei Fehlern STOPP.

## Voraussetzungen

- ESP32-S3 N16R8F, 16 MB Flash. Der PSRAM wird nicht benötigt. N16R8F bezeichnet das Modul, nicht die genaue Board-Beschaltung. Native USB-Host-Schnittstelle (GPIO19 D-, GPIO20 D+) und ausreichend dimensionierte, korrekt geschaltete 5-V-VBUS-Versorgung erforderlich. Ein USB-C-Anschluss am Board allein ist **kein Beleg**, dass er als Host nutzbar ist. Kein 5 V auf GPIO legen; nicht in zwei USB-Netzteile zurückspeisen. Board-Schaltplan und VBUS vor Anschluss prüfen. Bei unklarer Beschaltung einen passenden, korrekt gespeisten USB-OTG-Adapter verwenden.
- Der YPSDZ hat CH340, VID 1A86, PID 7523. Treiber: Espressif `usb_host_ch34x_vcp` 2.2.1 / `usb_host_cdc_acm` 2.4.x, 9600 Baud, 8E1.
- WLAN 2,4 GHz mit WPA2-Personal oder WPA2-kompatiblem Mischbetrieb; DHCP im LAN. WLAN/PC im selben IPv4-Broadcastnetz. Bei VLAN-Trennung, AP-Isolation oder gesperrtem UDP-Broadcast funktioniert die Erkennung nicht ohne passende Netzkonfiguration. Kein Internetzugriff zur Laufzeit erforderlich.
- Zum Kompilieren ESP-IDF 5.5.x (offizielle Installation mit Xtensa-Toolchain); erstmaliger Komponenten-Download benötigt Internet. Diese Umgebung konnte hier nicht installiert werden, daher keine fertige BIN, kein Firmware-Buildnachweis.

## Installation unter Windows

1. ESP-IDF 5.5.x installieren: https://docs.espressif.com/projects/esp-idf/en/v5.5/esp32s3/get-started/windows-setup.html
2. ZIP vollständig entpacken. ESP-IDF Command Prompt öffnen und in diesen Ordner wechseln.
3. `Build-ESP32.cmd` ausführen. Beim ersten Durchlauf WLAN-Name und Passwort eingeben. Ein zufälliger 256-Bit-Verbindungscode wird in `ESP32-Verbindungscode.txt` erzeugt. Die Verbindungseinstellungen werden beim Build in die Firmware eingebettet. Alternativ `idf.py set-target esp32s3`, `idf.py menuconfig` → BatteryLab WLAN und Verbindungscode → `idf.py build`; einen zufälligen Code erzeugt z.B. `python -c "import secrets; print(secrets.token_hex(32))"`.
4. Batterietester beim Flashen abziehen. ESP32 über den USB-UART-Programmieranschluss verbinden. `Flash-ESP32.cmd` starten und den **ESP32-Programmier-COM-Port**, nicht den COM-Port des YPSDZ, angeben. Falls erforderlich BOOT/RESET gemäß Board-Anleitung betätigen. Der Flashvorgang schreibt die vorhandene Firmware um. `Ctrl+]` beendet den seriellen Monitor.
5. Nach erfolgreichem Flashen den ESP32 separat und korrekt versorgen. YPSDZ-USB-C über den nativen USB-Host-Anschluss/Adapter mit geeigneter VBUS-Versorgung anschließen. USB-Daten nicht am USB-UART-Programmieranschluss anschließen. Nicht während eines aktiven Batterietests umstecken: Firmware versucht beim Start und Wiederverbinden STOPP.
6. In der Windows-Version 1.8 `ESP32-S3 · automatisch` auswählen. Die Liste wird automatisch durchsucht. Gerät `BatteryLab-XXXXXX` auswählen und den erzeugten 64-stelligen Code einfügen. `Verbinden`. Auf Wunsch speichert Windows den Code verschlüsselt für das aktuelle Benutzerkonto (DPAPI). Bei späteren Verbindungen wird der Code geladen und die IP-Adresse neu ermittelt. Es ist keine feste IP oder Port-Eingabe nötig.

Bei geänderten WLAN-Daten oder Schlüssel: `idf.py menuconfig`, neue Werte unter BatteryLab WLAN und Verbindungscode setzen, `idf.py build`, anschließend neu flashen. Alte `sdkconfig.local` / `ESP32-Verbindungscode.txt` entsprechend aktualisieren bzw. sicher löschen. Dateien `sdkconfig*`, Build-Ordner, Firmware-BIN und Verbindungscode enthalten Geheimnisse und dürfen nicht weitergegeben werden. Flash-Verschlüsselung ist nicht konfiguriert.

## Automatische Erkennung und Sicherheitsprotokoll

- UDP 5001: Anfrage `BLDISCOVER1 <24 Hexzeichen Zufallswert>`, Antwort `BLDEVICE1 <Zufallswert> BatteryLab-XXXXXX READY|BUSY|USB-WAIT|RECOVERING`. Die letzten drei Bytes der WLAN-MAC ergeben den Gerätenamen. UDP-Antworten werden anhand der Anfrage-ID geprüft, sind aber nicht authentifiziert; die TCP-Verbindung authentifiziert das Gerät separat.
- TCP 5000: Server sendet `BLBRIDGE2\n` und 64 Hexzeichen einer frischen Server-Nonce plus LF. Client sendet frische Client-Nonce (64 Hexzeichen), HMAC-SHA256 über Server-Nonce || Client-Nonce || `client` (64 Hexzeichen) und LF. Server bestätigt HMAC über dieselben Nonces || `server`, danach `BLBRIDGE1\n`. Der Schlüssel wird nicht übertragen. Kein TLS: Nutzdaten bleiben unverschlüsselt; aktiver Netzwerk-MITM ist nicht ausgeschlossen. Nur vertrauenswürdiges lokales Netz; keine Router-Portfreigaben. Windows-Firewall nur für das private Netz freigeben, falls erforderlich.
- Ein aktiver authentifizierter Client. Kein zweiter direkter Android-Client gleichzeitig. Alte Android-Versionen unterstützen diesen neuen Authentifizierungs-Handshake noch nicht; Handy-Monitoring über die Windows-LAN-Schnittstelle bleibt möglich. Alte TCP-Bridges können weiterhin mit den manuellen Modi genutzt werden.
- Heartbeat vom Windows-PC einmal pro Sekunde, lokaler STOPP-Versuch wenn länger als 5 Sekunden kein Heartbeat, TCP/WLAN-Verlust oder länger als 8 Sekunden keine gültige USB-Messung. Vor Freigabe zwei frische Stillstandsrahmen und Produktcode 10. Kein automatischer Wiederanlauf. Startgrenzen: max. 50 A, max. 5 V; das sind Modellgrenzen und keine Zell-Sicherheitsgrenzen. CLEAR `08` nur bei bestätigtem Stillstand; STOPP `02`. Unzulässiger Befehl beendet Sitzung mit STOPP-Versuch. Bei USB- oder Stromausfall kann die Bridge den Tester nicht stoppen; unabhängig wirksame Hardware-Schutzabschaltung erforderlich. Nicht unbeaufsichtigt betreiben.
- Firmware versucht im Leerlauf ebenfalls STOPP, wenn keine frischen Stillstandsdaten vorliegen. Tester nicht parallel am PC oder manuell bedienen.

## Ersttest (kein 50-A-Test)

1. USB anschließen, ohne aktive Messung. Log am UART prüfen: WLAN verbunden und CH340 verbunden. `READY` erst nach zwei gültigen Stillstandsdaten.
2. In BatteryLab verbinden und Spannung/Strom mit dem Gerät vergleichen. CLEAR im Stillstand testen.
3. Mit geeigneter Zelle, unabhängiger Hardware-Schutzabschaltung und kleinem Strom unter Aufsicht starten; STOPP und getrennt WLAN-Verlust/TCP-Verlust prüfen. Tatsächlichen Stillstand am Gerät kontrollieren. Auch USB-Verlust testen, dabei muss die unabhängige Schutzabschaltung wirksam sein.
4. Erst danach weitere Zyklusfunktionen prüfen. Kein automatischer Wiederanlauf nach Fehlern.

## Teststatus und Quellen

- Der reine C++-Protokollparser, Watchdog-State, Startgrenzen und Hexkodierung wurden als Host-Tests mit g++ geprüft (`tests/protocol_test.cpp`). Go-Tests prüfen Discovery-Auswertung und beidseitige TCP-HMAC-Authentifizierung mit simuliertem Gegenstück. Das ist kein Hardwaretest und kein vollständiger ESP-IDF-Build.
- Espressif USB-Host: https://docs.espressif.com/projects/esp-idf/en/v5.5/esp32s3/api-reference/peripherals/usb_host.html
- CH34x-Komponente: https://components.espressif.com/components/espressif/usb_host_ch34x_vcp/versions/2.2.1
- CDC-ACM: https://components.espressif.com/components/espressif/usb_host_cdc_acm
- YPSDZ-Protokoll: mitgelieferte Originalanalyse und historische Kommunikation aus dem bestehenden BatteryLab-Projekt.

## Neu in 2.4: RGB-Status-LED

Die Firmware steuert eine einzelne adressierbare WS2812/GRB-LED auf dem Board
mit Espressifs RMT-LED-Treiber (espressif/led_strip 2.5.5). Die Komponente wird
beim ersten Build bei Bedarf automatisch heruntergeladen. Die LED ist rein
informativ und ersetzt keine Abschaltbestätigung oder Schutzvorrichtung.

- Gelb dauerhaft: Boot, USB-Initialisierung, WLAN-/Socket-Aufbau oder TCP-Authentifizierung/Stillstandssynchronisierung.
- Rot blinkend (500 ms an/aus): kein YPSDZ nach 5 s Boot-/USB-Anlaufzeit,
  unplausible oder veraltete Messrahmen, USB-/Watchdog-Fehler bzw. fehlende Stillstandsfreigabe.
- Grün dauerhaft: WLAN und beide Netzwerkdienste verfügbar, YPSDZ-Modell erkannt,
  frische Messwerte, bestätigter Stillstand; kein Client verbunden.
- Grün blinkend (250 ms an/aus): authentifizierter Client mit frischen Messwerten nach Synchronisierung,
  unabhängig davon, ob gerade ein Test läuft.

Im Windows-Assistenten vor dem Flashen den tatsächlichen RGB-Pin auswählen:
GPIO48 (Default; z. B. Espressif DevKitC-1 v1.0), GPIO38 (z. B. v1.1) oder Aus.
N16R8F allein identifiziert die Boardrevision nicht. Bei einer anderen Boardbeschaltung
LED deaktivieren und Pinbelegung prüfen. Standalone: `idf.py menuconfig` > BatteryLab
WLAN und Verbindungscode > Onboard RGB LED GPIO. Erlaubt sind 48, 38 und -1 (aus).
Bei existierender sdkconfig den Wert dort ändern. Die LED wird nicht während des ROM-Downloadmodus
angesteuert; die Anzeige beginnt erst mit der laufenden Firmware.

Dokumentation: https://docs.espressif.com/projects/esp-dev-kits/en/latest/esp32s3/esp32-s3-devkitc-1/user_guide_v1.1.html


## ESP32-Livediagnose ab 2.6.5

Im Modus **ESP32-S3 · automatisch** einen ESP32 auswählen. Die Kopfzeile fragt seinen Status alle zwei Sekunden separat über UDP 5001 ab; nach fünf Sekunden ohne Antwort wird die alte Anzeige ungültig. Eine Steuerungsverbindung ist für die Abfrage nicht erforderlich. Die Werte sind unverbindliche Netzwerkdiagnose, keine Sicherheitsfreigabe. Bei geänderter IP erneut „Suchen“ wählen. „ESP32 Status“ zeigt alle Details; „ESP32 Neustart“ ist nur mit authentifizierter Steuerungsverbindung, frischem bestätigtem Stillstand und ohne laufenden Test oder CLEAR freigegeben. Der ESP32 prüft den Stillstand zusätzlich selbst. Nach dem Neustart erneut verbinden.

- READY: bereit, Grün; CONNECTED: authentifizierter eigener Client, Grün; SYNC/RECOVERING/BUSY: Gelb; USB-WAIT/OFFLINE: Rot. Bei einem fremden Client erscheint BUSY.
- HB: Alter des letzten empfangenen Heartbeats (Millisekunden im Detaildialog, Sekunden in der Kopfzeile). Ohne Sitzung kein Heartbeat.
- Up: Laufzeit seit ESP32-Start; Abbr.: unerwartete authentifizierte Sitzungsabbrüche; USB: erfolgreich geschlossene USB-Handles zur Neuinitialisierung/bei Abziehen. Zähler sind flüchtig und beginnen nach einem Neustart bei null.
- Nach mehr als 5 Sekunden ohne Heartbeat: STOPP-Versuch, Sitzung beenden; USB-Synchronisierung im 3-Sekunden-Abstand; nach 12 Sekunden ohne Freigabe CH340-Neuinitialisierung.
- Einmaliger automatischer Neustart nach 60 Sekunden anhaltender USB-Störung, sofern seit dem Boot schon READY bestätigt wurde und ein USB-Handle aktuell vorhanden ist. Kurze Reopen-Lücken sind erlaubt. Ohne USB-Handle erfolgt kein Restart. Bei einem elektrisch ausgeschalteten Tester kann der CH340 trotzdem enumeriert sein; dann ist maximal ein solcher Recovery-Neustart bis zur erneuten READY-Freigabe möglich.
- Separater ESP-IDF Task-Watchdog: 15 Sekunden, Neustart bei blockierter Hauptschleife. Ein dauerhafter Firmwarefehler kann wiederholt einen Task-Watchdog auslösen.
- Keine automatische Wiederaufnahme eines Tests. Ein Neustart oder fehlende Kommunikation bestätigt keinen sicheren Stillstand. Unabhängige Hardware-Schutzabschaltung erforderlich.

Für alle neuen Funktionen sowohl Windows-EXE aktualisieren als auch ESP32/Waveshare mit der integrierten Firmware neu flashen (Tester vorher sicher stoppen und trennen; OTG-Jumper beachten). Ältere Firmware liefert nur Basisstatus, ohne Detailwerte oder manuellen Neustart.


## ESP32 live diagnostics (2.6.5)

Select a device in **ESP32-S3 · automatic** mode. Read-only UDP status polling runs every two seconds; old status becomes invalid after five seconds. It does not open a second control session. If the IP changes, use Search again. **ESP32 status** shows full diagnostics. **Restart ESP32** requires an authenticated active session, fresh confirmed idle, no running cycle and no pending CLEAR; the bridge independently checks idle. Reconnect manually after restart.

READY / own CONNECTED: green; SYNC / RECOVERING / BUSY: amber; USB-WAIT / OFFLINE: red. HB indicates age of last received heartbeat; Up is uptime; Drops counts unexpected authenticated-session losses; USB counts successful USB handle closures for reinitialization or unplugging. Counters reset on reboot. UDP diagnostics are advisory only, not safety authorization.

Recovery: 5 s heartbeat timeout, 3 s resynchronization, CH340 reopen after 12 s. One automatic recovery restart after 60 s of USB trouble, only after previously confirmed READY during this boot and with a USB handle currently present; short reopen gaps are tolerated. No repeated restart until READY is established again. A powered-off tester can still expose its USB converter. A separate 15 s ESP-IDF task watchdog restarts a blocked main loop; a persistent firmware fault may cause repeated watchdog resets. No automatic test resumption. A restart is not proof of safe current interruption; independent hardware protection is necessary.

Update the Windows EXE and reflash the ESP32/Waveshare. Stop and disconnect the tester first; observe the OTG jumper precautions. Older firmware only reports basic status, without detailed diagnostics or manual restart.

## 2.6.7
Read-only BLSTATUS2 adds RSSI in dBm for the active Wi-Fi link; NA for LAN or unavailable data. BLSTATUS1 and BLDISCOVER1 remain unchanged. No watchdog or tester command policy changes. ESP-IDF build not verified here.

## 2.7.3 – Charge stop review and Wi-Fi roaming


- Allow up to 3 s for a brief Wi-Fi link event in the same authenticated TCP session with the same IP. Only a zero-byte timed-out heartbeat may be retried on Windows for up to 3 s. A broken TCP socket, changed IP/interface or timeout still stops the test. No start commands during ESP32 roaming wait, no automatic restart or command replay. Existing 5 s heartbeat and 8 s telemetry watchdogs remain unchanged.

Full ESP-IDF build and real AP switching pending.


**2.7.4 – Restart rediscovery:** After a manual ESP32 restart, Windows searches for the same device name for up to 60 seconds, including changed DHCP addresses. The previous address is unverified. Connect is disabled during rediscovery; no automatic test restart. Firmware reports READY only when the TCP listener is available, closes USB/server before manual reboot and logs bind failures. Reflash required for firmware changes; maintainer reports successful practical testing of 2.7.4 on his setup.
