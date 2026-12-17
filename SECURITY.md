# Security / Sicherheit

Supported release: 2.7.18 (when published). No promise of long-term security maintenance.

Report suspected vulnerabilities privately through GitHub's **Report a vulnerability** mechanism if enabled, or contact the maintainer via a private channel. Never post Wi-Fi passwords, pairing codes, firmware binaries generated with private credentials, DPAPI files, network logs with identifiers or private keys in issues.

- USB / network control affects physical hardware. Use independent overvoltage, undervoltage, overcurrent and thermal protection and a physical stop mechanism. Never test unattended; use appropriate cell limits and leads.
- Remote discovery: UDP 5001 (unauthenticated discovery), TCP 5000 (HMAC pairing for native bridge). Payload is not TLS-encrypted. Legacy TCP modes are less protected. Use trusted LAN/VPN only.
- Optional web interface uses HTTP, port 8765, with credentials and locally authorised single-use starts (15 minutes). Do not expose it directly to the Internet. Allow only trusted private networks; use a suitable VPN for remote access.
- Watchdog requests STOPP on communication failure; USB or power loss can prevent STOPP from reaching the tester. A green LED is not a safety confirmation. No automatic restart after failure.
- Older release EXEs are unsigned. See the [code signing policy](docs/CODE-SIGNING.md) and actual release signature. SHA-256 checksums detect accidental modification only when obtained through a trusted channel. Do not disable Defender/SmartScreen globally.

Deutsch: Sicherheitsprobleme bitte vertraulich melden. Keine Zugangsdaten, privaten Messprotokolle oder personalisierten Firmware-Dateien veröffentlichen. Das Web-Interface nicht per Router-Portfreigabe ins Internet stellen.

## Android companion (2.7.18)

Separate HTTPS listener on TCP 8766, disabled by default. Full SHA-256 certificate pin copied from the local PC settings. Private IPv4 only; custom username and strong password (12–128 UTF-8 bytes). Local explicit opt-in grants control until revoked (including tester reconnects); Windows restores the explicit grant only with remembered credentials and autostart. Controller checks still apply to every start/CLEAR/skip. Connection epochs invalidate stale commands. The app can request PC-side device discovery, listed USB/COM ports and private IPv4 TCP port 5000. ESP32 requires HMAC pairing using a code configured locally on the PC. The companion rejects pairing codes submitted by clients; device discovery is only a hint, authentication is required. Windows uses DPAPI-stored codes; Linux retains the last code in memory. Legacy unauthenticated TCP modes allow only monitoring and STOP via companion. Device names and firmware diagnostics are UDP reports, not authentication. Disconnect requires no running test or pending CLEAR; stop and verify idle first. Firmware maintenance blocks remote connection. Single-use command capabilities prevent replay; a lost response must be verified before sending another command. The phone cannot flash firmware, override an unusual early stop. No automatic test restart. Password storage is optional and protected by DPAPI (Windows) or Android Keystore (Android); Linux retains credentials only in process memory. Keep the port in a trusted LAN/VPN; never forward to the public Internet. Keep `Companion-identity.pem` private and never publish passwords. Phone STOP is not an emergency stop; inspect the device and use independent hardware protection.

Official Android releases use a persistent maintainer signing key. Never commit or distribute the private keystore or password. Retain an offline backup; rotating or losing the key breaks in-place updates.

## Release updater

The updater accesses the fixed public GitHub repository over HTTPS, accepts only newer stable versions and expected asset names, limits redirects to GitHub release hosts, checks byte count and SHA-256 before launch/install. The Windows checksum is not an independent signature; releases must be trusted. The existing updater checks hashes, not Authenticode publisher identity. Android also checks package ID, increasing version code and the installed APK signing certificate; Android verifies the signature on installation. No silent installation or test restart.
