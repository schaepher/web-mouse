#requires -Version 5.1
<#
.SYNOPSIS
    Build and launch OpenMouth, or run the server in the foreground for development.

.EXAMPLE
    .\run.ps1
    .\run.ps1 -Port 8081
    .\run.ps1 -ServerOnly
#>
[CmdletBinding()]
param(
    [int]$Port = 8080,
    [string]$BindAddress = "0.0.0.0",
    [switch]$ServerOnly,
    [switch]$NoOpen
)

$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location $root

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

if ($ServerOnly) {
    $go = Find-Go
    if (-not $go) {
        Write-Host "Go was not found. Install Go 1.27.3+ from https://go.dev/dl/" -ForegroundColor Red
        exit 1
    }
    & $go run . --server-only --host $BindAddress --port $Port
    exit $LASTEXITCODE
}

& (Join-Path $root "build.ps1")
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

$exe = Join-Path $root "dist\OpenMouth.exe"
$arguments = @("--host", $BindAddress, "--port", "$Port")
if ($NoOpen) { $arguments += "--no-open" }

Start-Process -FilePath $exe -ArgumentList $arguments -WorkingDirectory $root
Write-Host "OpenMouth started. Use the notification-area icon to open the page or exit." -ForegroundColor Green
