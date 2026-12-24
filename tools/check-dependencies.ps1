param([string]$Overlay)
$ErrorActionPreference='Stop'

# Include transitive and test imports. Any match requires fresh advisory triage.
function Test-Imports {
    $packages = & go list -deps -test @args
    if ($LASTEXITCODE -ne 0 -or !$packages) {throw 'Cannot determine Go dependencies'}
    $affected = $packages | Where-Object {$_ -cmatch '^golang\.org/x/(crypto/ssh|net/html)(/| |$)'}
    if ($affected) {
        throw "Reassess Dependabot dismissals in docs/security-review.md before using $affected"
    }
}

if ($Overlay) {
    $env:GOOS='windows'
    $env:GOARCH='amd64'
    $env:CGO_ENABLED='0'
    Test-Imports ./tools/maintenance
    $env:GOOS='linux'
    $env:GOARCH='arm'
    $env:GOARM='7'
    Test-Imports ./...
    Test-Imports "-overlay=$Overlay" ./service
} else {
    Test-Imports ./...
}
