from PIL import Image
from pathlib import Path
import struct, io
P=Path(__file__).resolve().parent
icon=Image.open(P/'icon.png').convert('RGBA')
icons={16:Image.open(P/'assets/tray_16.png').convert('RGBA'),24:Image.open(P/'assets/tray_24.png').convert('RGBA'),32:Image.open(P/'assets/tray_32.png').convert('RGBA'),48:Image.open(P/'assets/tray_48.png').convert('RGBA'),256:icon.resize((256,256),Image.Resampling.LANCZOS)}
icon.save(P/'AdShh.ico',format='ICO',sizes=[(16,16),(24,24),(32,32),(48,48),(64,64),(128,128),(256,256)])
def dib_img(im):
 sz=im.width; rgba=im.load();out=bytearray()
 for y in range(sz-1,-1,-1):
  for x in range(sz):
   r,g,b,a=rgba[x,y];out.extend((b,g,r,a))
 masks=bytearray()
 for y in range(sz-1,-1,-1):
  bits=bytearray(((sz+31)//32)*4)
  for x in range(sz):
   if rgba[x,y][3]<128:bits[x//8] |= 0x80>>(x%8)
  masks.extend(bits)
 return struct.pack('<IiiHHIIiiII',40,sz,sz*2,1,32,0,len(out),0,0,0,0)+out+masks
imgs=[]
for size,img in icons.items():
 if size==256:
  b=io.BytesIO();img.save(b,format='PNG',optimize=True);data=b.getvalue()
 else:
  data=dib_img(img)
  (P/f'icon{size}.dib').write_bytes(data)
 imgs.append((size,data))
# regenerate clean ICO with small-size icon raster overrides (Pillow ICO can't pass per-size sources)
head=struct.pack('<HHH',0,1,len(imgs)); entries=bytearray();blocks=b''; off=6+16*len(imgs)
for i,(sz,data) in enumerate(imgs):
 entries+=struct.pack('<BBBBHHII',0 if sz==256 else sz,0 if sz==256 else sz,0,0,1,32,len(data),off)
 blocks+=data;off+=len(data)
(P/'AdShh.ico').write_bytes(head+entries+blocks)
group=struct.pack('<HHH',0,1,len(imgs))
for i,(sz,data) in enumerate(imgs):
 group+=struct.pack('<BBBBHHIH',0 if sz==256 else sz,0 if sz==256 else sz,0,0,1,32,len(data),i+1)
manifest=b'''<?xml version="1.0" encoding="utf-8" standalone="yes"?>
<assembly xmlns="urn:schemas-microsoft-com:asm.v1" manifestVersion="1.0"><assemblyIdentity version="2.0.0.57" processorArchitecture="*" name="AdShh.Desktop" type="win32"/>
<trustInfo xmlns="urn:schemas-microsoft-com:asm.v2"><security><requestedPrivileges xmlns="urn:schemas-microsoft-com:asm.v3"><requestedExecutionLevel level="asInvoker" uiAccess="false"/></requestedPrivileges></security></trustInfo>
<application xmlns="urn:schemas-microsoft-com:asm.v3"><windowsSettings><dpiAwareness xmlns="http://schemas.microsoft.com/SMI/2016/WindowsSettings">PerMonitorV2</dpiAwareness><longPathAware xmlns="http://schemas.microsoft.com/SMI/2016/WindowsSettings">true</longPathAware></windowsSettings></application>
</assembly>'''
import xml.etree.ElementTree as ET
ET.fromstring(manifest)  # build should fail if app manifest has invalid XML
def vstr(s):return (s+'\0').encode('utf-16le')
def block(key,value=b'',children=(),typ=0,vlen=None):
 data=bytearray(struct.pack('<HHH',0,len(value) if vlen is None else vlen,typ)+vstr(key))
 while len(data)%4:data.append(0)
 data.extend(value)
 for child in children:
  while len(data)%4:data.append(0)
  data.extend(child)
 struct.pack_into('<H',data,0,len(data))
 return bytes(data)
def st(key,value):return block(key,vstr(value),typ=1,vlen=len(value)+1)
fixed=struct.pack('<13I',0xFEEF04BD,0x10000,0x20000,57,0x20000,57,0x3f,2,0x40004,1,0,0,0)
strings=block('StringFileInfo',children=[block('040904B0',children=[st('FileDescription','AdShh desktop audio utility'),st('ProductName','AdShh'),st('FileVersion','2.0.0.57'),st('ProductVersion','2.0.0-rc.2'),st('OriginalFilename','AdShh.exe'),st('InternalName','AdShh')],typ=1)],typ=1)
translation=block('VarFileInfo',children=[block('Translation',struct.pack('<HH',0x409,1200))],typ=1)
versioninfo=block('VS_VERSION_INFO',fixed,[strings,translation])
items=[(3,i+1,data) for i,(sz,data) in enumerate(imgs)] +[(14,1,group),(24,1,manifest),(16,1,versioninfo)]
raw=bytearray();relocations=[]
def align(n):
 while len(raw)%n:raw.append(0)
def put(b):off=len(raw);raw.extend(b);return off
def entry(key,target,subdir):return struct.pack('<II',key,target|(0x80000000 if subdir else 0))
def directory(num):return put(struct.pack('<IIHHHH',0,0,0,0,0,num))
ids=sorted(set(t for t,_,_ in items)); root=directory(len(ids));root_ent=put(b'\0'*(8*len(ids)))
for idx,rt in enumerate(ids):
 its=[(n,b) for t,n,b in items if t==rt];d=directory(len(its));raw[root_ent+8*idx:root_ent+8*(idx+1)]=entry(rt,d,True);eoff=put(b'\0'*(8*len(its)))
 for idx2,(iid,data) in enumerate(its):
  langdir=directory(1);raw[eoff+idx2*8:eoff+(idx2+1)*8]=entry(iid,langdir,True)
  e3=put(b'\0'*8);dataEntry=put(b'\0'*16);raw[e3:e3+8]=entry(0x409,dataEntry,False);align(4)
  off=put(data);align(4);struct.pack_into('<IIII',raw,dataEntry,off,len(data),0,0);relocations.append(dataEntry)
raw_size=len(raw); section_ptr=60; reloc_ptr=section_ptr+raw_size; sym_ptr=reloc_ptr+10*len(relocations)

section=struct.pack('<8sIIIIIIHHI',b'.rsrc\0\0\0',0,0,raw_size,section_ptr,reloc_ptr,0,len(relocations),0,0x40000040)

symbol=struct.pack('<8sIhHBB',b'.rsrc\0\0\0',0,1,0,3,0)
for arch,machine,reloc in [('amd64',0x8664,3),('arm64',0xaa64,2),('386',0x14c,7)]:
 header=struct.pack('<HHIIIHH',machine,1,0,sym_ptr,1,0,0)
 relocs=b''.join(struct.pack('<IIH',p,0,reloc) for p in relocations)
 (P/f'resource_windows_{arch}.syso').write_bytes(header+section+raw+relocs+symbol+struct.pack('<I',4))
(P/'icon_data_windows.go').write_text('package main\n\nimport _ "embed"\n//go:embed icon48.dib\nvar iconData []byte\n//go:embed icon16.dib\nvar trayIconData []byte\n')
print('resources',len(raw),'ico', (P/'AdShh.ico').stat().st_size)
