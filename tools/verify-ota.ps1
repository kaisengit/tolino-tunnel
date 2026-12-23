param([Parameter(Mandatory=$true)][string]$OutDir)
$ErrorActionPreference='Stop'
Add-Type -AssemblyName System.Security
Add-Type -AssemblyName System.IO.Compression.FileSystem
$zipfile=Join-Path $OutDir 'tolino-1610-os44.zip'
$spec=Get-Content -Raw "$PSScriptRoot\..\devices\tolino-epos-2\16.1.0\device.json" | ConvertFrom-Json
if ((Get-FileHash $zipfile).Hash -ne $spec.sha256) {throw 'Unexpected firmware'}
$path=(Resolve-Path $zipfile).Path
$data=[IO.File]::ReadAllBytes($path)
$n=$data.Length
$siglen=[BitConverter]::ToUInt16($data,$n-6)
$comment=[BitConverter]::ToUInt16($data,$n-2)
"$n $siglen $comment"
$payload=[byte[]]::new($n-$comment-2)
[Array]::Copy($data,$payload,$payload.Length)
$cms=[Security.Cryptography.Pkcs.SignedCms]::new([Security.Cryptography.Pkcs.ContentInfo]::new($payload),$true)
$cms.Decode([byte[]]$data[($n-$siglen)..($n-7)])
$cms.CheckSignature($true)
$ota=[IO.Compression.ZipFile]::OpenRead((Resolve-Path "$OutDir\tolino-ota.zip").Path)
try {
$cert=[Security.Cryptography.X509Certificates.X509Certificate2]::new([Text.Encoding]::ASCII.GetBytes([IO.StreamReader]::new($ota.Entries[0].Open()).ReadToEnd()))
if($cms.SignerInfos.Count -ne 1 -or $cert.Thumbprint -ne $cms.SignerInfos[0].Certificate.Thumbprint){throw 'Signer mismatch'}
"Firmware signature verified"
} finally {$ota.Dispose()}
Get-FileHash $path | Select-Object -ExpandProperty Hash
