#Requires AutoHotkey v2.0

; Global TTS Reader (Fully Native Windows Implementation)
; Uses explicit hotkey definitions to ensure native functions are suppressed.

; 1. Standard Read
$AppsKey::
{
    HandleTTS(false)
}

; 2. Force Read (Ctrl + AppsKey)
$^AppsKey::
{
    HandleTTS(true)
}

; 3. Stop (Shift + AppsKey)
$+AppsKey::
{
    StopTTS()
}

HandleTTS(force)
{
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
    if ClipWait(0.3)
    {
        selectedText := A_Clipboard
    }
    else if (lastClipboardText != "")
    {
        selectedText := lastClipboardText
    }
    
    A_Clipboard := oldClipboard
    
    if (selectedText = "")
    {
        return
    }
    
    tempFile := A_Temp . "\tts_input.txt"
    try {
        if FileExist(tempFile)
            FileDelete(tempFile)
        FileAppend(selectedText, tempFile, "UTF-8")
    } catch Error as e {
        return
    }

    ToolTip("Reading AI voice...")
    SetTimer () => ToolTip(), -2000

    try {
        ; Launch the globally installed windows-tts CLI tool natively (fast startup)
        Run('windows-tts "' . tempFile . '"', , "Hide")
    } catch Error as e {
        ToolTip("Error starting TTS: " . e.Message)
        SetTimer () => ToolTip(), -3000
    }
    
    ; Wait for key release to prevent menu "leakage"
    KeyWait("AppsKey")
}

StopTTS()
{
    try {
        Run("taskkill /F /IM ffplay.exe", , "Hide")
        ToolTip("Stopped TTS")
        SetTimer () => ToolTip(), -1000
    } catch Error as e {
        ; Ignore errors if taskkill fails
    }
    KeyWait("AppsKey")
}
