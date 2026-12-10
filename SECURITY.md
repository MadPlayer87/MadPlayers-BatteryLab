# Security / Sicherheit

Supported version: 2.7.4. No promise of long-term security maintenance.

Report suspected vulnerabilities privately through GitHub's **Report a vulnerability** mechanism if enabled, or contact the maintainer via a private channel. Never post Wi-Fi passwords, pairing codes, firmware binaries generated with private credentials, DPAPI files, network logs with identifiers or private keys in issues.

- USB / network control affects physical hardware. Use independent overvoltage, undervoltage, overcurrent and thermal protection and a physical stop mechanism. Never test unattended; use appropriate cell limits and leads.
- Remote discovery: UDP 5001 (unauthenticated discovery), TCP 5000 (HMAC pairing for native bridge). Payload is not TLS-encrypted. Legacy TCP modes are less protected. Use trusted LAN/VPN only.
- Optional web interface uses HTTP, port 8765, with credentials and locally authorised single-use starts (15 minutes). Do not expose it directly to the Internet. Allow only trusted private networks; use a suitable VPN for remote access.
- Watchdog requests STOPP on communication failure; USB or power loss can prevent STOPP from reaching the tester. A green LED is not a safety confirmation. No automatic restart after failure.
- Release EXE is unsigned. SHA-256 checksums detect accidental modification only when obtained through a trusted channel. Do not disable Defender/SmartScreen globally.

Deutsch: Sicherheitsprobleme bitte vertraulich melden. Keine Zugangsdaten, privaten Messprotokolle oder personalisierten Firmware-Dateien veröffentlichen. Das Web-Interface nicht per Router-Portfreigabe ins Internet stellen.

## Android companion (2.7.7)

Separate read-only HTTPS listener on TCP 8766, disabled by default. Full SHA-256 certificate pin copied from the local PC settings; private IPv4 only in Android; strong session-only password. No commands or ESP32 session. Keep the port in a trusted LAN/VPN, never forward to the public Internet. Keep `Companion-identity.pem` private and never publish passwords. The phone display is not a hardware safety device.
