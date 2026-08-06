#Requires AutoHotkey v2.0
#SingleInstance Force
Persistent

; Global TTS Reader hotkey listener
;
; WHO USES WHAT (this machine):
;   ShareX.exe     — RegisterHotKey for capture/record (NOT AutoHotkey)
;   sharex-sync    — Python UI; SendInput's ShareX hotkeys; does not own capture keys
;   GlobalTTS.ahk  — THIS script (AutoHotkey) for windows-tts only
;   youtube_region_guide.ahk — separate AHK (Win+Shift+1/2/3/y/…)
;
; KEYCHRON / MAC KEYCAPS (user has no key labeled "Windows"):
;   Control  → Ctrl
;   Option   → Alt
;   Command ⌘ → Win   ← Command IS the Windows key
;
; ShareX DO NOT TOUCH: Ctrl+Alt+R / W / X / P, Ctrl+PrintScreen, Shift(+Ctrl)+PrintScreen

; ── Visible tray (proof the script is alive) ─────────────────────────────────
A_IconTip := "windows-tts  |  Read: Ctrl+Win+S  (Control+Command+S)"
tray := A_TrayMenu
tray.Delete()
tray.Add("Read selection / clipboard now", (*) => HandleTTS(false))
tray.Add("Force read", (*) => HandleTTS(true))
tray.Add("Stop TTS", (*) => StopTTS())
tray.Add()
tray.Add("Show bindings", (*) => ShowBindings())
tray.Add("Key probe (what am I pressing?)", (*) => StartKeyProbe())
tray.Add("Reload script", (*) => Reload())
tray.Add("Exit", (*) => ExitApp())
tray.Default := "Read selection / clipboard now"

statusDir := EnvGet("LOCALAPPDATA") "\windows-tts"
DirCreate(statusDir)
try FileDelete(statusDir "\hotkey-listener.status")
FileAppend(
    "running`n"
    "pid=" ProcessExist() "`n"
    "started=" A_Now "`n"
    "script=" A_ScriptFullPath "`n"
    "read=Ctrl+Win+S (HotIf) | Ctrl+Alt+S | AppsKey`n",
    statusDir "\hotkey-listener.status",
    "UTF-8"
)

TrayTip(
    "Read: Control+Command+S`n"
    "Stop: Control+Option+Backspace",
    "windows-tts hotkeys ACTIVE",
    "Iconi"
)
SetTimer(() => TrayTip(), -5000)

ShowBindings()
{
    MsgBox(
        "windows-tts hotkeys`n`n"
        "Keychron:`n"
        "  Control+Command+S         Read  (= Ctrl+Win+S)`n"
        "  Control+Option+S          Read  (= Ctrl+Alt+S)`n"
        "  Control+Option+Y          Force read`n"
        "  Control+Option+Backspace  Stop`n"
        "  Control+Option+[ / ]      Prev / Next`n`n"
        "Windows keyboard: AppsKey family`n`n"
        "ShareX R/W/X/P + PrintScreen: untouched.",
        "windows-tts bindings",
        "Iconi"
    )
}

; ── Key probe: InputHook for 10s (does not bind every letter permanently) ────
global g_probeHook := 0

StartKeyProbe()
{
    global g_probeHook
    if (g_probeHook) {
        try g_probeHook.Stop()
        g_probeHook := 0
    }
    ToolTip("KEY PROBE ON — press chords for 10s`nOption should report as Alt; Command as Win")
    ih := InputHook("L0 T10")
    ih.KeyOpt("{All}", "N")
    ih.OnKeyDown := KeyProbeOnKeyDown
    ih.OnEnd := (*) => (ToolTip("KEY PROBE OFF"), SetTimer(() => ToolTip(), -1200))
    g_probeHook := ih
    ih.Start()
}

KeyProbeOnKeyDown(ih, vk, sc)
{
    mods := ""
    if GetKeyState("Ctrl", "P")
        mods .= "Ctrl+"
    if GetKeyState("Alt", "P")
        mods .= "Alt+"
    if GetKeyState("Shift", "P")
        mods .= "Shift+"
    if GetKeyState("LWin", "P") || GetKeyState("RWin", "P")
        mods .= "Win+"
    name := GetKeyName(Format("vk{:x}", vk))
    ToolTip("AHK saw: " mods name "`n(Option→Alt, Command→Win)")
}

; ── Primary: AppsKey ─────────────────────────────────────────────────────────

$AppsKey:: HandleTTS(false)
$^AppsKey:: HandleTTS(true)
$+AppsKey:: StopTTS()
$!AppsKey:: NavTTS("--prev", "Rewinding sentence...")
$!+AppsKey:: NavTTS("--next", "Skipping sentence...")

; ── Alternate: Keychron Mac keycaps ──────────────────────────────────────────
; Option → Alt, Command(⌘) → Win.
; Leave ShareX alone: Ctrl+Alt+R / W / X / P, PrintScreen family.
; Ctrl+Cmd+T removed (user kept Ctrl+Cmd+S only).

; Force — Control+Option+Y
$^!y:: HandleTTS(true)

; Stop — Control+Option+Backspace
$^!Backspace:: StopTTS()

; Prev / Next — Control+Option+[ / ]
$^!SC01A:: NavTTS("--prev", "Rewinding sentence...")  ; [
$^!SC01B:: NavTTS("--next", "Skipping sentence...")   ; ]

; ── Control+Command+S (speak) ────────────────────────────────────────────────
; $#^s does NOT work: OS has RegisterHotKey on Ctrl+Win+S (TAKEN). Capture S
; while Ctrl+Win are held instead (#HotIf).

#HotIf GetKeyState("Ctrl", "P") && (GetKeyState("LWin", "P") || GetKeyState("RWin", "P"))
*s:: {
    HandleTTS(false)
}
#HotIf

; Control+Option+S (Ctrl+Alt+S)
$^!s:: HandleTTS(false)

; ── Helpers ──────────────────────────────────────────────────────────────────

WaitTriggerKey()
{
    key := RegExReplace(A_ThisHotkey, "[$~*!^+#<>]+")
    if (key != "")
        KeyWait(key)
}

NavTTS(flag, msg)
{
    try {
        Run('windows-tts ' . flag, , "Hide")
        ToolTip(msg)
        SetTimer(() => ToolTip(), -1000)
    } catch Error as e {
        ; Ignore
    }
}

HandleTTS(force)
{
    ToolTip(force ? "TTS: force-read…" : "TTS: read…")
    SetTimer(() => ToolTip(), -1500)

    lastClipboardText := A_Clipboard
    oldClipboard := ClipboardAll()
    A_Clipboard := ""

    if (force) {
        Send("y")
        Sleep(50)
        Send("^c")
    } else {
        SendEvent("^c")
    }

    selectedText := ""
    if ClipWait(0.3) {
        selectedText := A_Clipboard
    }

    ; Prefer non-empty selection; else fall back to pre-hotkey clipboard.
    if (selectedText = "" && lastClipboardText != "") {
        selectedText := lastClipboardText
    }

    A_Clipboard := oldClipboard

    if (selectedText = "") {
        ToolTip("TTS: nothing to read (select text or copy first)")
        SetTimer(() => ToolTip(), -2500)
        WaitTriggerKey()
        return
    }

    tempFile := A_Temp "\tts_input.txt"
    try {
        if FileExist(tempFile)
            FileDelete(tempFile)
        FileAppend(selectedText, tempFile, "UTF-8")
    } catch Error as e {
        ToolTip("TTS: failed to write temp file")
        SetTimer(() => ToolTip(), -2500)
        WaitTriggerKey()
        return
    }

    ToolTip("Reading AI voice…")
    SetTimer(() => ToolTip(), -2000)

    try {
        Run('windows-tts "' tempFile '"', , "Hide")
    } catch Error as e {
        ToolTip("Error starting TTS: " e.Message)
        SetTimer(() => ToolTip(), -3000)
    }

    WaitTriggerKey()
}

StopTTS()
{
    try {
        Run("windows-tts --stop", , "Hide")
        Run("taskkill /F /IM ffplay.exe", , "Hide")
        ToolTip("Stopped TTS")
        SetTimer(() => ToolTip(), -1000)
    } catch Error as e {
        ; Ignore
    }
    WaitTriggerKey()
}
