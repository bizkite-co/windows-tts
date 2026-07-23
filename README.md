# Windows Text-to-Speech (TTS) Reader (Go Edition)

An ultra-lightweight, zero-latency, and highly portable text-to-speech reader for Windows built natively in Go. It streams text directly to high-quality Microsoft Edge neural voices using a keyboard shortcut with zero runtime interpreter overhead.

## Features
* **Native Single Binary:** Written in Go for instant execution (< 2ms startup time). No Python interpreter, `uv`, or virtual environments required.
* **Sentence-Level Navigation:** Jump backward or forward sentence-by-sentence on the fly during active playback via keyboard shortcuts.
* **Zero-Latency Streaming:** Streams audio chunks directly to `ffplay`'s stdin as they download from Microsoft Edge TTS.
* **Piped STDIN & File Support:** Read text from positional arguments, files, or UNIX/PowerShell piped input (`cat file.txt | windows-tts`).
* **Automatic Markdown Normalization:** Cleans Markdown syntax (`#`, `[link](url)`, `**bold**`, ` ``` `, etc.) for natural verbal interpretation without reading raw syntax symbols.
* **Smart Clipboard Fallback:** Reads selected text. If no text is selected (such as in TUIs that copy-on-select and immediately clear selection), it reads the last item copied to the clipboard.
* **Local Audio Caching:** Automatically caches spoken passages as MP3s locally. Subsequent reads of identical text play instantly from cache.
* **Persistent Background Execution:** AutoHotKey hotkey listener starts automatically with Windows.

## Hotkeys
* **`AppsKey` (Menu key):** Reads the selected text or fallback clipboard item.
* **`Ctrl + AppsKey`:** Force-confirm prompts (sends `y`), copies, and reads.
* **`Shift + AppsKey`:** Stops playback immediately.
* **`Alt + AppsKey`:** Rewinds playback by 1 sentence.
* **`Alt + Shift + AppsKey`:** Skips forward by 1 sentence.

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

## Installation & Updates

### Option 1: Built-in Self-Updater (Recommended)
Once installed, update `windows-tts` anytime directly from the command line:
```powershell
windows-tts --update
# or shorthand:
windows-tts -u
```

### Option 2: PowerShell One-Liner (Fresh Install / Update)
Run this command from PowerShell to clone/update and install automatically:
```powershell
Set-ExecutionPolicy Bypass -Scope Process -Force
.\install.ps1
```

### Option 3: Developer Tool Managers

#### **Mise**
`mise` supports `windows-tts` natively via GitHub Releases (no account or package registry submission required):
```bash
# Install / use via mise
mise use github-release:bizkite-co/windows-tts

# Update with mise
mise update
```

#### **WinGet (Windows Package Manager)**
```powershell
# Install via WinGet
winget install bizkite.windows-tts

# Update via WinGet
winget upgrade bizkite.windows-tts
```

#### **Scoop**
```powershell
# Install via Scoop
scoop bucket add windows-tts https://github.com/bizkite-co/windows-tts
scoop install windows-tts

# Update via Scoop
scoop update windows-tts
```

## CLI Usage
```powershell
# Read literal text
windows-tts "Hello world"

# Read from file
windows-tts C:\path\to\document.txt

# Read from piped stdin
Get-Content document.txt | windows-tts

# Live playback navigation controls (communicates with active session)
windows-tts --prev   # Skip back 1 sentence
windows-tts --next   # Skip forward 1 sentence
windows-tts --stop   # Stop active playback

# Self-updater
windows-tts --update # Download and install latest release
```

## Logs & Performance
Metrics (including cache hit/miss status, character count, time to first byte, and stream duration) are stored in standard OS AppData/Cache locations:
* **Windows:** `%LOCALAPPDATA%\windows-tts\debug.log` (audio cache in `%LOCALAPPDATA%\windows-tts\audio_cache\`)
* **Linux / macOS:** `~/.cache/windows-tts/debug.log` (audio cache in `~/.cache/windows-tts/audio_cache/`)
