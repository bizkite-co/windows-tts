# Windows Text-to-Speech (TTS) Reader

A lightweight, zero-latency, and highly portable text-to-speech reader for Windows that runs completely natively (no WSL/Linux required!). It streams text directly to high-quality Microsoft Edge neural voices using a keyboard shortcut.

This project is packaged as a standard Python package, allowing it to be published to [PyPI](https://pypi.org/) and installed globally as a CLI tool.

## Features
* **Zero-Latency Streaming:** Plays audio immediately as it downloads rather than waiting for the entire text to process.
* **Smart Clipboard Fallback:** Plays selected text. If no text is selected (such as in TUIs that copy-on-select and immediately clear selection), it reads the last item copied to the clipboard.
* **Local Audio Caching:** Automatically caches spoken passages as MP3s locally. If you read the same text again, it plays instantly from cache.
* **Persistent Background Execution:** Starts automatically with Windows.
* **CI/CD Integrated:** Includes GitHub Actions for linting (Ruff, Mypy) and automated deployment to PyPI on tag creation.

## Hotkeys
* **`AppsKey` (Menu key):** Reads the selected text or fallback clipboard item.
* **`Ctrl + AppsKey`:** Force-confirm prompts (sends `y`), copies, and reads.
* **`Shift + AppsKey`:** Stops the reader immediately.

*Note: The `AppsKey` is the Application/Menu key on the right side of most keyboards (showing a menu list icon).*

## Prerequisites
The following tools must be installed and available in your system `PATH`:
1. [AutoHotkey v2](https://www.autohotkey.com/)
2. [ffmpeg / ffplay](https://ffmpeg.org/) (for playing the audio stream)
3. [uv](https://github.com/astral-sh/uv) (fast Python package manager)

You can install all three easily via **Scoop**:
```powershell
scoop install autohotkey ffmpeg uv
```

## Installation
1. Clone or download this repository to your preferred local folder (e.g., `C:\Users\YourUsername\repos\windows-tts`).
2. Open PowerShell in the directory and run the installer:
   ```powershell
   Set-ExecutionPolicy Bypass -Scope Process -Force
   .\install.ps1
   ```

The installer will:
* Check for requirements.
* Install the Python core engine globally as a CLI tool (`windows-tts`) using `uv tool install`.
* Set up a Windows Startup folder shortcut (`GlobalTTS.ahk.lnk`) to automatically run the listener on boot.
* Start the hotkey listener in the background.

## Logs & Performance
Logs (including cache hit/miss status, character count, time to first byte, and stream duration) are logged locally in:
* `~/.config/windows-tts/debug.log`
* Cached audio is stored in `~/.config/windows-tts/audio_cache/`
