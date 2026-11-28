param([string]$Go = 'go')

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$output = Join-Path $root 'dist\downforeverup-windows-x64'
$exe = 'DownForeverUP!.exe'
$previousOS, $previousArch, $previousCGO = $env:GOOS, $env:GOARCH, $env:CGO_ENABLED

Push-Location -LiteralPath $root
try {
    New-Item -ItemType Directory -Path $output -Force | Out-Null
    $env:GOOS = $null
    $env:GOARCH = $null
    $env:CGO_ENABLED = '0'
    & $Go run ./scripts/winres -name $exe -product 'DownForeverUP!' -internal-name 'downforeverup' -system-dpi `
        -icon cmd/wowdlauncher/assets/foreverup-icon.png -out cmd/wowdlauncher/rsrc_windows_amd64.syso
    if ($LASTEXITCODE -ne 0) { throw "Échec de la génération des ressources Windows ($LASTEXITCODE)" }

    $env:GOOS = 'windows'
    $env:GOARCH = 'amd64'
    & $Go build -trimpath '-ldflags=-H=windowsgui' -o (Join-Path $output $exe) ./cmd/wowdlauncher
    if ($LASTEXITCODE -ne 0) { throw "Échec de la compilation Go ($LASTEXITCODE)" }
    Write-Output (Join-Path $output $exe)
} finally {
    $env:GOOS, $env:GOARCH, $env:CGO_ENABLED = $previousOS, $previousArch, $previousCGO
    Pop-Location
}
