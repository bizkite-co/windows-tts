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

### Who owns which keys?

| Component | Technology | Owns hotkeys? |
| --- | --- | --- |
| **ShareX.exe** | `RegisterHotKey` | **Yes** — region/record/pause/stop (do not steal these) |
| **sharex-sync** | Python | **No** — only SendInput’s ShareX’s chords; “Sharex-sync (cropped)” is post-capture naming |
| **GlobalTTS.ahk** | AutoHotkey | **Yes** — windows-tts read/stop/nav only |
| **windows-tts.exe** | Go | **No** — playback engine; no global keys |

### Keychron Mac keycaps → Windows

| Keycap | Usually becomes |
| --- | --- |
| **Control** | Ctrl |
| **Option** | **Alt** (not Win) |
| **Command (⌘)** | **Win** |

So **Control+Option+T** = `Ctrl+Alt+T`.  
**Control+Command+Enter** = `Ctrl+Win+Enter` = Narrator (we disable that launch shortcut on install/start).

### Bindings

| Action | Windows keyboard | Keychron (Mac keycaps) |
| --- | --- | --- |
| **Read** (selection, else clipboard) | `AppsKey` | **`Control+Option+T`** |
| **Force read** | `Ctrl+AppsKey` | **`Control+Option+Y`** |
| **Stop** | `Shift+AppsKey` | **`Control+Option+Backspace`** |
| **Previous** sentence | `Alt+AppsKey` | **`Control+Option+[`** |
| **Next** sentence | `Alt+Shift+AppsKey` | **`Control+Option+]`** |

**Left alone for ShareX:** `Ctrl+Alt+R` / `W` / `X` / `P`, `Ctrl+PrintScreen`, `Shift(+Ctrl)+PrintScreen`.

* Green **H** tray icon = listener running. Right-click → **Read…** tests TTS with no hotkey; **Key probe** shows what AHK receives.
* `start-tts.ps1` **verifies** `AutoHotkey64` is running after launch.

### Inventory existing hotkeys (stop guessing)

Windows does **not** publish a complete list of global hotkeys in the registry or via a supported API.
Apps claim chords in two different ways:

| Mechanism | Visible how? |
| --- | --- |
| `RegisterHotKey` (ShareX, many native apps) | Probe with `probe-global-hotkeys.ps1` — OS returns TAKEN/FREE, **not** which process |
| Low-level keyboard hook (AutoHotkey, some tools) | **Not enumerable** — only found in that app’s config/script |

```powershell
cd C:\Users\xgenx\repos\windows-tts

# 1) OS exclusive slots (RegisterHotKey) — TAKEN vs FREE
pwsh -File .\probe-global-hotkeys.ps1 -AlsoFunctionKeys

# 2) Known app configs (ShareX, WT, PowerToys, AHK scripts) + is listener running?
pwsh -File .\inventory-hotkeys.ps1
```

Third-party tools (e.g. Hotkey Screener / Hotkey Commander) use similar probing or undocumented internals; still cannot list every hook-based grabber.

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
