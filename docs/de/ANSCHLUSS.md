# ESP32-S3 – Anschlussübersicht

```mermaid
flowchart LR
    Cell["Cell / Einzelzelle"] ---|"Rated measurement leads / Messleitungen"| Tester["YPSDZ-0550"]
    Tester <-->|"USB data · CH340"| Host["ESP32-S3 native USB OTG HOST"]
    Host <-->|"2.4 GHz Wi-Fi"| LAN["Trusted LAN"]
    W["Waveshare ESP32-S3 PoE"] <-->|"RJ45 · Ethernet / PoE"| LAN
    Tester <-->|"Alternative USB host connection"| W
    LAN <-->|"TCP 5000 · UDP 5001"| PC["Windows PC · BatteryLab"]
    PC <-->|"HTTP 8765 · optional"| Browser["Browser · LAN / VPN"]
```

Die beiden ESP32-Varianten sind Alternativen, nicht gleichzeitig anschließen. Für direkte USB-Nutzung den Tester stattdessen mit dem Windows-PC verbinden. Das Diagramm zeigt die Signalwege, keinen elektrischen Schaltplan.

- DevKit: nativen USB-OTG-Port verwenden, nicht den USB-UART-Programmierport. Geeignete 5-V-VBUS-Versorgung nach Board-Dokumentation.
- Waveshare: vor PC-Anschluss den OTG-Jumper gemäß Herstelleranleitung entfernen. Tester vorher stoppen und trennen; nach dem Flashen den PC abziehen und die Host-Konfiguration nach Herstelleranleitung wiederherstellen.
- Keine Rückspeisung zwischen Stromquellen. Keine gleichzeitige PC-/Tester-Verbindung am Host-Port.
- RGB: gelb dauerhaft = Sync; rot 1 Hz = USB/Fehler; grün dauerhaft = bereit; grün 2 Hz = authentifizierter Client.
- Webserver läuft auf dem Windows-PC, nicht auf dem ESP32. Keine öffentliche Portfreigabe. Unabhängiger Hardwareschutz erforderlich.

[Waveshare documentation](https://docs.waveshare.com/ESP32-S3-POE-ETH-8DI-8DO/Instructions-For-Use)

## DevKit mit zwei USB-Anschlüssen

![USB-Anschlussillustration](../images/esp32-s3-dual-usb-de.png)

**USB-C COM/UART:** PC zum Flashen. **USB-OTG:** Host zum YPSDZ. Die physische Position kann je Board abweichen; Beschriftung prüfen. LAN/PoE nur mit geeigneter Hardware. Webserver auf Windows, nicht ESP32. Die Grafik ist eine Funktionsillustration, kein Schaltplan.
