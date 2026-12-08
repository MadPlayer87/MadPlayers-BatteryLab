# ESP32-S3 und Waveshare – Flash-Anleitung

[Bedienung](BEDIENUNG.md) · [English](../en/FLASH.md)

## 1. Hardware auswählen

| Einstellung | ESP32-S3 N16R8F DevKit | Waveshare ESP32-S3-POE-ETH-8DI-8DO |
|---|---|---|
| Flash | 16 MB | 16 MB |
| Netzwerk | WLAN 2,4 GHz | LAN/PoE, WLAN oder LAN bevorzugt + WLAN |
| RGB | GPIO48 oder 38 je Board, GRB | GPIO38, RGB |
| USB | Nativer OTG-Host, korrekte VBUS | USB-OTG-Jumper nach Herstelleranleitung |
| Tester | CH340 VID 1A86 PID 7523 | ebenso |

![Anschlussschema](../images/wiring-de.png)

*Funktionsschema, kein Schaltplan. Vor Anschluss Herstellerdokumentation prüfen.*

**Waveshare: OTG-Jumper vor PC-Anschluss entfernen.** Tester trennen und sicher stoppen. PC und USB-Host-Stromversorgung dürfen nicht gegeneinander speisen. Nach dem Flashen PC abziehen und Host-Jumper gemäß [Waveshare-Anleitung](https://docs.waveshare.com/ESP32-S3-POE-ETH-8DI-8DO/Instructions-For-Use) wieder für Hostbetrieb konfigurieren. Bei DevKit nicht den USB-UART-Programmierport als Host verwenden; passende 5-V-VBUS-Schaltung erforderlich. Nicht gleichzeitig PC und Tester anschließen.

## 2. ESP-IDF installieren

Die Firmware wird für dein Board und deinen individuellen Verbindungscode lokal kompiliert. Keine vorgefertigte personalisierte BIN in diesem Release. Einmalig [ESP-IDF 5.5.x für ESP32-S3](https://docs.espressif.com/projects/esp-idf/en/v5.5/esp32s3/get-started/) installieren (Internet beim ersten Build erforderlich). ESP-IDF CMD öffnen und `idf.py --version` prüfen. 5.5.6 mit Python 3.11 wurde im bisherigen Projekt erfolgreich verwendet. Nicht beliebig auf IDF 6 wechseln.

## 3. Flashen aus der Windows-GUI

Auch fabrikneue, leere ESP32-S3 werden unterstützt. Die EXE enthält die Firmware-Quellen; der Assistent benötigt die einmalig installierte ESP-IDF-Toolchain. USB-C COM/UART zum Flashen, USB-OTG zum Tester.

1. Tester abziehen; Waveshare-OTG-Jumper entfernen. ESP32 am Programmieranschluss mit USB-Datenkabel verbinden.
2. Geräte-Manager → Anschlüsse (COM & LPT): neu hinzugekommenen Port merken.
3. BatteryLab → **ESP32 Firmware**. Hardware wählen; für Waveshare **Ethernet / PoE** (keine WLAN-Daten nötig) oder WLAN/Fallback. GPIO38/RGB prüfen. DevKit: tatsächlichen LED-Pin und GRB prüfen.
4. Programmier-COM-Port wählen, ESP-IDF-5.5.x-Ordner suchen/auswählen. WLAN-SSID und Passwort nur für WLAN/Fallback eingeben.
5. **Firmware erstellen und aufspielen**. Assistent prüft COM/Chip, erstellt Firmware, schreibt und verifiziert sie. Erst bei erfolgreicher Abschlussmeldung abziehen. Bei Fehlern Protokoll prüfen (siehe Fehlerbehebung). Der Vorgang überschreibt die bisherige ESP32-Firmware.
6. Den neuen Verbindungscode privat sichern; keine Screenshots mit Code veröffentlichen. Der Assistent kann ihn dem Gerät zuordnen und verschlüsselt im Windows-Konto speichern.

![Firmware-Assistent](../images/flash-de.png)

*Illustration aus Quellcode; Beispielpfad und Beispiel-COM, keine echten Zugangsdaten. Die angezeigte Logmeldung ist simuliert.*

## 4. Alternativ: eigenständiges ESP-IDF-Projekt

Im ESP-IDF Command Prompt in `ESP32-S3` wechseln. `Build-ESP32.cmd` ausführen, Board/Netzwerk/LED und ggf. WLAN-Daten auswählen. Danach `Flash-ESP32.cmd` und richtigen Port wählen. Alternativ `idf.py set-target esp32s3`, `idf.py menuconfig`, Board und Netzwerkmodus im BatteryLab-Menü konfigurieren, einen privaten zufälligen 64-stelligen Hexcode setzen, `idf.py build`, `idf.py -p COMx flash`. COMx ersetzen. `idf.py -p COMx monitor` optional am Programmierport, `Ctrl+]` beendet. Geheimnisse stehen in `sdkconfig`, `sdkconfig.local`, Verbindungscode-Datei und erzeugten BINs. **Nicht veröffentlichen.** Vor einem erneuten Konfigurationslauf alte lokale Einstellungen bewusst prüfen.

## 5. Anschließen und erkennen

PC abziehen. Board korrekt versorgen. Waveshare nach Herstellerangabe auf USB-Host umstellen, dann CH340-YPSDZ am Host anschließen. Ethernet/PoE oder WLAN mit DHCP bereitstellen. PC und ESP im gleichen Broadcastnetz. In BatteryLab **ESP32-S3 · automatisch**, Gerät wählen, Code eingeben und Verbinden. Bei USB WAIT zunächst USB und VBUS prüfen.

![RGB-Status](../images/led-de.png)

| LED | Zustand |
|---|---|
| Gelb dauerhaft | Starten / Initialisierung / Verbindung |
| Rot blinkend (500 ms an/aus) | USB WAIT, keine gültigen Testerwerte oder Störung |
| Grün dauerhaft | Netzwerk und Tester bereit, keine aktive Sitzung |
| Grün schnell blinkend (250 ms an/aus) | Authentifizierte aktive BatteryLab-Sitzung |

Die LED beginnt erst nach Firmwarestart, nicht im ROM-Downloadmodus. Bei vertauschten Farben RGB/GRB korrigieren. Sie ist keine Sicherheitsbestätigung.

## 6. LAN-Fallback, Watchdog und Ersttest

Im LAN-bevorzugt-Modus ist WLAN die Alternative bei fehlender LAN-Verbindung. Bei Netzwerkwechsel endet die Sitzung und STOPP wird versucht; kein automatischer Wiederanlauf. Wenn PoE die einzige Versorgung ist, fällt bei abgezogenem LAN-Kabel die Versorgung mit aus. Fallback benötigt dann eine weiterhin geeignete Stromversorgung. Keine parallelen Versorgungen ohne Herstellerfreigabe.

Zunächst ohne Zelle Erkennung, LED und Messwerte prüfen. Danach unter Aufsicht bei kleinem zulässigen Strom STOPP und CLEAR im Stillstand testen. Kontrolliert Verbindungsverlust und Schutzabschaltung prüfen. Watchdog versucht bei fehlendem Heartbeat (>5 s) oder fehlenden gültigen Messdaten (>8 s) zu stoppen; keine Garantie bei USB-/Stromausfall. DI/DO, SD, RTC und Summer des Waveshare werden in 2.6 nicht angesteuert.

[Fehlerbehebung](FEHLERBEHEBUNG.md) · [Quellcode](../../ESP32-S3/)

## 2.6.7 – Dialoge, RGB-Legende, CLEAR und WLAN

- Anwendungsdialoge (Web-Interface, Firmware-Assistent, Zellprofil, Bestätigungen und Hinweise) verwenden das gewählte Dark-/Light-Design. Windows-Dateiauswahldialoge bleiben systemverwaltet.
- RGB-Legende in der Kopfzeile: Gelb dauerhaft (Start/Sync/Netzwerk fehlt), Rot 1 Hz (Tester fehlt oder Fehler), Grün dauerhaft (bereit), Grün 2 Hz (authentifizierter Client verbunden, auch im Stillstand). Animation ist eine Erklärung, keine Messung der physischen LED.
- Vor Zyklus/Nur laden/Nur entladen: Sicherheitsfreigabe, dann CLEAR & Start, Ohne CLEAR oder Abbrechen. CLEAR (08) wird real gesendet; archivierte Daten bleiben erhalten. Erst zwei frische Stillstandsrahmen mit Ah=Wh=0 erlauben den Start. Timeout nach 10 s, STOPP oder Verbindungsverlust verhindern den Start. Beim Web-Start wird die CLEAR-Auswahl mit der einmaligen lokalen Freigabe gespeichert.
- Ruhepause kann lokal bei frischen Stillstandsdaten nach Bestätigung übersprungen werden.
- WLAN-RSSI des ESP32 in dBm und vier Signalbalken, Aktualisierung ca. alle 2 s. LAN/PoE zeigt keinen RSSI, alte Firmware liefert „—“. Für RSSI muss die Firmware aktualisiert werden; alle übrigen Änderungen funktionieren mit Firmware 2.6.5.
- Firmware-Watchdog und Ladegrenzen unverändert. Ein vollständiger ESP-IDF-Build und praktische Windows-/Hardwaretests stehen aus.

## Connection overview / Anschlussübersicht

[Diagram](ANSCHLUSS.md)
