$ErrorActionPreference='Stop'
$root="$PSScriptRoot\..\app"
$out=Join-Path $env:TEMP ("tolino-tests-"+[guid]::NewGuid())
New-Item -ItemType Directory $out | Out-Null
$files=@("$root\src\Profile.java","$root\src\ProfileEditor.java","$root\src\Handshake.java")
$files+=(Get-ChildItem "$root\tests\*.java").FullName
& "$env:JAVA_HOME\bin\javac.exe" -d $out @files
if($LASTEXITCODE){throw 'Compilation failed'}
foreach($suite in 'HandshakeTest','ProfileTest'){
    & "$env:JAVA_HOME\bin\java.exe" -cp $out "local.tolino.tunnel.$suite"
    if($LASTEXITCODE){throw "Failed $suite"}
}
