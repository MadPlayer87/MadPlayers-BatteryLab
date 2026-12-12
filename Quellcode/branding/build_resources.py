"""Generate multi-resolution Windows icon and AMD64 COFF resource object. Python + Pillow."""
from pathlib import Path
import re
from struct import pack, unpack_from, pack_into
from PIL import Image
P=Path(__file__).resolve().parent
appver=re.search(r'^const appVersion = "([0-9]+\.[0-9]+\.[0-9]+)"$', (P.parent/'support.go').read_text(), re.M).group(1)
major,minor,patch=map(int,appver.split('.'))
sizes=(16,24,32,48,64,128,256)
icon=Image.open(P/'icon.png').convert('RGBA')
# 32-bit DIBs with a DWORD-aligned 1-bit AND transparency mask.
entries={}; grp=bytearray(pack('<HHH',0,1,len(sizes))); icohead=bytearray(pack('<HHH',0,1,len(sizes))); offset=6+16*len(sizes)
for i,n in enumerate(sizes,1):
    im=icon.resize((n,n),Image.Resampling.LANCZOS); raw=im.tobytes('raw','BGRA',0,-1)
    stride=((n+31)//32)*4; mask=bytearray(stride*n); alpha=im.getchannel('A')
    for y in range(n):
        for x in range(n):
            if alpha.getpixel((x,n-1-y))==0: mask[y*stride+x//8] |= 0x80>>(x%8)
    dib=pack('<IiiHHIIiiII',40,n,2*n,1,32,0,len(raw),0,0,0,0)+raw+mask
    entries[i]=dib; w=n%256
    grp+=pack('<BBBBHHIH',w,w,0,0,1,32,len(dib),i)
    icohead+=pack('<BBBBHHII',w,w,0,0,1,32,len(dib),offset); offset+=len(dib)
(P/'BatteryLab.ico').write_bytes(icohead+b''.join(entries.values()))
def align(b): return b+b'\0'*(-len(b)%4)
def block(key,value=b'',children=b'',text=False):
    head=align(pack('<HHH',0,len(value)//2 if text else len(value),int(text))+(key+'\0').encode('utf-16le'))
    b=align(head+value)+children
    return pack('<H',len(b))+b[2:]
def string(k,v): return align(block(k,(v+'\0').encode('utf-16le'),text=True))
strings={'CompanyName':'MadPlayer','FileDescription':'MadPlayer’s BatteryLab – Battery Tester Suite','FileVersion':appver+'.0','InternalName':'BatteryLab','OriginalFilename':f'MadPlayers_BatteryLab_{appver}.exe','ProductName':'MadPlayer’s BatteryLab','ProductVersion':appver,'LegalCopyright':'MadPlayer’s BatteryLab'}
sv=block('StringFileInfo',children=block('040704B0',children=b''.join(string(k,v) for k,v in strings.items()),text=True),text=True)
var=block('VarFileInfo',children=block('Translation',pack('<HH',0x407,1200)),text=True)
fixed=pack('<13I',0xFEEF04BD,0x10000,(major<<16)|minor,patch<<16,(major<<16)|minor,patch<<16,0x3f,0,0x40004,1,0,0,0)
version=block('VS_VERSION_INFO',fixed,align(sv)+align(var))
manifest='''<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<assembly xmlns="urn:schemas-microsoft-com:asm.v1" manifestVersion="1.0"><assemblyIdentity type="win32" name="MadPlayer.BatteryLab" version="APP_VERSION.0" processorArchitecture="amd64"/><description>MadPlayer’s BatteryLab</description><trustInfo xmlns="urn:schemas-microsoft-com:asm.v3"><security><requestedPrivileges><requestedExecutionLevel level="asInvoker" uiAccess="false"/></requestedPrivileges></security></trustInfo><compatibility xmlns="urn:schemas-microsoft-com:compatibility.v1"><application><supportedOS Id="{8e0f7a12-bfb3-4fe8-b9a5-48fd50a15a9a}"/></application></compatibility></assembly>'''.replace('APP_VERSION',appver).encode("utf-8")
# IMAGE_RESOURCE_DIRECTORY hierarchy: type / integer ID / language / data.
tree={3:{k:{0x407:v} for k,v in entries.items()},14:{101:{0x407:bytes(grp)}},16:{1:{0x407:version}},24:{1:{0x407:manifest}}}
buf=bytearray(); leaves=[]; relocs=[]
def reserve(n):
    o=len(buf);buf.extend(b'\0'*n);return o
def directory(t):
    o=reserve(16+8*len(t));pack_into('<H',buf,o+14,len(t))
    for i,(k,v) in enumerate(sorted(t.items())):
        if isinstance(v,dict): target=0x80000000|directory(v)
        else: target=reserve(16);leaves.append((target,v))
        pack_into('<II',buf,o+16+8*i,k,target)
    return o
directory(tree)
for o,v in leaves:
    buf.extend(b'\0'*(-len(buf)%4)); p=len(buf);buf.extend(v);pack_into('<IIII',buf,o,p,len(v),0,0);relocs.append(o)
buf.extend(b'\0'*(-len(buf)%4))
# COFF: one .rsrc section, one section symbol, one ADDR32NB relocation per leaf.
rawptr=60; relptr=rawptr+len(buf); symptr=relptr+10*len(relocs)
header=pack('<HHIIIHH',0x8664,1,0,symptr,1,0,0)
section=pack('<8sIIIIIIHHI',b'.rsrc',0,0,len(buf),rawptr,relptr,0,len(relocs),0,0x40300040)
symbol=pack('<8sIhHBB',b'.rsrc',0,1,0,3,0)
(P.parent/'resources_windows_amd64.syso').write_bytes(header+section+buf+b''.join(pack('<IIH',o,0,3) for o in relocs)+symbol+pack('<I',4))
# Render header for both existing GUI themes at 2x. Native GDI uses BGRA top-down.
logo=Image.open(P/'logo.png').convert('RGBA'); logo.thumbnail((360,120),Image.Resampling.LANCZOS)
for name,col in [('dark',(12,18,27)),('light',(24,43,65))]:
    im=Image.new('RGBA',(360,120),(*col,255)); im.alpha_composite(logo,((360-logo.width)//2,(120-logo.height)//2)); (P/f'header_{name}.bgra').write_bytes(im.tobytes('raw','BGRA'))
print('icon sizes:',sizes,'resources:',len(leaves))
