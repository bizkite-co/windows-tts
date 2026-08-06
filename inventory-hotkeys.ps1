# inventory-hotkeys.ps1
# Lists hotkeys we can discover from local *configs* (not a complete OS map).
# For OS RegisterHotKey slots, also run:  pwsh -File probe-global-hotkeys.ps1
# Usage: pwsh -File inventory-hotkeys.ps1

$ErrorActionPreference = "Continue"
Write-Host "=== windows-tts hotkey inventory (config files + processes) ===" -ForegroundColor Cyan
Write-Host "This is NOT a complete OS-wide map. See probe-global-hotkeys.ps1 + README." -ForegroundColor DarkGray
Write-Host ""

# ── AutoHotkey listener status ───────────────────────────────────────────────
Write-Host "## AutoHotkey / windows-tts listener" -ForegroundColor Yellow
$ahk = Get-Process -Name AutoHotkey* -ErrorAction SilentlyContinue
if ($ahk) {
    $ahk | ForEach-Object {
        Write-Host ("  RUNNING  {0}  PID {1}  started {2}" -f $_.ProcessName, $_.Id, $_.StartTime) -ForegroundColor Green
        if ($_.Path) { Write-Host "           $($_.Path)" }
    }
} else {
    Write-Host "  NOT RUNNING  (hotkeys will never fire)" -ForegroundColor Red
}
$status = Join-Path $env:LOCALAPPDATA "windows-tts\hotkey-listener.status"
if (Test-Path $status) {
    Write-Host "  Status file:" -ForegroundColor DarkGray
    Get-Content $status | ForEach-Object { Write-Host "    $_" -ForegroundColor DarkGray }
} else {
    Write-Host "  No status file at $status" -ForegroundColor DarkGray
}
Write-Host ""

# ── windows-tts script bindings (from this repo) ─────────────────────────────
Write-Host "## windows-tts (GlobalTTS.ahk)" -ForegroundColor Yellow
Write-Host "  AppsKey                 Read"
Write-Host "  Ctrl+AppsKey            Force read"
Write-Host "  Shift+AppsKey           Stop"
Write-Host "  Alt+AppsKey             Prev sentence"
Write-Host "  Alt+Shift+AppsKey       Next sentence"
Write-Host "  Ctrl+Shift+Alt+T        Read (Keychron / Mac layout)"
Write-Host "  Ctrl+Shift+Alt+Y        Force read"
Write-Host "  Ctrl+Shift+Alt+Bksp     Stop"
Write-Host "  Ctrl+Shift+Alt+[        Prev sentence"
Write-Host "  Ctrl+Shift+Alt+]        Next sentence"
Write-Host ""

# ── ShareX ───────────────────────────────────────────────────────────────────
Write-Host "## ShareX" -ForegroundColor Yellow
$doc = [Environment]::GetFolderPath("MyDocuments")
$sharexHotkeys = Join-Path $doc "ShareX\HotkeysConfig.json"
if (Test-Path $sharexHotkeys) {
    try {
        $cfg = Get-Content $sharexHotkeys -Raw | ConvertFrom-Json
        foreach ($h in $cfg.Hotkeys) {
            $key = $h.HotkeyInfo.Hotkey
            if ($h.HotkeyInfo.Win) { $key = "$key, Win" }
            $desc = $h.TaskSettings.Description
            $job = $h.TaskSettings.Job
            Write-Host ("  {0,-40}  {1} ({2})" -f $key, $desc, $job)
        }
    } catch {
        Write-Host "  Failed to parse $sharexHotkeys : $_" -ForegroundColor Red
    }
} else {
    Write-Host "  Config not found at $sharexHotkeys"
}
$sx = Get-Process ShareX -ErrorAction SilentlyContinue
Write-Host ("  Process: {0}" -f ($(if ($sx) { "RUNNING PID $($sx.Id)" } else { "not running" })))
Write-Host ""

# ── Windows Terminal ─────────────────────────────────────────────────────────
Write-Host "## Windows Terminal (user keybindings)" -ForegroundColor Yellow
$wtCandidates = @(
    "$env:LOCALAPPDATA\Packages\Microsoft.WindowsTerminal_8wekyb3d8bbwe\LocalState\settings.json",
    "$env:LOCALAPPDATA\Packages\Microsoft.WindowsTerminalPreview_8wekyb3d8bbwe\LocalState\settings.json",
    "$env:USERPROFILE\.config\windows-terminal\settings.json"
)
$wtFile = $wtCandidates | Where-Object { Test-Path $_ } | Select-Object -First 1
if ($wtFile) {
    Write-Host "  Source: $wtFile" -ForegroundColor DarkGray
    try {
        $wt = Get-Content $wtFile -Raw | ConvertFrom-Json
        foreach ($b in $wt.keybindings) {
            Write-Host ("  {0,-40}  {1}" -f $b.keys, $b.id)
        }
    } catch {
        Write-Host "  Failed to parse WT settings: $_" -ForegroundColor Red
    }
} else {
    Write-Host "  settings.json not found"
}
Write-Host ""

# ── PowerToys ────────────────────────────────────────────────────────────────
Write-Host "## PowerToys" -ForegroundColor Yellow
$ptRun = "$env:LOCALAPPDATA\Microsoft\PowerToys\PowerToys Run\Settings\PowerToysRunSettings.json"
if (Test-Path $ptRun) {
    try {
        $r = Get-Content $ptRun -Raw | ConvertFrom-Json
        Write-Host ("  PowerToys Run activation: {0}" -f $r.Hotkey)
    } catch {
        Write-Host "  PowerToys Run: parse failed"
    }
} else {
    Write-Host "  PowerToys Run settings not found"
}
$ptKm = "$env:LOCALAPPDATA\Microsoft\PowerToys\Keyboard Manager\default.json"
if (Test-Path $ptKm) {
    $raw = Get-Content $ptKm -Raw
    if ($raw -match '"global":\s*\[\s*\]' -and $raw -match '"inProcess":\s*\[\s*\]') {
        Write-Host "  Keyboard Manager remaps: (none)"
    } else {
        Write-Host "  Keyboard Manager remaps: present — see $ptKm"
        Write-Host $raw
    }
}
Write-Host ""

# ── sharex-sync tracked defaults (source of truth for ShareX jobs) ───────────
Write-Host "## sharex-sync defaults (repos\sharex-sync)" -ForegroundColor Yellow
$sxDefaults = "C:\Users\xgenx\repos\sharex-sync\src\sharex_sync\defaults.py"
if (Test-Path $sxDefaults) {
    Select-String -Path $sxDefaults -Pattern '^\s*\("' | ForEach-Object {
        Write-Host ("  {0}" -f $_.Line.Trim().TrimEnd(','))
    }
    $sxProc = Get-Process -Name "sharex-sync" -ErrorAction SilentlyContinue
    Write-Host ("  Process: {0}" -f ($(if ($sxProc) { "RUNNING PID $($sxProc.Id -join ',')" } else { "not running" })))
    Write-Host "  Note: sharex-sync recctl does NOT RegisterHotKey; it SendInput's ShareX hotkeys." -ForegroundColor DarkGray
} else {
    Write-Host "  defaults.py not found"
}
Write-Host ""

# ── Other known AutoHotkey scripts ───────────────────────────────────────────
Write-Host "## Other AutoHotkey scripts (may not be running)" -ForegroundColor Yellow
$ahkScripts = @(
    "C:\Users\xgenx\repos\windows-tts\GlobalTTS.ahk",
    "C:\Users\xgenx\repos\snipping-tool\src\youtube_region_guide.ahk"
)
foreach ($s in $ahkScripts) {
    $exists = Test-Path $s
    Write-Host ("  {0}  {1}" -f ($(if ($exists) { "file" } else { "MISSING" }), $s))
    if ($exists) {
        Select-String -Path $s -Pattern '^[\$~*!^+#<>a-zA-Z0-9]+::' | ForEach-Object {
            Write-Host ("           hotkey line: {0}" -f $_.Line.Trim()) -ForegroundColor DarkGray
        }
    }
}
Write-Host ""

# ── Common Windows OS shortcuts (static reference) ───────────────────────────
Write-Host "## Common Windows shortcuts (avoid)" -ForegroundColor Yellow
@(
    @{ k = "Win+Shift+S"; d = "Snipping Tool / screenshot" },
    @{ k = "Win+Ctrl+Enter"; d = "Narrator" },
    @{ k = "Alt+F4"; d = "Close window" },
    @{ k = "Ctrl+F4"; d = "Close tab/document" },
    @{ k = "Ctrl+Shift+Esc"; d = "Task Manager" },
    @{ k = "Win+E"; d = "File Explorer" },
    @{ k = "Alt+Space"; d = "Window system menu (and often PowerToys Run if rebound)" }
) | ForEach-Object { Write-Host ("  {0,-40}  {1}" -f $_.k, $_.d) }

Write-Host ""
Write-Host "Done. Prefer chords that appear in NO config section AND show FREE in probe-global-hotkeys.ps1." -ForegroundColor Cyan
Write-Host "Hook-based apps (AutoHotkey `$hotkeys, some capture tools) can still steal FREE slots." -ForegroundColor DarkGray
