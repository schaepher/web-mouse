#requires -Version 5.1
<#
.SYNOPSIS
    Build the OpenMouth Windows tray application.

.EXAMPLE
    .\build.ps1
#>
[CmdletBinding()]
param(
    [string]$Output = "dist\OpenMouth.exe"
)

$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
$outputPath = Join-Path $root $Output

function Find-Go {
    $go = Get-Command go.exe -ErrorAction SilentlyContinue
    if ($go) { return $go.Source }

    $candidates = @(
        (Join-Path $env:LOCALAPPDATA "Programs\Go\bin\go.exe"),
        (Join-Path $env:ProgramFiles "Go\bin\go.exe"),
        "C:\Go\bin\go.exe"
    )
    foreach ($candidate in $candidates) {
        if (Test-Path $candidate) { return $candidate }
    }
    return $null
}

$go = Find-Go
if (-not $go) {
    Write-Host "Go was not found. Install Go 1.27.3+ from https://go.dev/dl/" -ForegroundColor Red
    exit 1
}

Push-Location $root
try {
    New-Item -ItemType Directory -Force -Path (Split-Path -Parent $outputPath) | Out-Null
    $oldCgo = $env:CGO_ENABLED
    $env:CGO_ENABLED = "0"
    try {
        & $go build -trimpath -buildvcs=false `
            -ldflags "-s -w -H=windowsgui" `
            -o $outputPath .
        if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
    } finally {
        $env:CGO_ENABLED = $oldCgo
    }
    Write-Host "Built $outputPath" -ForegroundColor Green
} finally {
    Pop-Location
}
