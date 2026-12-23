[CmdletBinding(DefaultParameterSetName='Check')]
param(
    [Parameter(ParameterSetName='Check')][switch]$CheckOnly,
    [Parameter(Mandatory,ParameterSetName='Prepare')][switch]$Temporary,
    [Parameter(Mandatory,ParameterSetName='Prepare')][string]$Firmware,
    [Parameter(Mandatory,ParameterSetName='Write')][switch]$Commit,
    [string]$OutDir="$env:LOCALAPPDATA\TolinoTunnel\Epos2"
)
$ErrorActionPreference='Stop'
$mode='check'
$extra=@()
if ($Temporary) {
    $mode='temporary'
    $extra=@('--firmware',(Resolve-Path -LiteralPath $Firmware).Path)
}
if ($Commit) {$mode='commit'}
& python -B "$PSScriptRoot\tools\reader.py" $mode --out $OutDir @extra
if ($LASTEXITCODE) {throw 'Installer stopped. See the preceding message.'}
