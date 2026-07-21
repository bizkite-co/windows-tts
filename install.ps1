# install.ps1 - Installation script for Windows TTS Reader
# Run this from an elevated or user PowerShell prompt to configure the TTS script.

$repoDir = $PSScriptRoot
Write-Host "Setting up Windows TTS Reader in: $repoDir" -ForegroundColor Cyan

# 1. Check prerequisites
$prereqs = @{
    "uv" = "https://github.com/astral-sh/uv"
    "ffplay" = "ffmpeg (which includes ffplay)"
    "autohotkey" = "AutoHotkey v2"
}

$missing = @()
foreach ($name in $prereqs.Keys) {
    if (-not (Get-Command $name -ErrorAction SilentlyContinue)) {
        $missing += $name
    }
}

if ($missing.Count -gt 0) {
    Write-Error "The following prerequisites are missing from your PATH:"
    foreach ($item in $missing) {
        Write-Host "  - $item (Download/Info: $($prereqs[$item]))" -ForegroundColor Yellow
    }
    Write-Host "`nPlease install them (e.g. using scoop: 'scoop install uv ffmpeg autohotkey') and try again." -ForegroundColor Cyan
    exit 1
}

# 2. Install the python package globally as a CLI tool using uv
Write-Host "Installing the python package globally using uv..." -ForegroundColor Gray
uv tool install . --force --quiet

# 3. Create Windows Startup shortcut
$startupFolder = "$env:APPDATA\Microsoft\Windows\Start Menu\Programs\Startup"
$shortcutPath = "$startupFolder\GlobalTTS.ahk.lnk"

Write-Host "Creating startup shortcut at: $shortcutPath" -ForegroundColor Gray
$sh = New-Object -ComObject WScript.Shell
$lnk = $sh.CreateShortcut($shortcutPath)
$lnk.TargetPath = "$repoDir\GlobalTTS.ahk"
$lnk.WorkingDirectory = $repoDir
$lnk.Save()

# 4. Terminate any old instances and launch the new script
Write-Host "Restarting AutoHotkey script..." -ForegroundColor Green
Get-Process -Name AutoHotkey* -ErrorAction SilentlyContinue | ForEach-Object { Stop-Process $_ -Force }
Start-Process -FilePath "autohotkey.exe" -ArgumentList "$repoDir\GlobalTTS.ahk" -WorkingDirectory $repoDir

Write-Host "Installation complete! Try selecting some text and pressing the AppsKey (Menu key)." -ForegroundColor Green
