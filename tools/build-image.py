# Build only on the PC. No device commands or flashing.
import zipfile, struct, gzip, re, hashlib
from pathlib import Path
import sys
import json
spec=json.loads((Path(__file__).resolve().parents[1]/'devices/tolino-epos-2/16.1.0/device.json').read_text())
def digest(data):
 return hashlib.sha256(data).hexdigest()
folder=Path(sys.argv[1])
probe=sys.argv[2:]==['--probe']
android=sys.argv[2:]==['--android']
maintenance=sys.argv[2:]==['--maintenance']
if not __debug__: raise SystemExit('Verification requires assertions')
if not (probe or android or maintenance):
 raise SystemExit('Unknown image mode')
z=zipfile.ZipFile(folder/'tolino-1610-os44.zip')
read=z.read

assert digest(Path(z.filename).read_bytes())==spec['sha256']
b=read('boot.img' if android else 'recovery.img')
def pad(x,n=4):return x+b'\0'*(-len(x)%n)
def ident(k,r):return hashlib.sha1(k+struct.pack('<I',len(k))+r+struct.pack('<II',len(r),0)).digest()
ks,_,rs,_,ss,_,_,page,dt=struct.unpack_from('<9I',b,8)
assert page==2048 and ss==dt==0
k=b[page:page+ks]
assert k==read('boot.img')[page:page+ks]
off=page+len(pad(k,page))
r=b[off:off+rs]
assert ident(k,r)==b[576:596]
def unpack(d):
 i=0
 while True:
  assert d[i:i+6]==b'070701'
  f=[int(d[j:j+8],16) for j in range(i+6,i+110,8)]
  name=d[i+110:i+109+f[11]].decode()
  i=(i+110+f[11]+3)&~3
  yield name,(f,d[i:i+f[6]])
  if name=='TRAILER!!!':break
  i=(i+f[6]+3)&~3
files=dict(unpack(gzip.decompress(r)))
original=files.copy()

if not android:
 rc=files['init.rc'][1].decode()
 rc=re.sub(r'(?m)^    mount (vfat|ext4).*\n','',rc)
 rc=rc.replace('service recovery /sbin/recovery','').replace('service console /system/bin/sh\n    console','')
 rc=rc.replace('    class_start default','    class_start default\n    write /sys/class/android_usb/android0/enable 1\n    start adbd')
 assert '/dev/block/' not in ''.join(l for l in rc.splitlines() if not l.strip().startswith('#'))
 if probe:
  rc+='\nservice wgprobe /system/bin/sh /probe.sh\n    user root\n    oneshot\n'
 if maintenance:
  rc=rc.replace('    class_start default','    mkdir /dev/tolino 0770 root shell\n    class_start default')
  rc+='\nservice bootcheck /system/bin/sh /bootcheck.sh\n    user root\n    oneshot\n'
 files['init.rc']=(files['init.rc'][0],rc.encode())
 del files['sbin/recovery']
 tail=files.pop('TRAILER!!!')
 for i,(name,mode,body) in enumerate([('system',0o40755,b''),('system/bin',0o40755,b''),('system/bin/sh',0o100755,read('system/bin/sh'))]):
  if name not in files:files[name]=([901000+i,mode,0,0,1,0,0,0,0,0,0,0,0],body)
 if probe:
  binary=(folder/'tolino-wg-probe').read_bytes()
  assert binary[:5]==b'\x7fELF\x01' and binary[18:20]==b'\x28\x00'
  script=b'umask 022\nexec >/dev/tolino-test.log 2>&1\necho started\n/sbin/wgprobe\necho exit $?\n'
  for i,(name,body) in enumerate([('sbin/wgprobe',binary),('probe.sh',script)]):
   files[name]=([902000+i,0o100755,0,0,1,0,0,0,0,0,0,0,0],body)
 if maintenance:
  stock=read('boot.img')
  tested=(folder/'tolino-1610-android.img').read_bytes()
  base=(folder/'tolino-boot.bin').read_bytes()
  recovery=(folder/'tolino-recovery.bin').read_bytes()
  assert len(base)==spec['boot']['size'] and digest(base)==spec['boot']['sha256']
  assert len(recovery)==spec['recovery']['size'] and digest(recovery)==spec['recovery']['sha256']
  assert base==stock.ljust(len(base),b'\0')
  assert off==4026368 and stock[page:off]==tested[page:off]
  assert off<len(tested)<=len(base)
  expected=digest(tested.ljust(len(base),b'\0'))
  assert expected==(folder/'target.sha256').read_text().strip() and expected!=digest(base)
  helper=(folder/'bootcheck').read_bytes()
  assert helper[:5]==b'\x7fELF\x01' and helper[18:20]==b'\x28\x00'
  assert expected.encode() in helper
  script=b'umask 022\nexec >/dev/bootcheck.log 2>&1\n/sbin/bootcheck\necho exit $?\n'
  for i,(name,body) in enumerate([('sbin/bootcheck',helper),('bootcheck.sh',script),('stock.delta',stock[:page]+stock[off:]),('tested.delta',tested[:page]+tested[off:])]):
   files[name]=([904000+i,0o100700,0,0,1,0,0,0,0,0,0,0,0],body)
if android:
 # Base this variant exclusively on normal Android, preserving its startup.
 files=original.copy()
 tail=files.pop('TRAILER!!!')
 rc=files['init.rc'][1]+b"""
service tolino_wg /sbin/tolino-wg
    user root
    group root inet net_admin
    disabled
    oneshot

on property:sys.boot_completed=1
    start tolino_wg
"""
 files['init.rc']=(files['init.rc'][0][:],rc)
 binary=(folder/'tolino-service').read_bytes()
 assert binary[:5]==b'\x7fELF\x01' and binary[18:20]==b'\x28\x00'
 files['sbin/tolino-wg']=([903000,0o100700,0,0,1,0,0,0,0,0,0,0,0],binary)
files['TRAILER!!!']=tail
out=bytearray()
for name,(f,body) in files.items():
 f[6]=len(body);f[11]=len(name)+1
 out+=pad(b'070701'+b''.join(b'%08x'%v for v in f)+name.encode()+b'\0')+pad(body)
r=gzip.compress(pad(bytes(out),512),mtime=0)
assert dict(unpack(gzip.decompress(r)))==files
h=bytearray(b[:page]);struct.pack_into('<I',h,16,len(r));h[576:596]=ident(k,r)
img=h+pad(k,page)+pad(r,page)
if android:
 assert len(img)<=spec['boot']['size']
 (folder/'target.sha256').write_text(digest(img.ljust(spec['boot']['size'],b'\0')))
else:
 assert len(img)<=spec['recovery']['size']
print(len(img),digest(img))
name='tolino-1610-android.img' if android else 'tolino-1610-probe.img'
if maintenance: name='tolino-maintenance.img'
(folder/name).write_bytes(img)
