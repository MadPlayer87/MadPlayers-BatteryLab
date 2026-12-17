<p align="center"><img src="docs/images/logo.png" alt="MadPlayer’s BatteryLab" width="720"></p>

# MadPlayer’s BatteryLab für den YPSDZ-0550 Batterietester

**Freie, quelloffene Software für den Batterietester YPSDZ-0550.**

![Version](https://img.shields.io/badge/version-2.7.22-blue) ![Lizenz](https://img.shields.io/badge/Lizenz-MIT-green) ![Status](https://img.shields.io/badge/Status-Update%20in%20validation-blue)

[🇬🇧 English](README.md) · [Bedienungsanleitung](docs/de/BEDIENUNG.md) · [ESP32-Flash-Anleitung](docs/de/FLASH.md) · [Fehlerbehebung](docs/de/FEHLERBEHEBUNG.md) · [Projekt unterstützen](SUPPORT.md)

BatteryLab ist eine native Windows-Anwendung für die Prüfung einzelner Batteriezellen. Kein Browser, Home Assistant oder ESPHome erforderlich. Optional gibt es ein Web-Interface für Anzeige und lokal freigegebene Fernsteuerung.

[![Buy Me a Coffee](https://img.shields.io/badge/Buy%20me%20a%20coffee-FFDD00?logo=buymeacoffee&logoColor=black)](https://buymeacoffee.com/madplayer)

[Unterstütze BatteryLab freiwillig](https://buymeacoffee.com/madplayer)

[Code signing policy / Codesignatur-Richtlinie](docs/CODE-SIGNING.md) · Die Windows-Authenticode-Signierung ist für freigegebene SignPath-Releases vorbereitet. Maßgeblich sind die Release-Hinweise und die tatsächliche Signatur; ältere unsignierte Builds bleiben unsigniert.

<!-- batterylab-video-tutorial-start -->
## Video-Tutorials - BatteryLab 2.7.16

| Deutsch | English |
| --- | --- |
| [![Deutsches Tutorial auf YouTube ansehen](https://i.ytimg.com/vi/pKLMwne7C6I/hqdefault.jpg)](https://www.youtube.com/watch?v=pKLMwne7C6I) | [![Watch the English tutorial on YouTube](https://i.ytimg.com/vi/flbhmcWDVpc/hqdefault.jpg)](https://www.youtube.com/watch?v=flbhmcWDVpc) |
| [**Auf Deutsch ansehen**](https://www.youtube.com/watch?v=pKLMwne7C6I) | [**Watch in English**](https://www.youtube.com/watch?v=flbhmcWDVpc) |

Je 3:36 - ESP32 flashen, Verbindung einrichten, simulierter Batterietest, historische echte Entladeaufzeichnung, Android-App und automatische PDF-Berichte. KI-Sprecherstimme; einige Abschnitte sind Simulationen. Die englische Fassung zeigt die ursprünglichen deutschen Bildschirmaufnahmen.
<!-- batterylab-video-tutorial-end -->

**2.6.2:** Korrektur des Phasenwechsels bei kurzzeitiger Reststrommeldung am plausiblen Lade-/Entladeende. Bestätigung durch zwei Stillstandsrahmen innerhalb von maximal fünf Sekunden; STOPP und Schutzgrenzen bleiben aktiv. Firmware 2.6 unverändert.

**2.6.5:** Automatische Wiederherstellung nach Client-Trennung oder Heartbeat-Ausfall, bei Bedarf CH340 neu öffnen. ESP32 neu flashen; kein automatischer Testneustart.

**2.7.4 – Neustart-Wiedererkennung:** Nach manuellem ESP32-Neustart sucht Windows bis zu 60 Sekunden nach dem gleichen Gerätenamen, auch bei geänderter DHCP-IP. Der alte Eintrag wird als unbestätigt gekennzeichnet. Verbinden bleibt während der Suche gesperrt; keine automatische Messungswiederaufnahme. Firmware meldet READY nur bei offenem TCP-Listener, schließt USB und Server vor manuellem Neustart und protokolliert Bindefehler. Firmware neu flashen; Praxistest von 2.7.4 laut Entwickler erfolgreich.


## Praxiseinblick: Version 2.7.4

Die folgenden Aufnahmen stammen aus einer echten Bildschirmaufzeichnung vom 8. Dezember 2026. Zu sehen ist die laufende Entladung einer EVE LF100LA mit etwa 50 A. Der Entwickler meldet erfolgreiche praktische Tests der Version 2.7.4. Dies ist keine unabhängige Sicherheitszertifizierung. Netzwerkidentifikatoren, Zugangsfelder und lokale Pfade wurden verdeckt.

![Live-Entladung](docs/images/video-274/01-live-discharge.png)

![Animierter Verlauf und Messpunktanzeige](docs/images/video-274/live-discharge.gif)

| Funktion | Originalaufnahme |
|---|---|
| Interaktive Messpunkte | [Screenshot](docs/images/video-274/02-hover-tooltip.png) |
| ESP32-Diagnose und WLAN-RSSI | [Screenshot](docs/images/video-274/03-esp32-diagnostics.png) |
| Web-Interface-Einstellungen | [Screenshot](docs/images/video-274/04-web-interface.png) |
| Netzwerkdiagnose | [Screenshot](docs/images/video-274/05-network-diagnostics.png) |

[ESP32-S3 Anschlussübersicht](docs/de/ANSCHLUSS.md)

## Neu in 2.7.22: WLAN-Anzeige in Windows

- Gebogene WLAN-Bögen, vier farbige Balken, dBm und Empfangsbewertung in der Windows-Kopfzeile und im ESP32-Live-Statusfenster. Android-Anzeige und Firmware 2.7.12 unverändert.

## Neu in 2.7.21: Frühstopp-Entscheidung in der Android-App

- Der native Frühstopp-Dialog erscheint auch in der geöffneten App mit Spitzen-/Sollwerten, Endstrom und Warnhinweis. Fortsetzen oder Abbrechen nur nach expliziter PC-Freigabe und frischen Stillstandsdaten. Später/Schließen entscheidet nichts.
- Beide Oberflächen verwenden dieselbe serverseitige Entscheidung. Eine veraltete oder doppelte Bestätigung wird verworfen; der Windows-Dialog schließt bei anderweitig erledigter Entscheidung. Lokale Einstellungen, Firmware- und Administrationsdialoge bleiben am PC. Kein automatischer Neustart oder Retry. Firmware 2.7.12 unverändert; App und PC zusammen aktualisieren. Praktischer UI-/Hardwaretest ausstehend.

## Neu in 2.7.20: ESP32-Verbindung aus der Android-App

- Die PC-Suche fragt auch die ausgewählte bzw. letzte bekannte ESP32-IP direkt ab. Der Gerätename bleibt bei fehlender UDP-Antwort erhalten. Die App zeigt Name, IP und PC-Code-Verfügbarkeit vollständig an und bevorzugt die PC-Auswahl.
- Der aktuell am PC eingetragene gültige Code wird für genau diese Adresse verwendet; alternativ der bereits authentifizierte oder gespeicherte Code. Kein Code im Handy. Kurze reine Statusabfrage bei der Wiederherstellung, danach höchstens ein authentifizierter Verbindungsversuch. Kein automatischer Teststart.
- Konkrete Fehlermeldungen für USB/COM, TCP, ESP32-Bereitschaft, Authentifizierung und abgelaufene Freigabe. Schutzprüfungen, TLS und Einmal-Tokens bleiben erhalten. Firmware 2.7.12 unverändert. PC und App gemeinsam aktualisieren; Praxistest steht aus.

## Neu in 2.7.19: ESP-WLAN-Empfang und LED-Legende

- Windows zeigt wieder WLAN-Symbol, vier farbige Empfangsbalken und dBm-Wert neben der Kopfzeile; bei schmalen Fenstern in der Diagnosezeile. Android zeigt denselben ESP-Messwert und die animierte LED-Legende, nicht das WLAN des Handys. Fehlende/veraltete Werte werden grau dargestellt; LAN/PoE ohne WLAN-Balken. Firmware 2.7.12 unverändert.

## Neu in 2.7.18: GitHub-Updates

- Windows und Android prüfen GitHub Latest beim Start und alle sechs Stunden im laufenden Betrieb. Der Update-Button erlaubt auch eine manuelle Prüfung. Nur neuere stabile Releases mit passenden Dateien werden akzeptiert. HTTPS, SHA-256 und Dateigröße werden geprüft. Die Windows-EXE ist nicht Authenticode-signiert; SHA-256 ersetzt keine unabhängige Codesignatur.
- Windows installiert die neue EXE im gleichen beschreibbaren Ordner neben der bisherigen und startet sie nach dem Beenden des alten Prozesses. Die alte EXE bleibt als Rückfallversion erhalten; alte Verknüpfungen werden nicht verändert. Installation nur bei getrenntem Tester und sicherem Zustand. Messordner und Einstellungen bleiben erhalten.
- Android prüft Paket-ID, höhere Versionsnummer und vorhandenes Signaturzertifikat vor dem Android-Installationsdialog. Bei Bedarf Installation aus dieser App erlauben. Keine stille Installation. Während der Installation ist die Überwachung unterbrochen; Test vorher beenden. Firmware und Linux-Updater unverändert.

## Neu in 2.7.17: Android-Layout, Live-Zyklusprotokoll und ESP32-Code nur am PC

- Android-Systemleisten und Kameraausschnitt bleiben auch beim Scrollen frei. Das Zyklusprotokoll zeigt laufende und abgeschlossene Phasen sowie Ruhepausen.
- Windows: Nur das ESP32-Statuskästchen blinkt, der Text bleibt konstant farbig.
- App-Suche und Verbindung erfolgen am PC (ESP32, USB/COM, private IPv4 manuell, TCP Monitor/Watchdog). ESP32-Code einmal am PC einrichten und speichern. Windows nutzt DPAPI-gespeicherte Codes, Linux den letzten Code im Arbeitsspeicher. Neue Geräte müssen lokal eingerichtet werden. Die App sendet keinen ESP32-Code. PC-Zugang und Sicherheitsprüfungen bleiben erforderlich.
- Desktop und Android gemeinsam aktualisieren. ESP32-Firmware bleibt 2.7.12. Gerätetest noch offen.

## Neu in 2.7.16: Automatische PDF-Prüfberichte

- Nach einem echten Lade-, Entlade- oder gesamten Zyklustest wird der PDF-Prüfbericht automatisch neben Mess-CSV, Ergebnis-CSV und JSON-Bericht gespeichert. Auch gestoppte/abgebrochene Tests mit Messdaten werden mit tatsächlichem Status archiviert. Keine automatische PDF für Demo oder reines Monitoring; manueller Export bleibt erhalten. Kein PDF-Fenster öffnet sich.
- Firmware 2.7.12 und Android-Signatur unverändert.

## Neu in 2.7.15: Animierter ESP32-Status in der Kopfzeile

- Windows-Kopfzeile bildet den gemeldeten ESP32-LED-Zustand nach: READY grün dauerhaft, CONNECTED grün 2 Hz, USB-WAIT rot 1 Hz, Sync/Suche gelb. Der Text bleibt in der Dunkelphase lesbar. Keine Messung der physischen LED.
- Desktop und Android 2.7.15, ESP32-Firmware 2.7.12 unverändert. Repository-Name enthält die Modellbezeichnung YPSDZ-0550.

## Neu in 2.7.14: Vollständige Geräteverbindung und ESP-Diagnose in Android

- Suche nach ESP32 und USB/COM am PC. Auswahl: ESP32 automatisch oder private IPv4 manuell, USB/COM, TCP Monitor und ältere Watchdog-Bridge. TCP-Port 5000; nicht authentifizierte TCP-Verbindungen nur Anzeige und STOPP per App. Neuer ESP32 benötigt seinen 64-stelligen Hex-Code; Wiederverwendung des Codes nur bei derselben IP.
- Live-Gerätename (UDP-Meldung), Adresse, Verbindungsart, Heartbeat, Uptime, Link/RSSI, Abbrüche, USB-Neustarts und Firmwarevergleich. Alte Diagnosedaten verschwinden. Firmware-Soll bleibt 2.7.12. PC-Freigabe und Einmal-Token bleiben erhalten. Kein automatischer Teststart. STOPP und Stillstand vor Trennen.
- Android und Desktop 2.7.14; App-ID und Signaturschlüssel bleiben erhalten. Hardware- und Android-Oberflächentest stehen aus.

## Neu in 2.7.13: ESP32-Verbindung aus der Android-App

- **ESP32 verbinden / ESP32 trennen** in der App. Die PC-Software verbindet den zuletzt dort eingerichteten, authentifizierten ESP32. Einmal am PC verbinden und unter Windows den Verbindungscode speichern, wenn auch nach Programmneustart verbunden werden soll. Kein direkter Zugriff des Handys auf den ESP32, kein automatischer Teststart.
- Die lokale Fernsteuerungsfreigabe bleibt beim Trennen und Wiederverbinden bestehen. Widerruf direkt in den App-Einstellungen. Windows stellt eine ausdrücklich gespeicherte Freigabe mit Passwortspeicherung + Autostart wieder her; Linux behält sie im laufenden Dienst. Beenden des App-Zugangs widerruft sie.
- Während eines Tests oder ausstehendem CLEAR ist Trennen gesperrt: zuerst STOPP und Stillstand prüfen. Alte Befehlstoken verfallen bei Verbindungswechsel. Firmware bleibt **2.7.12**. PC und signierte APK gemeinsam aktualisieren; Praxistest steht aus.

## Neu in 2.7.12: ESP32-Diagnose und Android-Design

- Hauptfenster unter Windows: eigene Live-Zeile für Heartbeat, Uptime, Verbindungsabbrüche, USB-Neuinitialisierungen und Firmware-Vergleich, auch bei schmalen Fenstern. Linux-Status und Live-Dialog zeigen ebenfalls die Firmware an.
- Die neue lesende BLSTATUS3-Antwort meldet die installierte Firmware-Version; ältere Firmware bleibt kompatibel, meldet jedoch `unbekannt`. Mitgelieferte Firmware: 2.7.12. Für die Versionsmeldung den Test sicher beenden, Tester abziehen und die neue Firmware nach bestehender Anleitung flashen. Testerbefehle, Watchdog und Ladegrenzen bleiben unverändert. Vergleich mit der mitgelieferten Firmware, keine Online-Update-Abfrage. UDP-Diagnose ist informativ, kein kryptografischer Nachweis.
- Android 2.7.12 erhält das originale große Windows-Logo und den vollständigen Namen MadPlayer's Battery Lab. App-ID und dauerhafte Signatur bleiben unverändert.

## 2.7.11: ESP32-Live-Status

- ESP32-Statusfenster aktualisiert sich automatisch über die vorhandene lesende Statusabfrage (etwa alle zwei Sekunden). Veraltete Werte werden nach fünf Sekunden ausgeblendet. Das Fenster blockiert die Hauptbedienung nicht. Windows und Linux; Firmware unverändert.

## Neu in 2.7.10: Live-Clients und Windows-Autostart

- App-Clientzähler (letzte erfolgreiche authentifizierte Abfrage innerhalb von 12 s); Android-Installationen zählen getrennt.
- Windows: aktivierte App-/Web-Zugänge werden mit gespeicherten DPAPI-Zugangsdaten beim nächsten Programmstart im Anzeigemodus wiederhergestellt. Damals blieb Fernsteuerung eine lokale Sitzungsfreigabe (ab 2.7.13 geändert). App: Passwort merken + Autostart aktivieren. Explizites Stoppen deaktiviert den Autostart. Nach Installation einmalig Zugänge neu starten.
- VPN: Ziel ist die erreichbare PC-LAN-IP, TCP 8766 (App) bzw. 8765 (Web). Keine Internet-Portfreigabe. Linux-Zugangsdaten weiterhin nur im Arbeitsspeicher.

## Neu in 2.7.9: Android-Fernsteuerung und Vorlagen

- Native Android-App (Android 8+) mit fest geprüftem HTTPS-Zertifikat (TCP 8766). Live-Messwerte, Leistung, Phasen-Ah/Wh, ETA, Diagramm und Zyklusergebnisse. Verbindung zum PC, nicht direkt zum ESP32.
- Am PC ausdrücklich freigebbare Steuerung des verbundenen Testers: Zyklus, Laden, Entladen, Testparameter, CLEAR vor Start, STOPP und Ruhepause überspringen. Sicherheitsprüfungen und CLEAR-Bestätigung bleiben erhalten. Firmware, Verbindungswechsel und Fortsetzung nach einem ungewöhnlichen Frühstopp bleiben lokal. Damals war bei neuer Tester-Verbindung eine erneute Freigabe nötig (ab 2.7.13 geändert). Keine automatische Befehlswiederholung.
- Benutzername und Passwort frei wählbar (12–128 UTF-8-Bytes), Passwort ein- und ausblendbar. Optional verschlüsselt speichern unter Windows (DPAPI) und Android (Android Keystore); Linux merkt das Passwort nur im laufenden Prozess. App-Zugang nach PC-Neustart standardmäßig aus.
- LiFePO₄-Einzelzellen-Vorlagen: 3,65 V Ladeschluss, 2,50 V Entladeschluss, 50 A Laden/Entladen und 5 A Endstrom. Schonende Vorlage: 5 A und 0,5 A Endstrom. Alle Werte auswählbar und editierbar; gültige letzte Pläne werden übernommen. 50 A sind nicht für jede Zelle geeignet.
- Öffentliche APK mit dauerhaftem Herausgeberschlüssel. Bei bisherigen Debug-APKs kann eine letzte Deinstallation nötig sein; spätere Updates mit gleichem Schlüssel und steigender versionCode behalten App-Daten.
- Linux AppImages für x86-64 und ARM64. Der Entwickler berichtet, dass die Fernsteuerung von 2.7.8 bei ihm funktionierte; Vorlagen und signierte Updates von 2.7.9 müssen noch auf einem Gerät geprüft werden. Firmware unverändert. [Android-Anleitung](Android/README.md) · [AppImage-Anleitung](docs/APPIMAGE.md).

## Download und Schnellstart

1. Unter **Releases** die Datei `MadPlayers_BatteryLab_2.7.19.exe` sowie `SHA256SUMS.txt` herunterladen.
2. In einem beschreibbaren Ordner ablegen, z. B. `D:\BatteryLab`. Prüfsumme in PowerShell mit `Get-FileHash -Algorithm SHA256 .\MadPlayers_BatteryLab_2.7.19.exe` vergleichen. Release-Hinweise und Authenticode-Signatur prüfen. Eine Prüfsumme ersetzt keine vertrauenswürdige Signatur.
3. Programm öffnen und zuerst **Zyklus-Demo** ohne angeschlossene Zelle testen. Oben Deutsch oder Englisch auswählen.
4. Für USB **USB / COM** und den CH340-Anschluss des Testers wählen. Originalsoftware vorher schließen. Für Netzwerkbetrieb die [Flash-Anleitung](docs/de/FLASH.md) beachten.

> **Sicherheit:** Steuerungssoftware für echte Batterietests. Geeignete Einzelzelle, belastbare Leitungen und unabhängige Hardware-Schutzabschaltung verwenden. Erste Tests mit kleinem Strom unter Aufsicht. PC, Netzwerk, LED und Watchdog ersetzen keinen Hardwareschutz. Die voreingestellten 50 A sind nicht für jede Zelle zulässig.

## Fabrikneuen ESP32-S3 direkt aus Windows flashen

Auch ein leerer ESP32-S3 N16R8F mit zwei USB-Anschlüssen lässt sich direkt aus BatteryLab einrichten. Die Firmware-Quellen sind in der EXE enthalten. Einmalig ESP-IDF 5.5.x (empfohlen 5.5.6) installieren; keine Arduino-IDE und keine vorinstallierte BatteryLab-Firmware erforderlich.

1. Tester stoppen und trennen. ESP32 über den USB-C-COM/USB-UART-Port mit dem PC verbinden.
2. **ESP32 Firmware** öffnen; Board, COM-Port, ESP-IDF und gegebenenfalls WLAN-Daten wählen.
3. **Firmware erstellen und aufspielen** anklicken. Der Assistent kompiliert, flasht und verifiziert die individuelle Firmware. Verbindungscode privat sichern.
4. PC abziehen und die Host-Versorgung nach Herstellerangaben konfigurieren. Den YPSDZ am nativen USB-OTG-Host-Port anschließen.
5. In BatteryLab automatisch suchen oder die IP manuell eingeben und authentifiziert verbinden.

![ESP32-S3 mit zwei USB-Ports – Funktionsillustration](docs/images/esp32-s3-dual-usb-de.png)

*Symbolische Darstellung; Positionen der Buchsen anhand der Board-Beschriftung prüfen. LAN/PoE nur bei geeigneter Hardware, etwa Waveshare; der Webserver läuft auf Windows. Beim Waveshare vor PC-Anschluss OTG-Jumper nach Herstelleranleitung entfernen. Keine Rückspeisung. [Ausführliche Anschlussübersicht](docs/de/ANSCHLUSS.md).*

## Funktionen

| Bereich | Funktionen |
|---|---|
| Prüfung | CC-Entladen, CC/CV-Laden, Laden → Entladen → Wiederaufladen; bis 20 Entladezyklen |
| Diagramme | Kombinierte V/A-Kurve, vier Einzelgrafen, Phasenauswahl, Maus-Tooltips, Endzeitschätzung |
| Auswertung | CSV/PNG, PDF-Berichte, Start-/Endspannung, Zellendatenbank, eigene Profile, Kapazitätsvergleich |
| Verbindung | USB CH340 9600 8E1, ESP32-Erkennung, Waveshare W5500 Ethernet/PoE, WLAN-Fallback |
| Oberfläche | Deutsch/Englisch, Hell/Dunkel, optionales Web-Interface |

![Echter historischer Demo-Screenshot](docs/images/chart-real.png)

*Originaler Screenshot einer älteren BatteryLab-Version (1.4), simulierte Messung. Die Menüabbildungen zu 2.6 sind anhand des Quellcodes nachgezeichnet und als Illustration gekennzeichnet.*

![Hauptfenster – Illustration](docs/images/main-de.png)

## Unterstützte Hardware

- YPSDZ-0550 mit CH340, VID `1A86`, PID `7523`. Andere Modelle nicht bestätigt.
- ESP32-S3 N16R8F DevKit: nativer USB-Host und geeignete VBUS-Versorgung erforderlich.
- Waveshare ESP32-S3-POE-ETH-8DI-8DO: WLAN/W5500-Ethernet, RGB GPIO38. Der Entwickler meldet einen erfolgreichen Remote-Praxistest und korrekte RGB-Zustände mit 2.6. Keine umfassende Hardware- oder Sicherheitszertifizierung.

[Tests](docs/TEST-STATUS.md) · [Build-Anleitung](docs/BUILD.md) · [Sicherheit](SECURITY.md)

## ❤️ Freiwillige Unterstützung

BatteryLab bleibt frei nutzbar, ohne Zeitlimit, Kapazitätslimit oder Lizenzzwang. Freiwillige Spenden sind sehr herzlich willkommen! Jeder noch so kleine Beitrag hilft bei Entwicklung, Hardwaretests, Dokumentation und möglichen Kosten der Codesignierung. [Jetzt einen Kaffee spendieren ☕](https://buymeacoffee.com/madplayer). Auch GitHub-Sterne, Fehlerberichte und Testfeedback sind willkommen. Alle Funktionen bleiben kostenlos. [Unterstützungsmöglichkeiten](SUPPORT.md).

Unabhängiges Projekt, keine Verbindung zu den Herstellern. MIT-Lizenz für den eigenen Code; Fremdkomponenten behalten ihre jeweiligen Lizenzen ([Hinweise](THIRD-PARTY-NOTICES.md)).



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

## Netzwerksuche und manuelle ESP32-Verbindung (2.6.6)

- **ESP32-S3 · automatisch** startet eine Hintergrundsuche über die aktiven IPv4-Netzwerkadapter. Die zuletzt erfolgreich authentifizierte IP wird zusätzlich direkt per UDP abgefragt.
- Wenn keine UDP-Antwort kommt, bleibt das zuletzt verbundene Gerät als `UNVERIFIED` (nicht bestätigt) auswählbar. **Verbinden** versucht dann einmalig den authentifizierten TCP-Zugriff. Kein automatischer Teststart oder Sitzungsübernahme.
- **ESP32-S3 · IP manuell** wählen, die aktuelle IPv4-Adresse (Port 5000 optional) und den zum Gerät gehörenden 64-stelligen Verbindungscode eingeben. Dieser Modus nutzt denselben HMAC-Watchdog-Handshake wie die automatische Verbindung. Der alte TCP-Monitor ist kein Ersatz dafür.
- Nach erfolgreicher Verbindung werden Name/IP im Benutzerprofil gespeichert; der Code nur nach Zustimmung über Windows DPAPI. Ein neues Windows-Tablet hat einen eigenen Schlüsselspeicher. Den Code vom ursprünglichen Flash-PC übernehmen, nicht öffentlich teilen.
- **Netzwerkdiagnose** links unten: Quell-IPs, Broadcast-Ziele, Sendeversuche und Antworten pro Adapter. Das Ergebnis wird zusätzlich als `MadPlayers Battery Lab Logs\YYYY\MM\DD\<Zeitstempel>_Netzwerkdiagnose.txt` gespeichert. `TX` ist kein Zustellnachweis; `RX` zählt eindeutige Geräteantworten je Adapter. Die Diagnose öffnet keine TCP-Steuersitzung. Adressen und Rechnerdaten vor Weitergabe anonymisieren.
- Bei fehlender UDP-Statusantwort, aber aktiver TCP-Verbindung, zeigt die Kopfzeile den fehlenden UDP-Status gesondert an. Keine Sicherheitsfreigabe aus der UDP-Diagnose.
- Wenn auch die direkte Verbindung scheitert: privates, vertrauenswürdiges Netzwerkprofil, Firewall-App-Freigabe für diese EXE, korrekte IP, VLAN-Routing und WLAN-Isolation prüfen. Port 5000/TCP muss erreichbar sein; UDP 5001 dient der Suche und Diagnose. Keine öffentliche Portfreigabe. Andere BatteryLab-Sitzung vorher beenden und Stillstand prüfen.

Die eingebettete Firmware ist identisch zu 2.6.5. Wer diese bereits installiert hat, braucht für 2.6.6 nicht neu zu flashen.

## 2.6.7 – Dialoge, RGB-Legende, CLEAR und WLAN

- Anwendungsdialoge (Web-Interface, Firmware-Assistent, Zellprofil, Bestätigungen und Hinweise) verwenden das gewählte Dark-/Light-Design. Windows-Dateiauswahldialoge bleiben systemverwaltet.
- RGB-Legende in der Kopfzeile: Gelb dauerhaft (Start/Sync/Netzwerk fehlt), Rot 1 Hz (Tester fehlt oder Fehler), Grün dauerhaft (bereit), Grün 2 Hz (authentifizierter Client verbunden, auch im Stillstand). Animation ist eine Erklärung, keine Messung der physischen LED.
- Vor Zyklus/Nur laden/Nur entladen: Sicherheitsfreigabe, dann CLEAR & Start, Ohne CLEAR oder Abbrechen. CLEAR (08) wird real gesendet; archivierte Daten bleiben erhalten. Erst zwei frische Stillstandsrahmen mit Ah=Wh=0 erlauben den Start. Timeout nach 10 s, STOPP oder Verbindungsverlust verhindern den Start. Beim Web-Start wird die CLEAR-Auswahl mit der einmaligen lokalen Freigabe gespeichert.
- Ruhepause kann lokal bei frischen Stillstandsdaten nach Bestätigung übersprungen werden.
- WLAN-RSSI des ESP32 in dBm und vier Signalbalken, Aktualisierung ca. alle 2 s. LAN/PoE zeigt keinen RSSI, alte Firmware liefert „—“. Für RSSI muss die Firmware aktualisiert werden; alle übrigen Änderungen funktionieren mit Firmware 2.6.5.
- Firmware-Watchdog und Ladegrenzen unverändert. Ein vollständiger ESP-IDF-Build und praktische Windows-/Hardwaretests stehen aus.

## 2.6.9 – Vorzeitiges Ladeende

Stoppt der YPSDZ in den ersten fünf Minuten der ersten Zyklus-Ladephase ohne bestätigten Endstrom, kann eine aktuelle Spannung nahe dem Ladeschluss (bis 20 mV darunter, beobachtete Spitzenspannung höchstens 20 mV darüber) zur manuellen Entscheidung führen. Auch wenn der volle Sollstrom bereits erreicht wurde, ist diese Rückfrage möglich. Nach STOPP und zwei frischen Stillstandsmeldungen wird lokal „Zyklus fortsetzen“ oder „Zyklus abbrechen“ angeboten. Kein automatischer Start während der Abfrage. Fortsetzen führt in die eingestellte Ruhepause und danach zur Entladung. Das Protokoll kennzeichnet die erste Phase als „Frühende bestätigt“, nicht als regulär abgeschlossene Vorladung. Die Spannung allein beweist keine volle Zelle. Ein identischer letzter aktiver Messrahmen mit geändertem Stoppstatus wird zunächst bis zu acht Sekunden auf Stillstand geprüft (STOPP sofort, zwei frische zeitlich getrennte Messrahmen mit höchstens 0,05 A). Nicht abklingender oder wieder ansteigender Strom, falscher Modus, fehlende Kommunikation oder unzulässige Spannung führen weiterhin zum Abbruch. Firmware unverändert.

## 2.6.8 – Kompakte RGB-Legende und Freigabe

Die animierte Kopfzeilenlegende trägt jetzt die Bezeichnung ESP-RGB-LED. Die Freigabe zeigt nur die Sollwerte der gewählten Betriebsart; beim Zyklus zusätzlich die Reihenfolge Laden, Entladen und Wiederaufladen sowie ggf. die Ruhepause. Das Phasenlimit bleibt als Sicherheitsgrenze aktiv. CLEAR-Abfrage, Steuerung und Firmware sind unverändert. Kein erneutes Flashen gegenüber 2.6.7 nötig.

## 2.7.0 – Tagesarchiv und grafische Dialoge

Messdateien, CLEAR- und Netzwerkdiagnosen, CSV-/PNG-Exporte und PDF-/JSON-Berichte liegen im automatisch angelegten Ordner `MadPlayers Battery Lab Logs/JJJJ/MM/TT` neben der EXE. Gleiches Datum = gleicher Ordner. Ein laufender Zyklus bleibt im Startordner; neue Exporte verwenden das heutige Datum. Zellprofile, Einstellungen und verschlüsselte Zugangsdaten bleiben im Benutzerprofil. Die Meldungen nutzen gezeichnete Symbole, farbige Schaltflächen und bei relevanten Daten Messwert-Kacheln und Balken. Windows-Systemdateiauswahl bleibt systemverwaltet. Auf sehr kleinen Bildschirmen können Kacheln zugunsten des vollständigen scrollbaren Textes entfallen. Kein Firmwareupdate erforderlich.

## 2.7.3 – Ladeende-Prüfung und WLAN-Roaming

- Eine bereits beendete erste Zyklus-Ladephase kann auch bei einer zuletzt gemessenen Spitze bis 30 mV oberhalb des Sollwerts zur manuellen Prüfung angeboten werden, sofern ein Nullstrom-Stopp mit Spannung innerhalb der bisherigen 20-mV-Prüfgrenze vorliegt. Es gelten weiterhin das 5-Minuten-Fenster und zeitnahe Messwerte. STOPP und zwei zeitlich getrennte Stillstandsmeldungen sind erforderlich. Keine Erhöhung der programmierten Ladespannung, keine automatische Fortsetzung, keine Anerkennung als reguläre Vollladung. Bei mehr als 20 mV Überschreitung weist der Dialog ausdrücklich auf die nötige Überprüfung von Tester, Zelle und Spannungsmessung hin.
- WLAN-Roaming: maximal 3 s Toleranz für einen authentifizierten bestehenden ESP32-TCP-Kanal bei kurzzeitigem WLAN-Verlust und Rückkehr zur selben IP. Kein neuer Client, keine Befehlswiederholung und keine automatische Wiederaufnahme eines gestoppten Tests. Ein echter TCP-Fehler, andere IP/Schnittstelle oder Timeout führt weiterhin zur Sicherheitsabschaltung. Windows wiederholt ausschließlich einen fehlgeschlagenen Ein-Byte-Heartbeat (0 gesendete Bytes, Timeout), maximal 3 s; die Watchdogs bleiben bei 5 s Heartbeat und 8 s Messdaten. Neue Startbefehle während der ESP32-Wartephase werden verweigert; veraltete Daten werden nicht als aktueller Messwert angezeigt.
- Firmware neu flashen, um auch den ESP32-seitigen Netzwerkwechsel zu tolerieren. Ein echter ESP-IDF-WLAN-Disconnect kann TCP-Sockets trotz Toleranz schließen; keine Garantie für unterbrechungsfreien AP-Wechsel. Tester-Stillstand und unabhängige Schutzabschaltung vor Tests prüfen.

## 2.7.5 – Phasenwerte und Zyklusprotokoll

Ah und Wh werden pro Phase angezeigt; während einer Ruhepause sind die Live-Zähler null. Das letzte Phasenergebnis bleibt nach Abschluss erhalten. Bei neuer Verbindung im Stillstand werden keine kumulierten Hardwarezähler übernommen; manuelle Messungen integrieren nur beobachtete Messwerte und beginnen bei jeder neuen Operation bei null. Keine automatischen CLEAR-Befehle. Das Zyklusprotokoll folgt neuen Zeilen automatisch; auf großen Fenstern ist es höher. Windows x64 und Linux x64/ARM64: [Linux-Anleitung](docs/LINUX.md). Firmware unverändert (2.7.4). Neue Version noch nicht praktisch am Gerät geprüft.

## 2.7.6 – Dynamische Diagrammachsen

Die V/A-Ansicht orientiert die Spannungsachse an den programmierten Lade-/Entladegrenzen und die Stromachse (Betrag) an den Sollströmen. Messwerte außerhalb des Bereichs erweitern die Achsen; die Einzelstromkurve bleibt vorzeichenbehaftet. PDF, PNG und Browseransichten verwenden die neue Skalierung. Sicherheitsgrenzen und Firmware bleiben unverändert.
