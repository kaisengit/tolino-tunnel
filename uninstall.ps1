param([string]$OutDir="$env:LOCALAPPDATA\TolinoTunnel\Epos2")
$ErrorActionPreference='Stop'
& python -B "$PSScriptRoot\tools\reader.py" restore --out $OutDir
if ($LASTEXITCODE) {throw 'Restore stopped. See the preceding message.'}
