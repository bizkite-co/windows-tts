# Global hotkeys map (Keychron Mac keycaps)

Physical map: **Control**=Ctrl · **Option**=Alt · **Command ⌘**=Win

## windows-tts (`~/repos/windows-tts/GlobalTTS.ahk`)

| Action | Keys |
|--------|------|
| Read | Control+Command+S |
| Read (alt) | Control+Option+S |
| Force read | Control+Option+Y |
| Stop | Control+Option+Backspace |
| Prev / next sentence | Control+Option+[ / ] |
| AppsKey family | (Windows boards with Menu key) |

## youtube-region-guide (`~/repos/snipping-tool/src/youtube_region_guide.ahk`)

| Action | Keys |
|--------|------|
| Resize ~1080p / 720p / 1440p | **Control+Option+1 / 2 / 3** |
| Overlay 1080 / 720 / 1440 | **Control+Option+Shift+1 / 2 / 3** |
| Dismiss overlay | Esc |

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
