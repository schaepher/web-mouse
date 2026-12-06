[CmdletBinding()]
param(
    [switch]$NoStart,
    [switch]$SkipBuild
)

$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
$installDir = Join-Path $env:LOCALAPPDATA "Programs\OpenMouth"
$target = Join-Path $installDir "OpenMouth.exe"
$source = Join-Path $root "dist\OpenMouth.exe"

Get-Process OpenMouth -ErrorAction SilentlyContinue | Stop-Process -Force

if (-not $SkipBuild) {
    $build = Join-Path $root "build.ps1"
    & powershell -NoProfile -ExecutionPolicy Bypass -File $build
    if ($LASTEXITCODE -ne 0) {
        throw "build failed with exit code $LASTEXITCODE"
    }
}

if (-not (Test-Path -LiteralPath $source)) {
    throw "missing build output: $source"
}

New-Item -ItemType Directory -Force -Path $installDir | Out-Null
Copy-Item -LiteralPath $source -Destination $target -Force

$programs = [Environment]::GetFolderPath("Programs")
if ($programs) {
    $shortcutPath = Join-Path $programs "OpenMouth.lnk"
    $shell = New-Object -ComObject WScript.Shell
    $shortcut = $shell.CreateShortcut($shortcutPath)
    $shortcut.TargetPath = $target
    $shortcut.WorkingDirectory = $installDir
    $shortcut.IconLocation = "$target,0"
    $shortcut.Description = "OpenMouth phone input bridge"
    $shortcut.Save()
}

Write-Host "Installed: $target"
if (-not $NoStart) {
    Start-Process -FilePath $target -ArgumentList "--no-open" -WorkingDirectory $installDir
    Write-Host "Started OpenMouth. Open it from the tray or Start Menu."
}
