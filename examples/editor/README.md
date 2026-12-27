# HLive + Wails editor (prototype)

A code editor built with HLive, Wails v3.2.0 and tree-sitter. It isn't usable yet: typing and cursor movement aren't finished.

## Run

It needs an `hlive` checkout next to this repo.

```bash
go run .
```

On macOS the linker may warn about newer 'macOS' versions, the build still works.

## How it connects

`guikit` serves HLive pages from the Wails asset server, and swaps HLive's WebSocket for a Wails stream
(`guikit/socket.js`). No network port is opened, and HLive itself isn't changed.

Checked on macOS: the page loads, and mouse and key events reach Go. Not checked: file uploads, reloading a window,
more than one window, Windows and Linux.
