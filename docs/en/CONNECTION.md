# ESP32-S3 – connection overview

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

The two ESP32 variants are alternatives; do not connect both simultaneously. For direct USB operation connect the tester to Windows instead. This is a functional diagram, not an electrical schematic.

- DevKit: use native USB OTG, not the USB-UART programming port. Provide appropriate 5 V VBUS according to board documentation.
- Waveshare: remove the OTG jumper before connecting a PC as instructed by the manufacturer. Stop and disconnect the tester first; unplug the PC after flashing and restore host configuration.
- Avoid backfeeding or simultaneous PC/tester connection at the host port.
- RGB: steady yellow = sync; red 1 Hz = USB/fault; steady green = ready; green 2 Hz = authenticated client.
- The web server runs on Windows, not the ESP32. Do not expose it to the public Internet. Independent hardware protection is required.

[Waveshare documentation](https://docs.waveshare.com/ESP32-S3-POE-ETH-8DI-8DO/Instructions-For-Use)

## Dual-USB DevKit

![Dual USB illustration (German labels)](../images/esp32-s3-dual-usb-de.png)

**USB-C COM/UART:** PC for flashing. **USB OTG:** host for YPSDZ. Check board labels; positions vary. LAN/PoE requires suitable hardware. Web server runs on Windows. Functional illustration, not a circuit diagram.
