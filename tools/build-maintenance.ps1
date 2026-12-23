param([Parameter(Mandatory=$true)][string]$OutDir,
      [Parameter(Mandatory=$true)][ValidatePattern('^[a-f0-9]{64}$')][string]$Digest)
$ErrorActionPreference='Stop'
$out=(Resolve-Path $OutDir).Path
Push-Location "$PSScriptRoot\.."
try {
    $env:TOLINO_FIXTURES=$out
    $env:GOOS='windows'
    $env:GOARCH='amd64'
    $env:CGO_ENABLED='0'
    go test -count=1 -v ./tools/maintenance
    if ($LASTEXITCODE) {throw 'Rollback test failed'}
    $env:GOOS='linux'
    $env:GOARCH='arm'
    $env:GOARM='7'
    go vet ./tools/maintenance
    if ($LASTEXITCODE) {throw 'Maintenance vet failed'}
    go build -buildvcs=false -trimpath -ldflags "-s -w -X main.installed=$Digest" -o "$out\bootcheck" ./tools/maintenance
    if ($LASTEXITCODE) {throw 'Maintenance build failed'}
} finally {Pop-Location}
