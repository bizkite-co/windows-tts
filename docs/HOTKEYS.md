# Global hotkeys map (Keychron Mac keycaps)

## Empirical Keychron map (this machine — Windows mode)

Do **not** assume Mac-layout legends. On this board:

| Keycap | What Windows actually receives | Evidence |
|--------|--------------------------------|----------|
| **Control** | Ctrl | normal |
| **Left Option** | **Win** | alone opens **Start menu** |
| **Command ⌘** | **Alt** (likely) | Control+Command+R matched old ShareX Ctrl+Alt+R |
| **Right Option** | **RAlt** | TTS `$RAlt` works |

So **Control+Option+R** = **Ctrl+Win+R**, not Ctrl+Alt+R.

## windows-tts (`~/repos/windows-tts/GlobalTTS.ahk`)

| Action | Keys |
|--------|------|
| Read (stop current first) | **Right-Option** (RAlt) |
| Stop | **Shift+Right-Option** |
| Force read | Ctrl+AppsKey (Windows boards) |
| Prev / next sentence | Control+Option+[ / ] |
| AppsKey family | still on Windows boards with Menu key |

**Removed:** Control+Command+S / Shift+S family (false-negative rabbit hole)

## youtube-region-guide (`~/repos/snipping-tool/src/youtube_region_guide.ahk`)

| Action | Keys |
|--------|------|
| Resize max aspect (16:9) | **Control+Command+1 / 2 / 3** (or Control+Option+1/2/3) |
| Overlay framing guide | **Control+Option+Shift+1 / 2 / 3** |
| Dismiss overlay | Esc |

Resize uses preset **aspect only** (e.g. 16:9) and grows the window as large as
the work area allows — not locked to 1920×1080 / 2560×1440 pixel sizes.

### Broken / avoided chords

| Chord | Why |
|-------|-----|
| Control+Command+1 | OS RegisterHotKey TAKEN; falls through as Ctrl+1 → Terminal tab |
| Control+Command+S (plain #^s) | OS TAKEN; fixed via #HotIf |
| Control+Command+T | Removed (user preference); was PowerToys AlwaysOnTop before |
| Shift+Command+1..9 | Windows moves window to taskbar slot N |

## Start / stop listeners

```powershell
start-tts   # restarts GlobalTTS + youtube_region_guide only
```

Repo paths (git):
- `C:\Users\xgenx\repos\windows-tts`
- `C:\Users\xgenx\repos\snipping-tool`
- Dotfiles: `C:\Users\xgenx\.config` (powershell bin, windows-terminal settings)
