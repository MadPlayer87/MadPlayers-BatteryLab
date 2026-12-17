# Code signing policy / Codesignatur-Richtlinie

## Status / Stand

SignPath integration is prepared, not proof of acceptance or a signed release. Only an artifact with a valid Authenticode signature and the matching release verification file is a signed Windows release. Historical unsigned releases remain unsigned. After acceptance and activation, signing is required for subsequent public Windows releases.

Nach Zulassung und Aktivierung werden neue Windows-Releases nur mit verifizierter Authenticode-Signatur veröffentlicht. Frühere unsignierte Dateien bleiben unverändert.

For approved releases actually signed under the program: Free code signing provided by [SignPath.io](https://signpath.io/), certificate by [SignPath Foundation](https://signpath.org/).

## Roles / Rollen

- Maintainer and proposed committer, reviewer and release approver: [MadPlayer87](https://github.com/MadPlayer87). Confirm the assignment with SignPath; all project members with these roles must use MFA on both services. External contributions require maintainer review. Each release signing request requires explicit approval in SignPath.
- GitHub-hosted CI builds from public source; the SignPath connector verifies artifact origin. Only this project's own Windows EXE is submitted. The signing key remains with the signing service.
- The signed EXE is verified on a Windows runner before publication. SHA-256 checksums are generated for the final released bytes. Android's permanent signing key and release process remain separate.

## Privacy and operation / Datenschutz und Betrieb

BatteryLab accesses GitHub for automatic release checks while the application is open and for explicitly requested update downloads. The GitHub service receives the normal connection metadata for such requests; see [GitHub privacy statement](https://docs.github.com/en/site-policy/privacy-policies/github-general-privacy-statement). The application communicates with the configured battery tester/ESP32 and, if enabled, locally authorized companion or web clients. Firmware installation can download required tooling. Measurement records are stored locally; avoid publishing logs with private identifiers. External documentation, donation and download links are optional. See [SECURITY.md](../SECURITY.md) for network and credential safeguards. This policy describes intended behavior; it is not an independent privacy audit.

Portable Windows removal: end the test, verify idle, disconnect the tester and close BatteryLab. Delete the executable and its backup copies. Preserve any desired logs and settings before removing the corresponding BatteryLab folders. No global weakening of Windows security is required.

## Verification

```powershell
Get-AuthenticodeSignature -FilePath .\MadPlayers_BatteryLab_2.7.22.exe | Format-List Status,StatusMessage,SignerCertificate,TimeStamperCertificate
```

Replace the filename with the signed release actually downloaded. `Valid` and the expected SignPath Foundation signer are required for an approved signed Windows release; the example version itself is not promised to be signed. A hash alone is not a publisher signature. SmartScreen reputation is separate.
