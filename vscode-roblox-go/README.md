# roblox-go VS Code Extension

VS Code integration for **`rbxgoc`** (the Go-to-Luau compiler for Roblox + the **Violet** framework).

## Features
- **Commands** (Command Palette `Ctrl+Shift+P`):
  - `roblox-go: Build Project` (`rbxgoc build`)
  - `roblox-go: Build & Type Check (-check)` (`rbxgoc build -check`)
  - `roblox-go: Start Watch Mode (--watch)` (`rbxgoc --watch`)
  - `roblox-go: Stop Watch Mode`
  - `roblox-go: Compile Current File` (also available as a play icon in the editor title bar for `.go` files)
  - `roblox-go: Initialize New Project` (`rbxgoc init .`)
- **Status bar indicator** (`rbxgoc`, `rbxgoc watching`, `rbxgoc error`).
- **Diagnostics**: parses `file.go:line:col: message` errors from `rbxgoc` / `go vet` into VS Code squiggles.
- **Auto-detects `rbxgoc.exe`** in the workspace root (or uses `roblox-go.compilerPath` / `PATH`).
- Zero build step required — pure CommonJS `extension.js`.

## Try it out
1. Open `vscode-roblox-go/` in VS Code.
2. Press **`F5`** to launch an Extension Development Host window.
3. Open a `roblox-go` project (like `examples/violet`) and click `$(zap) rbxgoc` in the status bar or run `roblox-go: Start Watch Mode (--watch)`.

## Package as `.vsix`
```bash
npx @vscode/vsce package
code --install-extension roblox-go-0.1.0.vsix
```
