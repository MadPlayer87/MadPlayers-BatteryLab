# MadPlayer’s BatteryLab 2.7.4 – Linux Edition

## Status / Umfang

Portierung der getesteten Windows-Version 2.7.4. Linux ist eine neue Portierung und noch nicht am echten YPSDZ/ESP32 auf Linux hardwarevalidiert. Die Windows-Version bleibt unverändert. Die Anwendung läuft als lokaler Go-Prozess; die neu implementierte Oberfläche wird im Standardbrowser geöffnet (kein Cloud-Dienst, keine GUI-Bibliothek, kein Python für die normale Benutzung). Der optionale LAN-Webserver bleibt separat. Keine Wine-Installation erforderlich.

Unterstützte CPU-Architekturen: Linux x86_64 und AArch64 (64-Bit ARM, z. B. Raspberry Pi OS 64-bit). Nicht für 32-Bit ARM, macOS oder Home Assistant OS als Add-on. Empfohlen: Linux mit grafischer Desktop-Sitzung, moderner Browser, xdg-open. Das Binary ist nicht signiert.

## Start

Das Archiv in einen beschreibbaren Benutzerordner entpacken. Im Ordner:

```bash
chmod +x Start-BatteryLab.sh BatteryLab-linux-*
./Start-BatteryLab.sh
```

Bei fehlendem automatischen Browserstart die im Terminal ausgegebene lokale URL öffnen. `./Start-BatteryLab.sh --no-browser` unterdrückt das automatische Öffnen. Die URL enthält einen zufälligen lokalen Sitzungsschlüssel; nicht weitergeben. Der lokale UI-Server bindet ausschließlich an 127.0.0.1. Die Anwendung darf nicht als root gestartet werden. Ein zweiter Start desselben Benutzerkontos wird gesperrt.

**Wichtig:** Das Schließen des Browser-Tabs beendet den Go-Prozess und einen laufenden Test NICHT. Zum Beenden zuerst STOPP, tatsächlichen Stillstand am Gerät prüfen, dann „Beenden“. Auch Ctrl+C im Terminal beendet die Verbindung und versucht den Stopp, bestätigt aber nicht den physischen Stillstand. Nicht während des Flashens beenden.

## USB und ESP32

Direkte USB-Verbindung zum CH340: 9600 Baud, 8E1. Unter Linux wird ein Port wie `/dev/ttyUSB0`, `/dev/ttyACM0` oder `/dev/serial/by-id/...` ausgewählt. Originalsoftware und serielle Monitore vorher schließen. Berechtigungen prüfen:

```bash
ls -l /dev/ttyUSB* /dev/ttyACM* 2>/dev/null
groups
```

Bei Debian/Ubuntu/Raspberry Pi OS ist häufig `dialout` zuständig:
`sudo usermod -aG dialout "$USER"` und danach abmelden/anmelden. Auf anderen Distributionen kann die Gruppe abweichen; keine pauschalen chmod-777-Regeln. Der Linux-Treiber ch341 ist typischerweise Bestandteil des Kernels. Geräteports können sich beim Abziehen ändern.

Für ESP32-S3 automatisch suchen oder IPv4 manuell eingeben, den 64-stelligen Verbindungscode eingeben, verbinden. Die native ESP32-Firmware 2.7.4 ist unverändert. WLAN/LAN, Diagnose, RSSI und TCP/UDP-Erkennung nutzen den vorhandenen Protokollkern. Für die Netzwerkverbindung TCP 5000 und UDP 5001 im vertrauenswürdigen LAN erlauben. Keine Portfreigabe ins Internet. WLAN-Roaming-Toleranz bleibt begrenzt; ein echter Verbindungsabbruch stoppt den Test. Kein automatischer Wiederanlauf.

## Funktionen

- Zyklus, Nur laden, Nur entladen; CLEAR am Gerät und zwei Bestätigungsrahmen vor Start.
- Phasenwechsel, Entscheidung bei vorzeitigem Ladeende, Ruhepause überspringen, STOPP.
- Live-Messwerte, ETA, Gesamt- und vier Einzelgrafen, Tooltip, Phasenauswahl; Dark/Light, Deutsch/Englisch.
- Zellprofile, benutzerdefinierte Zellen, Referenz aus JSON-Prüfbericht, Zellhistorie.
- CSV-Import, CSV-/PNG-Export, PDF-/JSON-Bericht, PDF aus Archiv. Logs automatisch `MadPlayers Battery Lab Logs/JJJJ/MM/TT` neben den Binaries.
- Netzwerksuche, manuelle IP, letzter ESP32, Diagnose, Restart-Suche, animierte RGB-Legende.
- Optionaler LAN-Webserver (Port 8765, HTTP Basic Auth, lokale Startfreigabe).
- Integrierter ESP32-S3-Firmware-Assistent.

Unterschiede zu Windows: Browser-Oberfläche statt Win32/GDI, native Windows-Dateidialoge entfallen; Diagrammgestaltung und Dialoge sind neu und nicht pixelidentisch. Linux verwendet keinen Windows-DPAPI-Schlüsselspeicher: Der Verbindungscode wird nicht dauerhaft gespeichert und muss ggf. erneut eingegeben werden. Unauthentifizierte ältere TCP-Monitor-/Legacy-Bridge-Modi sind in der Linux-Oberfläche bewusst nicht freigegeben. CSV-Import und JSON-Upload sind auf 32 MB begrenzt. Die UI-Sprache umfasst die Hauptfunktionen, einzelne technische Meldungen können deutsch bleiben. Der optionale Webserver benötigt kein Root. Kein automatischer Neustart eines Batterietests.

## Fabrikneuen ESP32-S3 unter Linux flashen

Einmalig ESP-IDF **5.5.x** (vorzugsweise 5.5.6) nach der offiziellen Espressif-Anleitung für ESP32-S3 installieren. Beispiel: `~/esp/esp-idf` mit `install.sh esp32s3`; `source ~/esp/esp-idf/export.sh`; `idf.py --version`. Download und Toolchain kommen von Espressif; nicht in diesem Paket enthalten. Arduino-IDE ist nicht erforderlich.

1. Tester stoppen, unabhängigen Stillstand prüfen, Tester abziehen. Waveshare: OTG-Jumper nach Herstelleranleitung entfernen.
2. ESP32 am USB-UART/COM-Programmieranschluss per Datenkabel anschließen; **nicht** am OTG-Host-Port flashen.
3. In BatteryLab „ESP32 Firmware“ öffnen; absoluter Pfad zum ESP-IDF-Verzeichnis, Programmierport, Hardware und Netzwerkmodus auswählen. Bei WLAN SSID/Passwort eingeben.
4. Flash-Freigabe bestätigen und „Firmware erstellen und aufspielen“. Der Assistent extrahiert die integrierten Quellen in einen privaten temporären Ordner, prüft den Chip mit esptool, kompiliert und schreibt die Firmware über den ausdrücklich ausgewählten Port.
5. Individuellen 64-stelligen Code privat sichern. PC abziehen; USB-Host-Versorgung und Jumper nach Board-Anleitung konfigurieren. Tester an den OTG-Host-Port anschließen.
6. In BatteryLab suchen und mit dem Code verbinden.

Die ESP-IDF-Toolchain und der reale Flashablauf unter Linux wurden hier nicht praktisch ausgeführt. Alte Firmware wird beim Flashen überschrieben. Keine Zugangsdaten, Konfigurationsdateien oder personalisierten Firmware-BINs veröffentlichen.

Offizielle Dokumentation:
https://docs.espressif.com/projects/esp-idf/en/v5.5/esp32s3/get-started/
https://docs.waveshare.com/ESP32-S3-POE-ETH-8DI-8DO/Instructions-For-Use

## Sicherheit und Tests

Unabhängige Hardware-Schutzabschaltung erforderlich; Batteriegrenzen und geeignete Leitungen prüfen. Erst ohne Zelle testen, danach mit niedrigem zulässigem Strom unter Aufsicht. Nicht davon ausgehen, dass eine Nullmeldung, ein Neustart oder ein Software-STOPP den physischen Strom sicher unterbrochen hat.

In dieser Portierung: 134 Go-Tests inklusive Race-Detector erfolgreich, Linux amd64 und arm64 kompiliert, Windows amd64 weiterhin kompilierbar. Der amd64-Prozess wurde unter Linux gestartet; lokales API, Demo, CSV/PDF/PNG, USB-Pseudoterminal und CLEAR-before-start mit zwei simulierten Nullrahmen sowie STOPP wurden geprüft. UI-JavaScript-Syntax und isoliertes Chromium-Rendering mit Demo-Daten geprüft. Der Browser durfte in der Testumgebung nicht direkt zur lokalen Loopback-URL navigieren; vollständiger Browser-Integrationstest steht aus. ARM64, physischer CH340, reales ESP32-Netzwerk, ESP-IDF-Flash und Hardwarebetrieb noch nicht praktisch geprüft. Die Firmware-Verzeichnisse sind identisch; nur die synchronisierte README ist ggf. geändert, keine Firmware-Logik.

Quellcode: im mitgelieferten `Quellcode/` bzw. Repository-Archiv; Go 1.23+, `./Build-Linux.sh` baut beide Architekturen.

Lizenz MIT; Fremdkomponenten behalten ihre Lizenzen. Freiwillige Unterstützung herzlich willkommen:
https://buymeacoffee.com/madplayer


2.7.5: phase counters and auto-follow cycle log. Firmware remains 2.7.4. Hardware validation of this update is pending.

## 2.7.7 – App-Zugang und AppImage

App-Einstellungen in der Kopfzeile: separater HTTPS-Server (TCP 8766) nur für Anzeige, Passwort und Zertifikat-Fingerabdruck. [Android](../Android/README.md) · [AppImage](APPIMAGE.md). Die vorbereiteten AppDirs sind noch keine fertigen AppImages.
