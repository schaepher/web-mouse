#requires -Version 5.1
<#
.SYNOPSIS
    Start the OpenMouth mouse bridge on Windows.

.EXAMPLE
    .\run.ps1
    .\run.ps1 -Port 8081
    .\run.ps1 -BindAddress 127.0.0.1
#>
[CmdletBinding()]
param(
    [int]$Port = 8080,
    [string]$BindAddress = "0.0.0.0",
    [switch]$VerboseLog
)

$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
$server = Join-Path $root "server.py"

function Find-Python {
    $py = Get-Command py.exe -ErrorAction SilentlyContinue
    if ($py) {
        return @{ Exe = $py.Source; Prefix = @("-3") }
    }

    $python = Get-Command python.exe -ErrorAction SilentlyContinue
    if ($python) {
        return @{ Exe = $python.Source; Prefix = @() }
    }

    $patterns = @(
        (Join-Path $env:LOCALAPPDATA "Programs\Python\Python*\python.exe"),
        (Join-Path $env:ProgramFiles "Python*\python.exe"),
        "C:\Python*\python.exe"
    )
    foreach ($pattern in $patterns) {
        $found = Get-ChildItem $pattern -ErrorAction SilentlyContinue |
            Sort-Object FullName -Descending |
            Select-Object -First 1
        if ($found) {
            return @{ Exe = $found.FullName; Prefix = @() }
        }
    }
    return $null
}

$python = Find-Python
if (-not $python) {
    Write-Host "Python 3.9+ was not found." -ForegroundColor Red
    Write-Host "Install it from https://www.python.org/downloads/windows/ and try again."
    exit 1
}

$arguments = @($python.Prefix) + @(
    $server,
    "--host", $BindAddress,
    "--port", "$Port"
)
if ($VerboseLog) {
    $arguments += "--verbose"
}

Write-Host "Using $($python.Exe)" -ForegroundColor DarkGray
& $python.Exe @arguments
exit $LASTEXITCODE
