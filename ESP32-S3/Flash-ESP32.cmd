@echo off
setlocal
cd /d "%~dp0"
if not defined IDF_PATH (echo ESP-IDF 5.5.x Command Prompt oeffnen. & exit /b 1)
if not exist build\batterylab_bridge.bin (echo Zuerst Build-ESP32.cmd ausfuehren. & exit /b 1)
echo Batterietester vom USB-OTG trennen. ESP32 ueber UART-Programmierport anschliessen.
set /p BLPORT=ESP32-Programmieranschluss (z.B. COM7): 
if not defined BLPORT exit /b 1
python -c "import re,sys;sys.exit(0 if re.fullmatch(r'COM[1-9][0-9]{0,3}',sys.argv[1],re.I) else 1)" "%BLPORT%"
if errorlevel 1 (echo Ungueltiger COM-Port. & exit /b 1)
idf.py -p "%BLPORT%" flash monitor
