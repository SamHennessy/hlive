<!-- Generated from the hlivedocs pages by `make docs` in hlivedocs. Don't edit. -->

# Code Editor

A desktop code editor with syntax colours, made in Go. It's an app, so you run it on your own computer.

## What It Is

A simple code editor in its own window, with native menus and dialogs for opening and saving files. It's built with HLive, [Wails](https://v3.wails.io/), and tree-sitter. It's a prototype, not an editor to do your work in.

## What It Demonstrates

An editor has to keep up with someone typing, so it's a good test of a page whose logic is on the Go side.

- **Small updates.** Each line's element is reused until the line changes, so only the lines that changed are sent.
- **Typing that doesn't wait.** A changed line is shown straight away, and the parser corrects its colours afterwards.
- **Letting the browser do what it's good at.** The cursor, selection, undo, and copy and paste come from a `textarea` that sits over the coloured text.
- **A real desktop app.** `hlivewails` serves the page inside the app, so no network port is opened.
- **A little JavaScript where it's needed.** One small file handles the Tab key, scrolling to the cursor, and focus.

## Run It

You need Go, and what your computer needs to build a Wails app, which the [macOS](macos-apps.md), [Windows](windows-apps.md), and [Linux](linux-apps.md) guides cover. It has only been checked on macOS. From the top folder of the repository:

```shell
cd hlivedocs/examples/editor
```

```shell
go run . editor.go
```

That opens the editor's own `editor.go`. Give it any other file, or none to start with an empty one. On macOS the linker may warn about newer macOS versions, and the build still works.

### In a Web Browser

To look at it with a browser's developer tools, build it with the `server` tag. There's no window, and no menus, so you can't open or save files:

```shell
WAILS_SERVER_PORT=3210 go run -tags server . editor.go
```

Then open `http://localhost:3210`. On Windows, set the variable first with `$env:WAILS_SERVER_PORT=3210` in PowerShell.

## Where to Look

In `hlivedocs/examples/editor`:

- `main.go` makes the window and the menus.
- `editor.go` is the page.
- `highlight.go` colours the code.
- `README.md` says more about how it works, its tests, and what it can't do yet.
