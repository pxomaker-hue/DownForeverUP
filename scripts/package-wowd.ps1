param(
    [string]$Go = 'go',
    [switch]$UseExistingBuild
)

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$dist = Join-Path $root 'dist'
$exe = Join-Path $dist 'downforeverup-windows-x64\DownForeverUP!.exe'
$assetName = 'DownForeverUP-windows-x64.exe'
$asset = Join-Path $dist $assetName

if (-not $UseExistingBuild) {
    & (Join-Path $PSScriptRoot 'build-wowd.ps1') -Go $Go | Out-Null
}
if (-not (Test-Path -LiteralPath $exe -PathType Leaf)) {
    throw "Executable introuvable : $exe"
}

Copy-Item -LiteralPath $exe -Destination $asset -Force
$hash = (Get-FileHash -LiteralPath $asset -Algorithm SHA256).Hash.ToLowerInvariant()
$sums = Join-Path $dist 'SHA256SUMS.txt'
Set-Content -LiteralPath $sums -Value "$hash  $assetName" -Encoding ascii

Write-Output $asset, $sums
