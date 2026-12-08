> Historisch: Fuer neue ESP32-S3-Installationen Version 1.8 bitte ../ESP32-S3/README.md nutzen.

# USB-Netzwerkbrücke für YPSDZ

## USB-Hardware bestätigt
Das Gerät hat USB-C als Geräteschnittstelle, nicht zwangsläufig einen physischen RS-232-Anschluss. Unter Windows im Geräte-Manager den neu auftauchenden COM-Port öffnen → Eigenschaften → Details → Hardware-IDs. Alternativ PowerShell: `Get-PnpDevice -Class Ports | Format-Table FriendlyName,InstanceId -AutoSize`. Bei Linux: `lsusb` und `ls -l /dev/serial/by-id/`. Die VID/PID des **Testers** notieren, nicht die des ESP32-Programmierports. Der Screenshot des YPSDZ bestätigt CH340, VID 1A86, PID 7523, REV 0264. Die USB-YAML-Dateien filtern exakt diese VID/PID.

| USB-Chip | Beispiel-VID:PID | ESPHome type |
|---|---|---|
| CH340 | 1A86:7523 | ch340 |
| CP210x | 10C4:EA60 | cp210x |
| FT232 | 0403:6001 | ft23xx |
| PL2303 | 067B:2303 | pl2303 |
| Standard CDC ACM | gerätespezifisch | cdc_acm |

Die aus dem Originalprogramm ermittelten Einstellungen sind 9600 Baud, 8 Datenbits, gerade Parität, 1 Stoppbit, keine Flusssteuerung. Nicht an TTL oder echte ±RS232-Pegel anschließen. USB benötigt einen Host mit korrekter VBUS-Versorgung; keine zwei USB-Stromquellen ungeprüft verbinden. Die elektrische Isolation des Testers ist unbekannt. Keine ungeprüfte Verbindung zu anderen geerdeten Geräten.

## Option A – ESP32-S3 N16R8F mit USB-Host (Zielhardware)

- Vorlagen setzen 16 MB Flash; PSRAM wird nicht benötigt. N16R8F beschreibt das Modul, nicht die genaue Board-Beschaltung. esp32-s3-devkitc-1 ist ein generischer Ausgangspunkt; Host-VBUS und OTG-Buchse anhand des konkreten Boards verifizieren.
- ESPHome **2026.10 oder neuer** mit ESP-IDF und nativem `usb_host`, `usb_uart` und `uart_tcp`.
- Das Board muss den nativen USB-OTG-Port herausführen und das angeschlossene USB-Gerät mit 5 V VBUS versorgen können. Ein normaler USB-UART-Programmierport ist kein Host. USB-C-OTG-Adapter mit USB-A-Buchse plus vorhandenes USB-A-zu-C-Kabel verwenden; je nach Board separat versorgen. Ein klassischer ESP32, ESP32-C3 oder ESP8266 ohne externen USB-Host ist ungeeignet.
- `esp32-monitor.yaml` nach ESPHome kopieren, Board und `pc_ipv4` anpassen (USB-Typ und VID/PID bereits bestätigt). `wifi_ssid` und `wifi_password` in secrets.yaml hinterlegen. PC-IP im Router reservieren. `esphome run esp32-monitor.yaml`. Monitor-Modus in BatteryLab, IP des ESP32 und Port 5000. Firmware wurde nicht im ESPHome-Compiler geprüft, YAML basiert auf offizieller Dokumentation.
- `esp32-watchdog-EXPERIMENTELL.yaml` und `battery_guard.h` sind ein eigener Firmware-Entwurf mit BatteryLab-Handshake, lokaler Heartbeat-Überwachung, STOPP-Versuchen und Prüfung von zwei Stillstandsrahmen. Nur auf dem Prüfstand verwenden; **nicht auf einem echten Akku erstmals testen**. Der C++-Header wurde auf Linux mit einem UART-Mock kompiliert, nicht mit ESP-IDF/ESPHome. USB-Versorgung, VCP-Treiber, Timing und lokale Abschaltung sind noch unbestätigt. Das Firmware-Projekt ist exklusiv für BatteryLab; es stoppt auch manuell gestartete Tests bei Boot/Verbindungsverlust. Kein Firmware-Binary enthalten.
- Erst ohne angeschlossene Zelle testen, danach mit geeigneter abgesicherter Testzelle und geringem Strom, unabhängiger Hardware-Abschaltung und Aufsicht. Vor jedem produktiven Zyklus absichtlich WLAN/PC abschalten und das tatsächliche STOPP-Verhalten am Gerät überprüfen. Nie auf Software allein verlassen.

## Option B – Raspberry Pi / Linux-Rechner (empfohlen für erste vollständige Remote-Steuerung)

USB direkt oder per OTG an Linux-Host. LAN-Kabel bevorzugen, wenn möglich. Der Python-Dienst besitzt den Port exklusiv, sendet lokale STOPP-Befehle und prüft Stillstand vor der nächsten Verbindung. Der Tester ist dafür reserviert: nicht parallel am Display oder durch andere Software bedienen. Keine direkte Übertragung übers Internet.

```bash
sudo apt update
sudo apt install python3-serial
lsusb
ls -l /dev/serial/by-id/
sudo usermod -aG dialout "$USER"
# Ab- und wieder anmelden; Pfad/IP durch reale Werte ersetzen.
python3 bridge.py --device /dev/serial/by-id/DEIN_GERAET --allow 192.168.1.10 --port 5000
```

Falls kein by-id-Link existiert, tatsächlichen `/dev/ttyUSB0` oder `/dev/ttyACM0` prüfen (nach Neustart kann sich die Nummer ändern). Windows: `Remote TCP · Watchdog`, IP des Linux-Hosts `:5000`, Verbinden. Start wird erst nach frischem bestätigtem Stillstand freigegeben. Der Watchdog-Handshake ist KEINE Authentifizierung: nur im vertrauenswürdigen, isolierten LAN, Firewall auf PC-IP, keine Portweiterleitung, kein öffentlicher Zugriff. Ein optionaler Systemdienst kann mit `batterylab-bridge.service.example` eingerichtet werden; User/Pfad/Adresse ändern. Ein Neustart des Dienstes versucht STOPP; startet nie selbst einen Test. USB-Abziehen, Hardwaredefekt oder Stromausfall können den lokalen STOPP verhindern. Die Software läuft nicht autonom weiter, wenn der PC weg ist. Das Gerät vor Ort kontrollieren.

## Nachweise / Referenzen
- ESPHome USB-Host: https://esphome.io/components/usb_host/
- ESPHome USB UART: https://esphome.io/components/usb_uart/
- ESPHome UART TCP: https://esphome.io/components/uart_tcp/
- Espressif USB-Host VCP: https://docs.espressif.com/projects/esp-idf/en/stable/esp32s3/api-reference/peripherals/usb_host.html
- Python-Bridge: `python3 -m unittest -v test_bridge.py` (kein pyserial für die Mock-Tests erforderlich; pyserial für echte Geräte nötig).

Nicht verifiziert: reale Hardware, ESPHome-Build, Windows GUI/DPI/Dark-Rendering, USB-Abbruch und STOPP des realen Testers. Die Bridge-Firmware ist ein Entwicklungsstand, keine sicherheitszertifizierte Steuerung.

## Android (1.1)
Beide ESPHome-Vorlagen erlauben jetzt reservierte PC- und Telefon-IP (`pc_ipv4`,
`phone_ipv4`). Watchdog bleibt exklusiv: niemals gleichzeitig PC und Telefon
direkt verbinden. Windows-LAN-Anzeige benutzt dagegen den PC, nicht den ESP32.
Die Änderung ist nicht in ESPHome kompiliert oder hardwaregetestet.

## 1.6 – CLEAR
Watchdog-Firmware bzw. bridge.py aktualisieren: frühere Fassungen filterten
08 aus. Neue Fassungen geben den exakten Clear-Rahmen nur bei frischem
Stillstand und gültigem Heartbeat frei. Der Handshake bleibt aus
Kompatibilitätsgründen unverändert. ESPHome-Firmware noch nicht kompiliert
oder am Gerät getestet. Für Erstprüfung direkte USB-Verbindung bevorzugen.
