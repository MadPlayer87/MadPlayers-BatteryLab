@echo off
setlocal
cd /d "%~dp0Quellcode"
where go >nul 2>nul || (echo Go 1.23 oder neuer installieren: https://go.dev/dl/ & exit /b 1)
set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=0
go build -ldflags="-s -w -H windowsgui" -o "..\MadPlayers_BatteryLab_2.7.17_lokal.exe" .
if errorlevel 1 exit /b 1
echo Lokaler Build fertig. Keine digitale Signatur hinzugefuegt.
