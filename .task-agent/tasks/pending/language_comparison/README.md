---
created_at: 2026-07-21T17:03:30.540877-07:00
---

# Language Comparison: Text-to-Speech (TTS) Reader Re-write

This document compares different programming languages for a potential future re-write of the Windows Text-to-Speech (TTS) Reader tool. The goal is to identify the best language for lightweight, universal portability, performance, and simple installation.

---

## Comparison Matrix

| Language | Binary Size | Startup Time | Runtime Dependencies | Install Experience | Ecosystem (for WebSockets/HTTP) |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **Go (Golang)** | ~6–10 MB | **< 2ms** | **None** (Single Static Exe) | **Excellent** (Single script download binary) | **Excellent** (Built-in TLS, simple WS libraries) |
| **Rust** | ~1–3 MB | **< 1ms** | **None** (Single Static Exe) | **Excellent** (Single script download binary) | **Great** (Requires heavy async/Tokio/tungstenite) |
| **Python** (Current) | ~100+ MB (Venv) | ~30–100ms | Python Interpreter, `uv`/pip | **Complex** (Requires Python, venv build steps) | **Outstanding** (Pre-built `edge-tts` wrapper) |
| **.NET (C#)** | ~20–30 MB (AOT) | ~5ms | **None** (using Native AOT) | **Good** (Pre-built binary) | **Excellent** (Built-in `ClientWebSocket`) |
| **Zig** | < 1 MB | < 1ms | **None** (Single Static Exe) | **Excellent** (Pre-built binary) | **Poor** (HTTP/TLS/Websockets are still immature) |

---

## Language Evaluation

### 1. Go (Golang) — *Recommended*
* **Portability:** Compiles to a single static executable binary (e.g., `windows-tts.exe` is ~6–10MB). No external runtimes, interpreters, or virtual environments are needed on the user's machine.
* **Installation:** Highly streamlined. We can compile the executable on GitHub Actions (CI) and publish it to GitHub Releases. The installation script (`install.ps1`) becomes a simple 5-line script that downloads the binary directly from GitHub and places it in the user's `PATH`.
* **Performance:** Blazing fast. The binary starts in **under 2ms** with a virtually nonexistent memory footprint. Audio streaming starts almost instantly when the hotkey is pressed.
* **Concurrency:** Go’s built-in goroutines and channels make async WebSocket handling and subprocess piping (writing chunks to `ffplay`'s stdin) extremely clean, simple, and safe.

### 2. Rust
* **Portability:** Single native static binary (like Go), but with slightly smaller sizes (~1–3MB).
* **Performance:** Maximum possible performance (starts in under 1ms, zero overhead).
* **Complexity:** Writing async network code and subprocess stdin piping in Rust is significantly more verbose and pulls in large dependency trees (like `Tokio` and async WS crates), which might be overkill for a simple 100-line streaming utility.

### 3. Zig
* **Portability:** Single native binary, tiny footprint (<1MB).
* **Verdict:** The networking/TLS/WebSocket ecosystem in Zig is still very young and immature. Implementing a secure TLS WebSocket client and handling connection states from scratch in Zig is too low-level and complex for this project.

### 4. .NET (C# / F#)
* **Portability:** Can compile to a single binary using **Native AOT** (Ahead-Of-Time compilation), which removes the need for a .NET runtime dependency.
* **Verdict:** Native AOT is fast and performant, but Go is generally preferred for simple cross-platform CLI utilities because of its simpler compiler toolchain and smaller ecosystem footprint.

### 5. Python (Current Implementation)
* **Portability:** Poor. The end-user must have Python and `uv` installed. The system requires generating a local virtual environment (~100MB+) and fetching dependencies.
* **Performance:** Python process startup overhead causes a slight delay (30–100ms) before the stream begins.
* **Verdict:** Easiest to write due to the robust and mature `edge-tts` wrapper library, but has the highest configuration and installation footprint.

---

## Conclusion
If a rewrite is pursued to remove the Python/`uv` dependencies and eliminate startup lag entirely, **Go (Golang)** is the best choice. It offers the perfect balance of instant startup performance, native single-binary portability, and a simple developer experience for writing async WebSocket pipes.
