# Build from source / Aus Quellcode erstellen

## Windows (DE / EN)

Install Go 1.23 or newer from https://go.dev/dl/. Run `Build-Windows.cmd` from the repository root. It builds a portable, unsigned Windows x64 EXE without a browser runtime.

Go 1.23 oder neuer installieren und `Build-Windows.cmd` starten. Die erzeugte lokale EXE ist unsigniert.

Equivalent in PowerShell:

```powershell
cd Quellcode
$env:GOOS='windows'
$env:GOARCH='amd64'
$env:CGO_ENABLED='0'
go build -ldflags='-s -w -H windowsgui' -o ..\MadPlayers_BatteryLab_2.6.1_local.exe .
```

The committed `.syso` provides Windows icon/version resources. Rebuild branding only when changing it (see `Quellcode/branding/build_resources.py`). For firmware changes keep `ESP32-S3` and `Quellcode/esp32firmware` identical before building Windows; the latter is embedded in the EXE.

## Tests

Run Go tests on the host without forcing GOOS to Windows. From repository root on Linux:

```sh
(cd Quellcode && go test -race ./...)
(cd Remote && python3 -m unittest -v test_bridge)
for test in ESP32-S3/tests/*_test.cpp; do
  g++ -std=c++17 "$test" -o /tmp/bl-test && /tmp/bl-test || exit 1
done
```

The workflow creates an unsigned artifact, not an automatic public release. The native firmware needs ESP-IDF 5.5.x and the components listed in its manifest. See [English flash guide](en/FLASH.md) or [deutsche Flash-Anleitung](de/FLASH.md). Never commit customised sdkconfig files or built firmware because credentials are compiled in.
