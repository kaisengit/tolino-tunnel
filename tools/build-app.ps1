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
$protected="$signing\password.dpapi"
if(Test-Path "$signing\local.pass"){throw 'Legacy password file found. Follow docs/building.md before using this signer.'}
$newKey=!(Test-Path -LiteralPath $key)
if($newKey -ne (!(Test-Path -LiteralPath $protected))){throw 'Incomplete signer. Restore the signing key and protected password together.'}
if($newKey){
    $secret=ConvertTo-SecureString ([guid]::NewGuid().ToString()) -AsPlainText -Force
}else{
    $secret=ConvertTo-SecureString (Get-Content -LiteralPath $protected -Raw).Trim()
}
# Windows PowerShell protects the password with the current user's DPAPI key.
# Pass the secret to the JDK via the environment, never command-line arguments.
$old=$env:TOLINO_BUILD_PASSWORD
try {
    $env:TOLINO_BUILD_PASSWORD=([System.Net.NetworkCredential]::new('', $secret)).Password
    if($newKey){
        $secret | ConvertFrom-SecureString | Out-File -Encoding ascii -NoClobber $protected
        Invoke-BuildStep "$bin\keytool.exe" -genkeypair -alias tunnel -keystore $key "-storepass:env" TOLINO_BUILD_PASSWORD "-keypass:env" TOLINO_BUILD_PASSWORD -keyalg RSA -keysize 3072 -validity 3650 -dname "CN=Tolino Local Build"
    }
    Invoke-BuildStep "$bin\java.exe" -jar "$bt\lib\apksigner.jar" sign --ks $key --ks-pass env:TOLINO_BUILD_PASSWORD --out "$s\TolinoTunnel.apk" "$out\aligned.apk"
} finally {
    $env:TOLINO_BUILD_PASSWORD=$old
    $secret.Dispose()
}
Invoke-BuildStep "$bin\java.exe" -jar "$bt\lib\apksigner.jar" verify --verbose --min-sdk-version 19 "$s\TolinoTunnel.apk"
