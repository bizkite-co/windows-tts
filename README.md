# Windows Text-to-Speech (TTS) Reader (Go Edition)

A ultra-lightweight, zero-latency, and highly portable text-to-speech reader for Windows built natively in Go. It streams text directly to high-quality Microsoft Edge neural voices using a keyboard shortcut with zero runtime interpreter overhead.

## Features
* **Native Single Binary:** Written in Go for instant execution (< 2ms startup time). No Python interpreter, `uv`, or virtual environments required.
* **Zero-Latency Streaming:** Streams audio chunks directly to `ffplay`'s stdin as they download from Microsoft Edge TTS.
* **Smart Clipboard Fallback:** Reads selected text. If no text is selected (such as in TUIs that copy-on-select and immediately clear selection), it reads the last item copied to the clipboard.
* **Local Audio Caching:** Automatically caches spoken passages as MP3s locally. Subsequent reads of identical text play instantly from cache.
* **Persistent Background Execution:** AutoHotKey hotkey listener starts automatically with Windows.

## Hotkeys
* **`AppsKey` (Menu key):** Reads the selected text or fallback clipboard item.
* **`Ctrl + AppsKey`:** Force-confirm prompts (sends `y`), copies, and reads.
* **`Shift + AppsKey`:** Stops playback immediately.

*Note: The `AppsKey` is the Application/Menu key on the right side of most keyboards (showing a menu list icon).*

## Prerequisites
The following tools must be installed and available in your system `PATH`:
1. [Go](https://go.dev/) (v1.20+)
2. [AutoHotkey v2](https://www.autohotkey.com/)
3. [ffmpeg / ffplay](https://ffmpeg.org/) (for playing the audio stream)

You can install all prerequisites via **Scoop**:
```powershell
scoop install go ffmpeg autohotkey
```

## Installation
1. Clone or download this repository to your preferred local folder (e.g., `C:\Users\YourUsername\repos\windows-tts`).
2. Open PowerShell in the directory and run the installer:
   ```powershell
   Set-ExecutionPolicy Bypass -Scope Process -Force
   .\install.ps1
   ```

The installer will:
* Build the native `windows-tts.exe` binary.
* Copy `windows-tts.exe` into your user `%LOCALAPPDATA%\Microsoft\WindowsApps` directory (already in PATH).
* Set up a Windows Startup folder shortcut (`GlobalTTS.ahk.lnk`) to launch the listener on boot.
* Start the hotkey listener in the background.

## Logs & Performance
Metrics (including cache hit/miss status, character count, time to first byte, and stream duration) are logged locally:
* `~/.config/windows-tts/debug.log`
* Cached audio is stored in `~/.config/windows-tts/audio_cache/`
