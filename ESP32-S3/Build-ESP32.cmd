@echo off
setlocal
cd /d "%~dp0"
if not defined IDF_PATH (echo Bitte zuerst ESP-IDF 5.5.x Command Prompt oeffnen. & exit /b 1)
if not exist sdkconfig (
  if not exist sdkconfig.local (
    python Konfigurieren.py
    if errorlevel 1 exit /b 1
  )
  idf.py -D "SDKCONFIG_DEFAULTS=sdkconfig.defaults;sdkconfig.local" set-target esp32s3
  if errorlevel 1 exit /b 1
)
idf.py -D "SDKCONFIG_DEFAULTS=sdkconfig.defaults;sdkconfig.local" build
if errorlevel 1 exit /b 1
echo Build erfolgreich. Flash mit Flash-ESP32.cmd ausfuehren.
echo Firmware und sdkconfig nicht teilen: sie enthalten WLAN-Geheimnisse und Verbindungscode.
