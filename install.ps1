# install.ps1 - Installation script for Windows TTS Reader (Go Implementation)
# Run this from an elevated or user PowerShell prompt to configure the TTS script.

$repoDir = $PSScriptRoot
Write-Host "Setting up Windows TTS Reader in: $repoDir" -ForegroundColor Cyan

# 1. Check prerequisites
$prereqs = @{
    "go" = "Go programming language (https://go.dev/)"
    "ffplay" = "ffmpeg / ffplay (https://ffmpeg.org/)"
}

$missing = @()
foreach ($name in $prereqs.Keys) {
    if (-not (Get-Command $name -ErrorAction SilentlyContinue)) {
        $missing += $name
    }
}

# Resolve AutoHotkey v2 explicitly (do not rely on fragile .ahk file association)
$ahkCandidates = @(
    "$env:USERPROFILE\scoop\apps\autohotkey\current\v2\AutoHotkey64.exe",
    "$env:USERPROFILE\scoop\apps\autohotkey\2.0.19\v2\AutoHotkey64.exe",
    "$env:LOCALAPPDATA\Programs\AutoHotkey\v2\AutoHotkey64.exe",
    "C:\Program Files\AutoHotkey\v2\AutoHotkey64.exe"
)
$ahkExe = $ahkCandidates | Where-Object { Test-Path $_ } | Select-Object -First 1
if (-not $ahkExe) {
    $cmd = Get-Command autohotkey.exe -ErrorAction SilentlyContinue
    if ($cmd) { $ahkExe = $cmd.Source }
}
if (-not $ahkExe) {
    $missing += "autohotkey"
}

if ($missing.Count -gt 0) {
    Write-Error "The following prerequisites are missing from your PATH:"
    foreach ($item in $missing) {
        if ($item -eq "autohotkey") {
            Write-Host "  - autohotkey (AutoHotkey v2 — https://www.autohotkey.com/)" -ForegroundColor Yellow
        } else {
            Write-Host "  - $item (Download/Info: $($prereqs[$item]))" -ForegroundColor Yellow
        }
    }
    Write-Host "`nPlease install them (e.g. using scoop: 'scoop install go ffmpeg autohotkey') and try again." -ForegroundColor Cyan
    exit 1
}

Write-Host "Using AutoHotkey: $ahkExe" -ForegroundColor Gray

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

# 4. Create Windows Startup shortcut — target the EXE, not the .ahk file
$startupFolder = "$env:APPDATA\Microsoft\Windows\Start Menu\Programs\Startup"
$shortcutPath = "$startupFolder\GlobalTTS.lnk"
# Remove old fragile .ahk.lnk if present
$oldLnk = "$startupFolder\GlobalTTS.ahk.lnk"
if (Test-Path $oldLnk) { Remove-Item $oldLnk -Force }

Write-Host "Creating startup shortcut at: $shortcutPath" -ForegroundColor Gray
$sh = New-Object -ComObject WScript.Shell
$lnk = $sh.CreateShortcut($shortcutPath)
$lnk.TargetPath = $ahkExe
$lnk.Arguments = "`"$repoDir\GlobalTTS.ahk`""
$lnk.WorkingDirectory = $repoDir
$lnk.Description = "windows-tts GlobalTTS hotkey listener"
$lnk.Save()

# 5. Restart ONLY GlobalTTS (do not kill other AHK scripts e.g. youtube_region_guide)
Write-Host "Restarting GlobalTTS only..." -ForegroundColor Green
Get-CimInstance Win32_Process -Filter "Name = 'AutoHotkey64.exe'" -ErrorAction SilentlyContinue |
    Where-Object { $_.CommandLine -like "*GlobalTTS.ahk*" } |
    ForEach-Object { Stop-Process -Id $_.ProcessId -Force -ErrorAction SilentlyContinue }
Start-Sleep -Milliseconds 400
Start-Process -FilePath $ahkExe -ArgumentList "`"$repoDir\GlobalTTS.ahk`"" -WorkingDirectory $repoDir
Start-Sleep -Milliseconds 700

$running = Get-CimInstance Win32_Process -Filter "Name = 'AutoHotkey64.exe'" -ErrorAction SilentlyContinue |
    Where-Object { $_.CommandLine -like "*GlobalTTS.ahk*" }
if ($running) {
    Write-Host "OK: GlobalTTS running (PID $($running.ProcessId -join ', '))" -ForegroundColor Green
} else {
    Write-Error "GlobalTTS AutoHotkey did NOT stay running."
    exit 1
}

# Optional: YouTube region guide startup + ensure running
$ytScript = "C:\Users\xgenx\repos\snipping-tool\src\youtube_region_guide.ahk"
if (Test-Path $ytScript) {
    $ytLnk = Join-Path $startupFolder "YouTubeRegionGuide.lnk"
    $yl = $sh.CreateShortcut($ytLnk)
    $yl.TargetPath = $ahkExe
    $yl.Arguments = "`"$ytScript`""
    $yl.WorkingDirectory = Split-Path $ytScript
    $yl.Description = "YouTube region overlay / window resize hotkeys"
    $yl.Save()
    $ytRunning = Get-CimInstance Win32_Process -Filter "Name = 'AutoHotkey64.exe'" -ErrorAction SilentlyContinue |
        Where-Object { $_.CommandLine -like "*youtube_region_guide.ahk*" }
    if (-not $ytRunning) {
        Start-Process -FilePath $ahkExe -ArgumentList "`"$ytScript`"" -WorkingDirectory (Split-Path $ytScript)
        Write-Host "Started youtube_region_guide.ahk" -ForegroundColor Green
    }
}

# Disable Narrator launch chord (Ctrl+Win+Enter / Control+Command+Enter)
$nr = "HKCU:\Software\Microsoft\Narrator\NoRoam"
if (-not (Test-Path $nr)) { New-Item $nr -Force | Out-Null }
New-ItemProperty -Path $nr -Name "WinEnterLaunchEnabled" -Value 0 -PropertyType DWord -Force | Out-Null

Write-Host ""
Write-Host "Installation complete!" -ForegroundColor Green
Write-Host "  Read:  Control+Command+S   (= Ctrl+Win+S)" -ForegroundColor Cyan
Write-Host "  Stop:  Control+Option+Backspace" -ForegroundColor Cyan
Write-Host "  Narrator Win+Ctrl+Enter launch: disabled" -ForegroundColor DarkGray
