"""Local-only setup for ESP-IDF; writes private build defaults. Never share them."""
from pathlib import Path
from getpass import getpass
from secrets import token_hex
import json
import os
import sys

root = Path(__file__).resolve().parent
local = root / 'sdkconfig.local'
codefile = root / 'ESP32-Verbindungscode.txt'
if local.exists() or codefile.exists() or (root/'sdkconfig').exists():
    sys.exit('Konfiguration existiert bereits. WLAN/Code bei Bedarf ueber idf.py menuconfig aendern; siehe README.')
board = input('Hardware: 0=DevKit, 1=Waveshare [0]: ').strip() or '0'
if board not in ('0','1'):
    sys.exit('Ungueltige Hardware.')
wave = board == '1'
mode = (input('Netzwerk: 0=WLAN, 1=LAN, 2=LAN+WLAN-Fallback [1]: ').strip() or '1') if wave else '0'
if mode not in ('0','1','2'):
    sys.exit('Ungueltiger Netzwerkmodus.')
pin = input('RGB GPIO (38, 48, -1=aus) ['+('38' if wave else '48')+']: ').strip() or ('38' if wave else '48')
if pin not in (('38','-1') if wave else ('38','48','-1')):
    sys.exit('Ungueltiger RGB-Pin.')
order = input('Farbreihenfolge RGB oder GRB ['+('RGB' if wave else 'GRB')+']: ').strip().upper() or ('RGB' if wave else 'GRB')
if order not in ('RGB','GRB'):
    sys.exit('Ungueltige Farbreihenfolge.')
ssid = pw = ''
if mode != '1':
    ssid = input('WLAN-Name (2,4 GHz): ')
    pw = getpass('WLAN-Passwort (WPA2, Eingabe unsichtbar): ')
    if not 1 <= len(ssid.encode('utf-8')) <= 32 or not 8 <= len(pw) <= 63 or any(ord(x)<32 or ord(x)>126 for x in pw) or any(ord(x)<32 for x in ssid):
        sys.exit('SSID: 1-32 Bytes; WPA2-Passwort: 8-63 druckbare ASCII-Zeichen.')
code=token_hex(32)
text='\n'.join('CONFIG_BL_'+k+'='+json.dumps(v,ensure_ascii=False) for k,v in [('WIFI_SSID',ssid),('WIFI_PASSWORD',pw),('PAIR_CODE',code)])+'\n'
text+=f'CONFIG_BL_RGB_GPIO={pin}\nCONFIG_BL_NETWORK_MODE={mode}\n'
for key,enabled in [('BL_WAVESHARE',wave),('BL_RGB_ORDER_RGB',order=='RGB')]:
    text+=f'CONFIG_{key}=y\n' if enabled else f'# CONFIG_{key} is not set\n'
# Exclusive creation; no silent overwrite of an existing device pairing code.
for path,value in [(local,text),(codefile,code+'\n')]:
    fd=os.open(path,os.O_WRONLY|os.O_CREAT|os.O_EXCL,0o600)
    with os.fdopen(fd,'w',encoding='utf-8',newline='\n') as f:f.write(value)
print('Konfiguration lokal gespeichert. Verbindungscode steht in ESP32-Verbindungscode.txt.')
print('Nicht weitergeben: sdkconfig*, Build-Verzeichnis, Flash-BIN und Verbindungscode enthalten Geheimnisse.')
