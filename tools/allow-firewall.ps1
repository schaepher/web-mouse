<#
.SYNOPSIS
    Add a Windows Firewall rule for OpenMouth (run as Administrator).

.EXAMPLE
    powershell -ExecutionPolicy Bypass -File .\tools\allow-firewall.ps1
    powershell -ExecutionPolicy Bypass -File .\tools\allow-firewall.ps1 -Port 8081
#>
[CmdletBinding()]
param(
    [int]$Port = 8080,
    [ValidateSet("Private", "Domain", "Any")]
    [string]$Profile = "Private"
)

#requires -RunAsAdministrator

$ErrorActionPreference = "Stop"
$name = "OpenMouth Web Mouse (TCP $Port)"

$existing = Get-NetFirewallRule -DisplayName $name -ErrorAction SilentlyContinue
if ($existing) {
    Write-Host "Firewall rule already exists: $name" -ForegroundColor Yellow
    exit 0
}

New-NetFirewallRule `
    -DisplayName $name `
    -Description "Allow phones on the local network to control this PC's mouse through OpenMouth." `
    -Direction Inbound `
    -Action Allow `
    -Protocol TCP `
    -LocalPort $Port `
    -Profile $Profile | Out-Null

Write-Host "Created firewall rule '$name' for profile $Profile." -ForegroundColor Green
