# Bedienungsanleitung – BatteryLab 2.6

[Startseite](../../README.de.md) · [Flash-Anleitung](FLASH.md) · [English](../en/USER-GUIDE.md)

## 1. Installation und erste Schritte

Windows 10/11 x64, beschreibbarer Ordner, YPSDZ-0550 mit CH340-Treiber für USB. EXE aus Releases herunterladen und Prüfsumme vergleichen. Es gibt keinen Installationszwang. Die EXE ist noch nicht öffentlich signiert; Windows kann deshalb warnen. Bei unerwarteten Warnungen zuerst Herkunft, Prüfsumme und Quellcode prüfen. Keine Sicherheitsfunktionen global deaktivieren.

Starte zunächst **Zyklus-Demo**, ohne eine Zelle oder einen Tester anzuschließen. Die Demo nutzt synthetische Messwerte und kleinere simulierte Ströme; sie ist kein echter Kapazitätstest. Sprache oben rechts auswählen, Dark / Light umschalten.

![Hauptfenster mit nummerierten Bereichen](../images/main-de.png)

*Quellcodebasierte Illustration, keine aktuelle Windows-Aufnahme. Zahlen sind Beispiele.*

| Markierung | Funktion |
|---|---|
| 1 | Verbindungstyp, Gerät, Suchen, Code, Verbinden |
| 2 | Zyklusparameter und Steuerung |
| 3 | Live-Werte, Phase und Endzeit |
| 4 | Phasenauswahl, Diagramme und Tooltips |
| 5 | Exporte, Zellprofil und PDF-Bericht |
| 6 | Design, Web-Interface, Firmware und Sprache |

## 2. Direkt über USB verbinden

1. Tester stoppen, geeignete Hardware und Verkabelung prüfen. Originalsoftware schließen.
2. YPSDZ über USB mit PC verbinden. Im Geräte-Manager den neu erschienenen `USB-SERIAL CH340 (COMx)` ermitteln.
3. **USB / COM** wählen, **Suchen**, den passenden COM-Port auswählen und **Verbinden** drücken.
4. Spannung und Strom mit dem Gerätedisplay vergleichen. Vor jedem Test muss der Stillstand sicher bestätigt sein.

Verbindung: 9600 Baud, 8 Datenbits, gerade Parität, 1 Stoppbit. Nicht gleichzeitig mit Originalsoftware auf den Port zugreifen.

## 3. ESP32-Netzwerkbetrieb

![Verbindungsmenü](../images/connect-de.png)

*Illustration mit fiktivem Gerätenamen; kein echter Verbindungscode.*

- Firmware nach [Flash-Anleitung](FLASH.md) installieren. ESP32 und PC in dasselbe lokale IPv4-Broadcastnetz bringen.
- **ESP32-S3 · automatisch** wählen. Gerät wird gesucht; bei Bedarf **Suchen** klicken. `READY` = bereit, `USB WAIT` = Tester fehlt/nicht betriebsbereit, `BUSY` = Sitzung aktiv. Code des eigenen ESP32 eingeben, sofern nicht bereits gespeichert. **Verbinden**.
- UDP 5001 zur Erkennung, TCP 5000 für die Steuerung. Andere VLANs, AP-Isolation und Firewall-Regeln können die Suche verhindern. Keine Portweiterleitungen ins Internet.
- Ältere manuelle TCP-Modi: Monitor ist read-only hinsichtlich Teststarts; Watchdog ist für kompatible ältere Bridge-Protokolle. Für die native Firmware den automatischen Modus nutzen. Nur ein direkter Steuerclient je Bridge.

## 4. Zellprofil und Prüfeinstellungen

**Zellprofil** (links unten) öffnen. Hersteller/Modell oder eigene Vorlage wählen, Nennkapazität und -spannung prüfen, Zell-ID und Notizen (z. B. Temperatur) eintragen. Optionale gemessene Neuzellreferenz kann manuell oder aus dem Archiv übernommen werden. **Profil speichern / übernehmen**.

![Zellprofildialog](../images/cell-de.png)

Die Auswahl verändert keine Prüfgrenzen. Nennenergie = Nenn-Ah × Nennspannung. Entladekapazität/Nennkapazität × 100 % ist ein Kapazitätsverhältnis, kein vollständiger SOH. Gleiche Prüfbedingungen sind für Vergleiche wesentlich.

| Feld | Programmvorgabe | Bedeutung |
|---|---:|---|
| Ladestrom | 50,0 A | CC-Ladestrom |
| Ladeschluss | 3,650 V | CV-Zielspannung |
| Endstrom | 5,0 A | Ladeabschaltstrom |
| Entladestrom | 50,0 A | CC-Entladestrom |
| Entladeschluss | 2,500 V | Untere Abschaltspannung |
| Ruhepause | 5 min | Zwischen den Phasen |
| Entladezyklen | 1 | 1–20 |
| Max. Phase | 48 h | Zeitlimit |

**Diese Vorgaben sind keine Empfehlung für jede Zelle.** Datenblatt, Temperatur, Zustand, Leitungen, Steckverbinder und unabhängige Schutzschaltung bestimmen die zulässigen Werte. Für den ersten realen Test kleine Ströme verwenden. Ziffern und Dezimalkomma eingeben oder Dropdown-Wert wählen; Spannung und Strom müssen den Modellgrenzen und der Protokollauflösung entsprechen.

## 5. Test starten und überwachen

- **Nur laden:** CC/CV bis zur eingestellten Spannung und dem Endstrom.
- **Nur entladen:** CC bis zur Entladeschlussspannung.
- **Zyklus starten:** initiales Laden → Pause → Entladen → Pause → Wiederaufladen; bei mehreren Zyklen weitere Entlade-/Ladepaare.
- **STOPP:** Abbruch anfordern und am Gerät den tatsächlichen Stillstand prüfen. Bei Verbindungsverlust unabhängige Schutzabschaltung benutzen. Kein automatischer Wiederanlauf.
- **CLEAR:** nur im bestätigten Stillstand. Archiviert die bisherige Messung, sendet Geräte-Clear und wartet auf zurückgesetzte Zähler. Ergebnisse werden bei normalem Abschluss oder STOPP nicht automatisch gelöscht. Neuer Test beginnt eine neue Messreihe.

Oberhalb des Graphen werden Spannung, Strom, Leistung, Phasen-Ah/Wh und geschätzte Endzeit angezeigt. Die Endzeit ist eine unverbindliche Schätzung der aktiven Phase; bei unbekanntem Anfangsladezustand und CV-Phase kann sie deutlich abweichen. Abschaltgrenzen bleiben unabhängig davon wirksam.

## 6. Diagramme und Auswertung

![Tatsächlicher historischer Diagramm-Screenshot](../images/chart-real.png)

*BatteryLab 1.4, Demo; Ausschnitt aus einem echten Windows-Screenshot.*

**Gesamtübersicht** oder einzelne Lade-/Entladephasen per Dropdown/Pfeilen wählen. Grüne Kurve = Volt (links); rote Kurve = Strombetrag (rechts). Hintergrund kennzeichnet Phasen. **4 Einzelgrafen** schaltet auf Spannung, vorzeichenbehafteten Strom, Ah und Wh um. Mit der Maus über die Kurve fahren, um den nächstliegenden aufgezeichneten Messpunkt zu sehen. Keine interpolierten Ersatzmesswerte.

Das Zyklusprotokoll enthält Startspannung vor Last und letzten gültigen Aktivwert als Endspannung, nicht die spätere Spannungserholung. Nur abgeschlossene Entladephasen eignen sich für Nennkapazitätsvergleiche.

## 7. Speichern, Export und Archiv

Beim Start und beim Speichern wird neben der EXE der Ordner `MadPlayers Battery Lab Logs/JJJJ/MM/TT` angelegt. **Messordner öffnen** öffnet den heutigen Tagesordner. Der EXE-Ordner muss beschreibbar sein. Ein laufender Zyklus behält auch über Mitternacht seinen Startordner; neue Exporte erhalten das aktuelle Datum. Die Historie durchsucht alle Tagesordner sowie alte primäre Berichte neben der EXE. Alte Dateien werden nicht verschoben. CSV exportieren/öffnen, PNG exportieren (ausgewählte Diagrammseite), PDF-Bericht (inklusive Kurven, Phasenwerte und Zellprofil). Zellprofil → **Zellenhistorie CSV** sammelt archivierte Prüfdaten. **Archiv-PDF öffnen** dient dem Zugriff auf bestehende Berichte. Beispiel: [PDF aus Version 1.7](../examples/Example-report-v1.7.pdf) (Simulation).

Einstellungen und verschlüsselte Zugangsdaten verbleiben in `%APPDATA%\MadPlayer BatteryLab`. Alte Messungen aus dessen Unterordner `Messungen` werden nicht automatisch verschoben. Vor Updates Messdateien sichern. Private Zell-IDs und Protokolle nicht ungeprüft veröffentlichen.

## 8. Web-Interface

![Web-Interface Einstellungen](../images/web-de.png)

1. **Web-Interface** öffnen, individuellen Benutzernamen und starkes Passwort festlegen.
2. Standardmäßig nur Anzeige verwenden. Fernsteuerung nur im vertrauenswürdigen LAN/VPN erlauben und **Speichern und starten**.
3. Angezeigte Adresse im Browser öffnen (typisch HTTP, Port 8765), anmelden. Keine Router-Portfreigabe. HTTP ist unverschlüsselt; VPN schützt nur den getunnelten Abschnitt.
4. Für einen Web-Start vorher lokal am PC die Parameter prüfen und genau den gewünschten Modus für 15 Minuten einmalig freigeben. STOPP/CLEAR bei aktivierter Fernsteuerung ohne Startfreigabe möglich, CLEAR nur bei Stillstand. Windows bleibt der Zykluscontroller; das Schließen des Browsers beendet den Test nicht.
5. Bei Nichtbenutzung **Web-Interface stoppen**. Zugangsdaten werden per Windows DPAPI gespeichert. Kein privates Passwort oder Verbindungscode in Screenshots/Issues teilen.

## 9. Sicherheit und Fehler

Die PC- und ESP32-Software ersetzt keine unabhängige Hardware-Schutzabschaltung. STOPP kann bei USB- oder Stromausfall unerreichbar sein. Nicht unbeaufsichtigt betreiben. Bei Fehlern zuerst den Tester sicher in Stillstand bringen. Siehe [Fehlerbehebung](FEHLERBEHEBUNG.md) und [Security](../../SECURITY.md).

## Freiwillige Unterstützung (ab 2.6.1)
Über **Projekt unterstützen** in der Kopfzeile oder den Link im Web-Interface bzw. PDF-Bericht öffnest du freiwillig die [Unterstützungsseite](https://buymeacoffee.com/madplayer). Alle Funktionen bleiben kostenlos. Die Abbildungen zeigen weiterhin Version 2.6.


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

## 2.6.8 – Kompakte RGB-Legende und Freigabe

Die animierte Kopfzeilenlegende trägt jetzt die Bezeichnung ESP-RGB-LED. Die Freigabe zeigt nur die Sollwerte der gewählten Betriebsart; beim Zyklus zusätzlich die Reihenfolge Laden, Entladen und Wiederaufladen sowie ggf. die Ruhepause. Das Phasenlimit bleibt als Sicherheitsgrenze aktiv. CLEAR-Abfrage, Steuerung und Firmware sind unverändert. Kein erneutes Flashen gegenüber 2.6.7 nötig.


## 2.6.9 – Vorzeitiges Ladeende

Stoppt der YPSDZ in den ersten fünf Minuten der ersten Zyklus-Ladephase ohne bestätigten Endstrom, kann eine aktuelle Spannung nahe dem Ladeschluss (bis 20 mV darunter, beobachtete Spitzenspannung höchstens 20 mV darüber) zur manuellen Entscheidung führen. Auch wenn der volle Sollstrom bereits erreicht wurde, ist diese Rückfrage möglich. Nach STOPP und zwei frischen Stillstandsmeldungen wird lokal „Zyklus fortsetzen“ oder „Zyklus abbrechen“ angeboten. Kein automatischer Start während der Abfrage. Fortsetzen führt in die eingestellte Ruhepause und danach zur Entladung. Das Protokoll kennzeichnet die erste Phase als „Frühende bestätigt“, nicht als regulär abgeschlossene Vorladung. Die Spannung allein beweist keine volle Zelle. Unplausible Daten, Reststrom, falscher Modus, fehlende Kommunikation oder größere Spannungsüberschreitungen führen weiterhin zum Abbruch. Firmware unverändert.
