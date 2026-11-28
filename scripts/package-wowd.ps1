param(
    [string]$Go = 'go',
    [switch]$UseExistingBuild
)

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$dist = Join-Path $root 'dist'
$exe = Join-Path $dist 'downforeverup-windows-x64\DownForeverUP!.exe'
$archiveName = 'DownForeverUP-windows-x64.zip'
$archive = Join-Path $dist $archiveName

if (-not $UseExistingBuild) {
    & (Join-Path $PSScriptRoot 'build-wowd.ps1') -Go $Go | Out-Null
}
if (-not (Test-Path -LiteralPath $exe -PathType Leaf)) {
    throw "Executable introuvable : $exe"
}

$files = @(
    $exe
    (Join-Path $root 'LICENSE')
    (Join-Path $root 'cmd\wowdlauncher\assets\fonts\OFL.txt')
)
Compress-Archive -LiteralPath $files -DestinationPath $archive -Force
$hash = (Get-FileHash -LiteralPath $archive -Algorithm SHA256).Hash.ToLowerInvariant()
$sums = Join-Path $dist 'SHA256SUMS.txt'
Set-Content -LiteralPath $sums -Value "$hash  $archiveName" -Encoding ascii

Write-Output $archive, $sums
