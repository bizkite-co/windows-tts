# Hotkey host (planned)

## Why

PowerToys Keyboard Manager cannot host multi-action tools (TTS, overlays, ShareX helpers) with a single process manager, conflict inventory, and TUI. We already have:

- `windows-tts` (Go) — TTS engine
- `GlobalTTS.ahk` — temporary hotkey glue
- `probe-global-hotkeys.ps1` / `inventory-hotkeys.ps1` — discovery
- Other AHK scripts (e.g. YouTube region guide) started ad hoc

Goal: one **CLI/TUI host** that registers global hotkeys, runs actions, and lists running/available modules.

## Non-goals (v1)

- Replace ShareX’s own record/capture hotkeys
- Full GUI settings app
- Linux/macOS parity

## Design sketch

```
hotkey-host.exe          # Go binary
  serve | tui            # long-running host + optional TUI
  list                   # modules + running state
  start <module>         # enable module hotkeys
  stop <module>
  probe                  # RegisterHotKey matrix (port of probe-global-hotkeys.ps1)
  inventory              # merge configs (ShareX, WT, PowerToys, modules)
```

### Modules (plugins)

Each module is a small YAML/JSON or Go-registered plugin:

```yaml
id: tts
hotkeys:
  read: "Ctrl+Alt+T"
  stop: "Ctrl+Alt+Backspace"
actions:
  read: { exec: ["windows-tts", "{{clipboard_or_selection}}"] }
  stop: { exec: ["windows-tts", "--stop"] }
```

v1 can hard-code modules (tts, youtube-region) before a plugin ABI.

### Hotkey backend (Windows)

Prefer **one** of:

1. **Go + `RegisterHotKey`** — matches ShareX; shows up in our probe; no AHK dependency for simple chords.
2. Keep **AHK as a thin driver** only where hooks are required (key remap, context-sensitive `#HotIf`).

Recommendation: **RegisterHotKey in Go** for TTS-style “press chord → run action”; reserve AHK for remaps.

### TUI

- Library: [bubbletea](https://github.com/charmbracelet/bubbletea) (or plain `list` CLI first)
- Screen: available modules, green check = running, key bindings, last error
- Windows only when needed (file pickers, overlays)

### Migration

1. Fix TTS chords in AHK (done: Ctrl+Alt+T).
2. Port TTS bindings into `hotkey-host serve`.
3. Fold YouTube region guide in as a module.
4. Deprecate loose Startup `.lnk` → one host at login.

## Open decisions

- Repo: grow `windows-tts` vs new `hotkey-host` repo (lean: same repo, two binaries).
- Elevation: host should run at user integrity (same as ShareX/AHK) so elevated apps don’t swallow hooks unevenly.
