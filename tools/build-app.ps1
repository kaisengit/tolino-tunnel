param(
    [Parameter(Mandatory=$true)][string]$OutDir,
    [string]$Jdk=$env:JAVA_HOME,
    [string]$Sdk=$env:ANDROID_SDK_ROOT,
    [string]$BuildTools,
    [string]$AndroidJar,
    [string]$SigningDir="$env:LOCALAPPDATA\TolinoTunnel\signing"
)
$ErrorActionPreference='Stop'
if (!$Jdk) {throw 'Set JAVA_HOME to JDK 8'}
if (!$BuildTools) {$BuildTools="$Sdk\build-tools\29.0.3"}
if (!$AndroidJar) {$AndroidJar="$Sdk\platforms\android-19\android.jar"}
$bin=(Resolve-Path "$Jdk\bin").Path
$bt=(Resolve-Path $BuildTools).Path
$jar=(Resolve-Path $AndroidJar).Path
$app=(Resolve-Path "$PSScriptRoot\..\app").Path
$s=(New-Item -ItemType Directory -Force $OutDir).FullName
$signing=(New-Item -ItemType Directory -Force $SigningDir).FullName
$out="$s\build-"+[guid]::NewGuid().ToString()
New-Item -ItemType Directory "$out\classes" | Out-Null
function Invoke-BuildStep($exe){ & $exe @args; if($LASTEXITCODE){throw "Failed $exe"} }
Invoke-BuildStep "$bin\javac.exe" -source 1.7 -target 1.7 -bootclasspath $jar -d "$out\classes" (Get-ChildItem "$app\src\*.java").FullName
Invoke-BuildStep "$bin\java.exe" -jar "$bt\lib\dx.jar" --dex "--output=$out\classes.dex" "$out\classes"
Invoke-BuildStep "$bt\aapt.exe" package -M "$app\AndroidManifest.xml" -I $jar -F "$out\base.apk"
Push-Location $out
try {Invoke-BuildStep "$bt\aapt.exe" add base.apk classes.dex} finally {Pop-Location}
Invoke-BuildStep "$bt\zipalign.exe" 4 "$out\base.apk" "$out\aligned.apk"
$key="$signing\tunnel.jks"
if(!(Test-Path $key)){
 if(Test-Path "$signing\local.pass"){throw "Missing signing key. Restore the signing directory."}
 [guid]::NewGuid().ToString() | Set-Content -Encoding Ascii "$signing\local.pass"
 Invoke-BuildStep "$bin\keytool.exe" -genkeypair -alias tunnel -keystore $key "-storepass:file" "$signing\local.pass" "-keypass:file" "$signing\local.pass" -keyalg RSA -keysize 3072 -validity 3650 -dname "CN=Tolino Local Build"
}
Invoke-BuildStep "$bin\java.exe" -jar "$bt\lib\apksigner.jar" sign --ks $key --ks-pass "file:$signing\local.pass" --out "$s\TolinoTunnel.apk" "$out\aligned.apk"
Invoke-BuildStep "$bin\java.exe" -jar "$bt\lib\apksigner.jar" verify --verbose --min-sdk-version 19 "$s\TolinoTunnel.apk"
