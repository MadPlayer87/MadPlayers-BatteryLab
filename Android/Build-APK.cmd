@echo off
setlocal
cd /d "%~dp0"
where gradle >nul 2>nul || (echo Install Gradle 8.9, Android SDK 35 and JDK 17 first. & exit /b 1)
call gradle --no-daemon :app:assembleDebug
if errorlevel 1 exit /b 1
if not exist ..\dist mkdir ..\dist
copy /y app\build\outputs\apk\debug\app-debug.apk ..\dist\BatteryLab-Companion-2.7.8-debug.apk
if errorlevel 1 exit /b 1
certutil -hashfile ..\dist\BatteryLab-Companion-2.7.8-debug.apk SHA256
