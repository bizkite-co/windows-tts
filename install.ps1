# install.ps1 - Installation script for Windows TTS Reader (Go Implementation)
# Run this from an elevated or user PowerShell prompt to configure the TTS script.

$repoDir = $PSScriptRoot
Write-Host "Setting up Windows TTS Reader in: $repoDir" -ForegroundColor Cyan

# 1. Check prerequisites
$prereqs = @{
    "go" = "Go programming language (https://go.dev/)"
    "ffplay" = "ffmpeg / ffplay (https://ffmpeg.org/)"
    "autohotkey" = "AutoHotkey v2 (https://www.autohotkey.com/)"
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
    Write-Host "`nPlease install them (e.g. using scoop: 'scoop install go ffmpeg autohotkey') and try again." -ForegroundColor Cyan
    exit 1
}

# 2. Build the Go binary
Write-Host "Building native Go binary (windows-tts.exe)..." -ForegroundColor Gray
go build -o "$repoDir\windows-tts.exe" .
if ($LASTEXITCODE -ne 0) {
    Write-Error "Failed to build windows-tts.exe"
    exit 1
}

# 3. Install binary to user PATH (WindowsApps)
$installTarget = "$env:LOCALAPPDATA\Microsoft\WindowsApps\windows-tts.exe"
Write-Host "Installing executable to: $installTarget" -ForegroundColor Gray
Copy-Item -Path "$repoDir\windows-tts.exe" -Destination $installTarget -Force

# 4. Create Windows Startup shortcut
$startupFolder = "$env:APPDATA\Microsoft\Windows\Start Menu\Programs\Startup"
$shortcutPath = "$startupFolder\GlobalTTS.ahk.lnk"

Write-Host "Creating startup shortcut at: $shortcutPath" -ForegroundColor Gray
$sh = New-Object -ComObject WScript.Shell
$lnk = $sh.CreateShortcut($shortcutPath)
$lnk.TargetPath = "$repoDir\GlobalTTS.ahk"
$lnk.WorkingDirectory = $repoDir
$lnk.Save()

# 5. Terminate any old instances and launch the new script
Write-Host "Restarting AutoHotkey script..." -ForegroundColor Green
Get-Process -Name AutoHotkey* -ErrorAction SilentlyContinue | ForEach-Object { Stop-Process $_ -Force }
Start-Process -FilePath "autohotkey.exe" -ArgumentList "$repoDir\GlobalTTS.ahk" -WorkingDirectory $repoDir

Write-Host "Installation complete! Try selecting some text and pressing the AppsKey (Menu key)." -ForegroundColor Green
