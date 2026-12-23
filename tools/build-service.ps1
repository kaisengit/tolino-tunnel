param([Parameter(Mandatory=$true)][string]$OutDir,
      [Parameter(Mandatory=$true)][ValidateRange(10000,19999)][int]$AppUid,
      [switch]$Tests)
$ErrorActionPreference='Stop'
function Invoke-Go { & go @args; if ($LASTEXITCODE) {throw "go $args failed"} }
$env:GOOS='linux'
$env:GOARCH='arm'
$env:GOARM='7'
$env:CGO_ENABLED='0'
$out=(New-Item -ItemType Directory -Force $OutDir).FullName
Push-Location "$PSScriptRoot\..\service"
try {
    Invoke-Go mod download
    Invoke-Go mod verify
    $module=Invoke-Go list -m -f '{{.Dir}}' golang.zx2c4.com/wireguard
    if ((Split-Path $module -Leaf) -ne 'wireguard@v0.0.0-20261024220952-b3bc704ef0ee') {
        throw 'Review packet batching before changing wireguard-go versions'
    }
    # Keep full-size datagrams. Reduce packet count consistently in both
    # the network and device packages. Never enable receive coalescing with
    # fewer than 64 slots, even on a newer test kernel.
    $overlay=@{}
    function Replace-ForBuild($file,$from,$to) {
        $path=Join-Path "$module\conn" $file
        $text=[IO.File]::ReadAllText($path)
        if ([regex]::Matches($text,[regex]::Escape($from)).Count -ne 1) {throw "Unexpected $file"}
        $overlay[$path]=Join-Path $out $file
        [IO.File]::WriteAllText($overlay[$path],$text.Replace($from,$to))
    }
    Replace-ForBuild 'conn.go' 'IdealBatchSize = 128' 'IdealBatchSize = 8'
    Replace-ForBuild 'controlfns_linux.go' 'if major < 5 ||' 'if IdealBatchSize < 64 || major < 5 ||'
    [IO.File]::WriteAllText("$out\overlay.json",(@{Replace=$overlay} | ConvertTo-Json))
    $flag="-overlay=$out\overlay.json"
    Invoke-Go vet $flag .
    Invoke-Go build $flag -buildvcs=false -trimpath -ldflags "-s -w -X main.expectedUID=$AppUid" -o "$out\tolino-service" .
    Invoke-Go build -buildvcs=false -trimpath -ldflags '-s -w' -o "$out\tolino-wg-probe" ../tools/backup
    if ($Tests) {
        Invoke-Go test -c -buildvcs=false -trimpath -o "$out\stock.test" .
        Invoke-Go test $flag -c -buildvcs=false -trimpath -o "$out\reader.test" .
    }
} finally { Pop-Location }
