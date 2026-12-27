# HLive + Wails editor (prototype)

A simple code editor built with HLive, Wails v3.2.0 and tree-sitter, to show what HLive can do in a desktop app.

## Run

It needs an `hlive` checkout next to this repo.

```bash
go run . [file]
```

On macOS the linker may warn about newer 'macOS' versions, the build still works.

## How it works

- The browser does the editing, in a `<textarea>` with invisible text. That gives us the cursor, selection, undo,
  copy and paste, and keyboard input for every language, for free.
- Behind it is the same text with syntax colours, made in Go (`highlight.go`, using gotreesitter) and kept up to date by
  HLive each time the textarea changes (`editor.go`).
- The textarea does the scrolling, so the cursor moves the text a line at a time. The coloured text follows it with a
  CSS scroll-driven animation (`assets/app.css`), not JavaScript. That needs a recent web view (Safari 26 or later).
- Each line has an ID and its element is reused until the line changes, so HLive only sends the lines that changed.
- Typing never waits for the parser. Changed lines are shown uncoloured straight away, then coloured when it's done.
- Opening and saving are native menus and dialogs (`main.go`).
- `hlivewails` serves HLive pages from the Wails asset server, and swaps HLive's WebSocket for a Wails stream. No network
  port is opened, and HLive itself isn't changed.

The only JavaScript of our own is `assets/editor.js`, which makes the Tab key type a tab, and `hlivewails/socket.js`.

## Known gaps

- After opening a file the cursor is at the end of it.
- A new line doesn't keep the indent of the one before.
- Only checked on macOS.
