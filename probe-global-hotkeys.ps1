#Requires -Version 5.1
<#
.SYNOPSIS
  Probe which global hotkey chords are already taken via the Win32 RegisterHotKey API.

.DESCRIPTION
  Windows does NOT maintain a browsable registry (or API) of "all global hotkeys".

  What exists:
    1. RegisterHotKey  — OS-level exclusive slots. If RegisterHotKey fails, SOMETHING
       already claimed that chord this way. We can detect TAKEN vs FREE by probing.
       We cannot learn *which* process owns it from a supported API.
    2. Low-level keyboard hooks (AutoHotkey, many capture tools) — invisible to (1).
       They steal keys without RegisterHotKey, so they never show as TAKEN here.
    3. App config files — ShareX, Windows Terminal, PowerToys, our own scripts.
       inventory-hotkeys.ps1 aggregates those.

  This script does (1). Use inventory-hotkeys.ps1 for (3). Together they are the
  best practical map; there is no complete authoritative list on Windows.

.EXAMPLE
  pwsh -File probe-global-hotkeys.ps1
  pwsh -File probe-global-hotkeys.ps1 -Letters T,S,R,Y,V -AlsoFunctionKeys
#>

param(
    [char[]]$Letters = @('T','S','R','Y','V','Q','W','E','A','D','F','G','Z','X','C','B'),
    [switch]$AlsoFunctionKeys,
    [switch]$AlsoMediaish,
    [switch]$Json
)

$ErrorActionPreference = "Stop"

Add-Type -Namespace Win32 -Name HotkeyProbe -MemberDefinition @"
[System.Runtime.InteropServices.DllImport("user32.dll", SetLastError=true)]
public static extern bool RegisterHotKey(System.IntPtr hWnd, int id, uint fsModifiers, uint vk);

[System.Runtime.InteropServices.DllImport("user32.dll", SetLastError=true)]
public static extern bool UnregisterHotKey(System.IntPtr hWnd, int id);
"@ -ErrorAction SilentlyContinue

# MOD_* flags (winuser.h)
$MOD_ALT     = 0x0001
$MOD_CONTROL = 0x0002
$MOD_SHIFT   = 0x0004
$MOD_WIN     = 0x0008
# MOD_NOREPEAT = 0x4000  — skip; we want conflict detection only

function Get-ModLabel([uint32]$mod) {
    $parts = @()
    if ($mod -band $MOD_CONTROL) { $parts += "Ctrl" }
    if ($mod -band $MOD_ALT)     { $parts += "Alt" }
    if ($mod -band $MOD_SHIFT)   { $parts += "Shift" }
    if ($mod -band $MOD_WIN)     { $parts += "Win" }
    if ($parts.Count -eq 0) { return "(none)" }
    return ($parts -join "+")
}

function Test-HotkeySlot {
    param(
        [uint32]$Modifiers,
        [uint32]$Vk,
        [string]$Label
    )
    # id must be unique per call in this process; recycle after unregister
    $id = 1
    $ok = [Win32.HotkeyProbe]::RegisterHotKey([IntPtr]::Zero, $id, $Modifiers, $Vk)
    if ($ok) {
        [void][Win32.HotkeyProbe]::UnregisterHotKey([IntPtr]::Zero, $id)
        return [pscustomobject]@{ Chord = $Label; Status = "FREE"; Vk = ("0x{0:X2}" -f $Vk); Modifiers = ("0x{0:X}" -f $Modifiers) }
    } else {
        $err = [Runtime.InteropServices.Marshal]::GetLastWin32Error()
        return [pscustomobject]@{ Chord = $Label; Status = "TAKEN"; Vk = ("0x{0:X2}" -f $Vk); Modifiers = ("0x{0:X}" -f $Modifiers); Win32Error = $err }
    }
}

# Modifier combinations worth testing (global app territory)
$modSets = @(
    @{ m = ($MOD_CONTROL -bor $MOD_ALT -bor $MOD_SHIFT); name = "Ctrl+Alt+Shift" },
    @{ m = ($MOD_CONTROL -bor $MOD_SHIFT);               name = "Ctrl+Shift" },
    @{ m = ($MOD_CONTROL -bor $MOD_ALT);                 name = "Ctrl+Alt" },
    @{ m = ($MOD_ALT -bor $MOD_SHIFT);                   name = "Alt+Shift" },
    @{ m = ($MOD_CONTROL -bor $MOD_WIN);                 name = "Ctrl+Win" },
    @{ m = ($MOD_CONTROL -bor $MOD_SHIFT -bor $MOD_WIN); name = "Ctrl+Shift+Win" },
    @{ m = ($MOD_CONTROL -bor $MOD_ALT -bor $MOD_WIN);   name = "Ctrl+Alt+Win" },
    @{ m = ($MOD_ALT -bor $MOD_WIN);                     name = "Alt+Win" },
    @{ m = ($MOD_SHIFT -bor $MOD_WIN);                   name = "Shift+Win" }
)

# Virtual-key codes for letters A-Z are the ASCII uppercase codes
$vkList = @()
foreach ($ch in $Letters) {
    $u = [char]::ToUpperInvariant($ch)
    if ($u -ge 'A' -and $u -le 'Z') {
        $vkList += @{ vk = [int][char]$u; name = [string]$u }
    }
}

# Extra keys often used for tools
$extras = @(
    @{ vk = 0x20; name = "Space" },
    @{ vk = 0x0D; name = "Enter" },
    @{ vk = 0x08; name = "Backspace" },
    @{ vk = 0x1B; name = "Esc" },
    @{ vk = 0x09; name = "Tab" },
    @{ vk = 0xDB; name = "[" },   # VK_OEM_4
    @{ vk = 0xDD; name = "]" },   # VK_OEM_6
    @{ vk = 0xBC; name = "," },   # VK_OEM_COMMA
    @{ vk = 0xBE; name = "." },   # VK_OEM_PERIOD
    @{ vk = 0xC0; name = "OemTilde" },  # VK_OEM_3 (backtick/tilde key)
    @{ vk = 0x2C; name = "PrintScreen" },
    @{ vk = 0x2D; name = "Insert" },
    @{ vk = 0x2E; name = "Delete" },
    @{ vk = 0x24; name = "Home" },
    @{ vk = 0x23; name = "End" },
    @{ vk = 0x21; name = "PageUp" },
    @{ vk = 0x22; name = "PageDown" },
    @{ vk = 0x13; name = "Pause" }
)
$vkList += $extras

if ($AlsoFunctionKeys) {
    for ($i = 1; $i -le 12; $i++) {
        $vkList += @{ vk = 0x6F + $i; name = "F$i" }  # VK_F1 = 0x70
    }
}

if ($AlsoMediaish) {
    $vkList += @(
        @{ vk = 0xAD; name = "VolumeMute" },
        @{ vk = 0xB3; name = "MediaPlayPause" }
    )
}

$results = New-Object System.Collections.Generic.List[object]
$idCounter = 0

foreach ($mod in $modSets) {
    foreach ($key in $vkList) {
        $label = "{0}+{1}" -f $mod.name, $key.name
        # unique id per attempt (some Windows builds care)
        $script:idCounter++
        $id = $script:idCounter
        $ok = [Win32.HotkeyProbe]::RegisterHotKey([IntPtr]::Zero, $id, [uint32]$mod.m, [uint32]$key.vk)
        if ($ok) {
            [void][Win32.HotkeyProbe]::UnregisterHotKey([IntPtr]::Zero, $id)
            $results.Add([pscustomobject]@{ Chord = $label; Status = "FREE" }) | Out-Null
        } else {
            $results.Add([pscustomobject]@{
                Chord = $label
                Status = "TAKEN"
                Win32Error = [Runtime.InteropServices.Marshal]::GetLastWin32Error()
            }) | Out-Null
        }
    }
}

# Also probe bare AppsKey-ish / F-keys without modifiers (less useful, but cheap)
foreach ($key in @(
    @{ vk = 0x5D; name = "AppsKey" },
    @{ vk = 0x70; name = "F1" },
    @{ vk = 0x73; name = "F4" },
    @{ vk = 0x77; name = "F8" },
    @{ vk = 0x7A; name = "F11" },
    @{ vk = 0x7B; name = "F12" }
)) {
    $idCounter++
    $ok = [Win32.HotkeyProbe]::RegisterHotKey([IntPtr]::Zero, $idCounter, [uint32]0, [uint32]$key.vk)
    if ($ok) {
        [void][Win32.HotkeyProbe]::UnregisterHotKey([IntPtr]::Zero, $idCounter)
        $results.Add([pscustomobject]@{ Chord = $key.name; Status = "FREE" }) | Out-Null
    } else {
        $results.Add([pscustomobject]@{ Chord = $key.name; Status = "TAKEN"; Win32Error = [Runtime.InteropServices.Marshal]::GetLastWin32Error() }) | Out-Null
    }
}

if ($Json) {
    $results | ConvertTo-Json -Depth 3
    exit 0
}

Write-Host ""
Write-Host "=== RegisterHotKey probe (OS exclusive slots only) ===" -ForegroundColor Cyan
Write-Host "TAKEN  = another process already called RegisterHotKey for this chord." -ForegroundColor DarkGray
Write-Host "FREE   = the OS slot is free. A hook-based app (AHK, some tools) can STILL steal it." -ForegroundColor DarkGray
Write-Host "Windows has no registry dump of all global hotkeys. This is as complete as the OS allows." -ForegroundColor DarkGray
Write-Host ""

$taken = @($results | Where-Object Status -eq "TAKEN")
$free  = @($results | Where-Object Status -eq "FREE")

Write-Host ("Probed {0} chords: {1} TAKEN, {2} FREE" -f $results.Count, $taken.Count, $free.Count) -ForegroundColor Yellow
Write-Host ""

Write-Host "## TAKEN (RegisterHotKey)" -ForegroundColor Red
if ($taken.Count -eq 0) {
    Write-Host "  (none in this probe set)"
} else {
    $taken | Sort-Object Chord | ForEach-Object {
        Write-Host ("  {0}" -f $_.Chord)
    }
}

Write-Host ""
Write-Host "## Suggested FREE chords for tools (Ctrl+Alt+Shift + letter)" -ForegroundColor Green
$free |
    Where-Object { $_.Chord -like "Ctrl+Alt+Shift+*" -and $_.Chord.Length -le 20 } |
    Sort-Object Chord |
    Select-Object -First 40 |
    ForEach-Object { Write-Host ("  {0}" -f $_.Chord) }

Write-Host ""
Write-Host "## Focus candidates for windows-tts" -ForegroundColor Cyan
$focus = @(
    "Ctrl+Alt+Shift+T",
    "Ctrl+Alt+Shift+S",
    "Ctrl+Alt+Shift+Y",
    "Ctrl+Alt+Shift+V",
    "Ctrl+Alt+Shift+G",
    "Ctrl+Shift+Win+T",
    "Ctrl+Alt+Win+T",
    "Ctrl+Alt+Shift+F9",
    "AppsKey",
    "F8",
    "Pause"
)
foreach ($c in $focus) {
    $row = $results | Where-Object Chord -eq $c | Select-Object -First 1
    if (-not $row) {
        # F9 under Ctrl+Alt+Shift needs AlsoFunctionKeys — probe ad-hoc
        if ($c -eq "Ctrl+Alt+Shift+F9") {
            $idCounter++
            $ok = [Win32.HotkeyProbe]::RegisterHotKey([IntPtr]::Zero, $idCounter, [uint32]($MOD_CONTROL -bor $MOD_ALT -bor $MOD_SHIFT), [uint32]0x78)
            if ($ok) {
                [void][Win32.HotkeyProbe]::UnregisterHotKey([IntPtr]::Zero, $idCounter)
                Write-Host ("  FREE   {0}" -f $c) -ForegroundColor Green
            } else {
                Write-Host ("  TAKEN  {0}" -f $c) -ForegroundColor Red
            }
            continue
        }
        Write-Host ("  ?      {0}  (not in this probe set)" -f $c) -ForegroundColor DarkGray
        continue
    }
    $color = if ($row.Status -eq "FREE") { "Green" } else { "Red" }
    Write-Host ("  {0,-6} {1}" -f $row.Status, $c) -ForegroundColor $color
}

Write-Host ""
Write-Host "Next: pwsh -File inventory-hotkeys.ps1   # config-file inventory (ShareX, WT, …)" -ForegroundColor DarkGray
Write-Host "Note: AutoHotkey and hook-based apps do not appear as TAKEN here." -ForegroundColor DarkGray
