# Fehlerbehebung

[Startseite](../../README.de.md) · [English](../en/TROUBLESHOOTING.md)

| Fehler | Vorgehen |
|---|---|
| SmartScreen warnt | EXE ist unsigniert. Herkunft und SHA-256 prüfen, bei Zweifel aus Quellcode bauen. Keine globale Abschaltung. |
| USB-Port fehlt/besetzt | Datenkabel, CH340-Treiber, Geräte-Manager und Originalsoftware prüfen. Keine zwei Clients. |
| ESP-IDF Python fehlt / `No module named click` | ESP-IDF CMD öffnen, `idf.py --version`. Bei defekter Installation im richtigen IDF-Ordner `install.bat esp32s3`, dann `export.bat` ausführen. IDF-Tools-Pfad passend zur Installation setzen. |
| `Could not open COM1` | Neu erschienenen ESP32-Programmierport im Geräte-Manager ermitteln. Andere Terminals schließen. BOOT gedrückt halten, RESET kurz drücken, BOOT loslassen (je nach Board). Bei Waveshare OTG-Jumper vor PC-Anschluss entfernen. |
| Firmware-Assistent scheitert | Letzte Logzeilen sichern, Zugangsdaten und Pfade anonymisieren. Build- und Flashfehler unterscheiden. Nicht bei laufendem Test flashen. |
| ESP32 nicht gefunden | DHCP, IPv4-Broadcastnetz, Firewall UDP 5001/TCP 5000, AP-Isolation/VLAN, LAN/WLAN-Modus prüfen. Kein öffentlicher Port. |
| USB WAIT | Tester einschalten, Datenkabel und korrekte Host-VBUS/Jumper prüfen. Rotes Blinken ist erwartbar, solange keine gültigen Frames. |
| LED rot/grün vertauscht | Waveshare GPIO38 RGB, DevKit tatsächlichen GPIO und GRB prüfen; neu flashen. |
| Code ungültig | Den Code des tatsächlich geflashten Geräts verwenden. Bei neuem Flash neuen Code nutzen. Nicht öffentlich posten. |
| CLEAR wartet | Nur bei bestätigtem Stillstand; `*_CLEAR_Diagnose.txt` aus Messordner prüfen, keine Befehle ausprobieren, solange Strom fließt. |
| Keine Endzeit / falsche Schätzung | Zellprofil und Messdaten prüfen. Anfangs-SOC unbekannt; ETA nicht als Abschaltkriterium verwenden. |
| Kein Export | Schreibrechte im EXE-Ordner prüfen. Messdaten sichern. |
| Web-Start nicht möglich | Fernsteuerung und lokale einmalige Startfreigabe prüfen (15 Minuten), Parameter lokal kontrollieren. |

Bei laufendem Strom zuerst unabhängig vom PC sicheren Stillstand herstellen. Hardwareprobleme nicht allein über die Software beheben. Für Fehlerberichte Version, Hardware, Verbindungsart und anonymisierte letzte Logzeilen angeben.

## Strom trotz inaktivem Gerät / Phasenende

Seit 2.6.2 wird eine kurzzeitige Reststrommeldung am plausiblen Endpunkt bis zu fünf Sekunden überprüft. STOPP wird bei Bedarf sofort gesendet; erst zwei aufeinanderfolgende inaktive Messrahmen mit höchstens 0,05 A bestätigen das Ende. Bei unerwartetem, zu hohem oder anhaltendem Strom wird abgebrochen. Bei erneutem Fehler die letzten 20–30 Zeilen der Zyklus-CSV mit RAW-Spalte für die Diagnose sichern. Erste Prüfung mit niedrigem Strom und unter Aufsicht.

## Nach Programmende keine erneute ESP32-Verbindung (ab 2.6.3)

Windows-EXE aktualisieren **und** ESP32 mit dem Firmware-Assistenten neu flashen. BUSY bedeutet bestehende TCP-Sitzung, die bei fehlendem Heartbeat nach mehr als 5 s beendet werden soll. RECOVERING bedeutet USB vorhanden, aber noch keine sichere Stillstandsfreigabe. USB-WAIT bedeutet fehlende/fehlerhafte USB-Verbindung. Nach STOPP versucht die Firmware die Synchronisierung erneut und bei fehlender Freigabe nach 12 s ein Schließen/Öffnen des CH340-Treibers. READY erst bei zwei frischen Stillstandsmeldungen. Erneut verbinden, sobald READY erscheint. Kein automatischer Testneustart. Bei anhaltendem USB-WAIT/RECOVERING Tester vor Ort prüfen und UART-Log sichern; ein blockierter Treiber kann weiterhin manuelles Eingreifen erfordern.

## Netzwerksuche und manuelle ESP32-Verbindung (2.6.6)

- **ESP32-S3 · automatisch** startet eine Hintergrundsuche über die aktiven IPv4-Netzwerkadapter. Die zuletzt erfolgreich authentifizierte IP wird zusätzlich direkt per UDP abgefragt.
- Wenn keine UDP-Antwort kommt, bleibt das zuletzt verbundene Gerät als `UNVERIFIED` (nicht bestätigt) auswählbar. **Verbinden** versucht dann einmalig den authentifizierten TCP-Zugriff. Kein automatischer Teststart oder Sitzungsübernahme.
- **ESP32-S3 · IP manuell** wählen, die aktuelle IPv4-Adresse (Port 5000 optional) und den zum Gerät gehörenden 64-stelligen Verbindungscode eingeben. Dieser Modus nutzt denselben HMAC-Watchdog-Handshake wie die automatische Verbindung. Der alte TCP-Monitor ist kein Ersatz dafür.
- Nach erfolgreicher Verbindung werden Name/IP im Benutzerprofil gespeichert; der Code nur nach Zustimmung über Windows DPAPI. Ein neues Windows-Tablet hat einen eigenen Schlüsselspeicher. Den Code vom ursprünglichen Flash-PC übernehmen, nicht öffentlich teilen.
- **Netzwerkdiagnose** links unten: Quell-IPs, Broadcast-Ziele, Sendeversuche und Antworten pro Adapter. Das Ergebnis wird zusätzlich als `MadPlayers Battery Lab Logs\YYYY\MM\DD\<Zeitstempel>_Netzwerkdiagnose.txt` gespeichert. `TX` ist kein Zustellnachweis; `RX` zählt eindeutige Geräteantworten je Adapter. Die Diagnose öffnet keine TCP-Steuersitzung. Adressen und Rechnerdaten vor Weitergabe anonymisieren.
- Bei fehlender UDP-Statusantwort, aber aktiver TCP-Verbindung, zeigt die Kopfzeile den fehlenden UDP-Status gesondert an. Keine Sicherheitsfreigabe aus der UDP-Diagnose.
- Wenn auch die direkte Verbindung scheitert: privates, vertrauenswürdiges Netzwerkprofil, Firewall-App-Freigabe für diese EXE, korrekte IP, VLAN-Routing und WLAN-Isolation prüfen. Port 5000/TCP muss erreichbar sein; UDP 5001 dient der Suche und Diagnose. Keine öffentliche Portfreigabe. Andere BatteryLab-Sitzung vorher beenden und Stillstand prüfen.

Die eingebettete Firmware ist identisch zu 2.6.5. Wer diese bereits installiert hat, braucht für 2.6.6 nicht neu zu flashen.


**2.7.4 – Neustart-Wiedererkennung:** Nach manuellem ESP32-Neustart sucht Windows bis zu 60 Sekunden nach dem gleichen Gerätenamen, auch bei geänderter DHCP-IP. Der alte Eintrag wird als unbestätigt gekennzeichnet. Verbinden bleibt während der Suche gesperrt; keine automatische Messungswiederaufnahme. Firmware meldet READY nur bei offenem TCP-Listener, schließt USB und Server vor manuellem Neustart und protokolliert Bindefehler. Firmware neu flashen; vollständiger ESP-IDF-Build und Hardwaretest noch ausstehend.
