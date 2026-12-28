# HLive + Wails editor (prototype)

A simple code editor built with HLive, Wails v3.2.0 and tree-sitter, to show what HLive can do in a desktop app.

## Run

```bash
go run . [file]
```

On macOS the linker may warn about newer 'macOS' versions, the build still works.

### In a web browser

Build it with the `server` tag and Wails serves the same app to web browsers, on localhost, with no window:

```bash
WAILS_SERVER_PORT=3210 go run -tags server . [file]
```

Then open http://localhost:3210. That's for trying it with a browser's developer tools, or for having it driven by a
tool that can control a browser, such as an AI agent. There are no menus, so a file can't be opened or saved, and the
browser may not be the same kind as the desktop app's web view.

### With your own copy of HLive

For when you're changing both. This uses an `hlive` checkout that's next to this repository, and git ignores the file it
makes:

```bash
go work init . ../../../hlive ../../../hlive/hlivewails
```

## Tests

```bash
go test .
```

There are also tests that use the real window. They open it on your screen and bring it to the front, so they're only
run when asked for, and they're macOS only:

```bash
UITEST_SNAPSHOTS=/tmp/editor-shots go test -tags uitest -run UI -v .
```

With `UITEST_SNAPSHOTS` set, that folder gets pictures of the window, and `run.mp4`, a video of the whole run. The tests
are slowed down so the video can be followed.

They use `wailstest`, which is part of `hlivewails`. It gives the app's own window the same key and mouse events that
macOS does, runs JavaScript in the page, and saves pictures and video of what the web view is showing. Nothing is typed
into other apps and no permissions are needed. The pictures are drawn by the web view on request, so they have the page
and nothing else, and may not show a problem that's only in how the window is put on screen.

Between them the tests cover typing, deleting, the Tab key, select all, undo and redo, undo after opening a file,
clicking, the colours while typing and after the parser has run, comments over several lines, picking the language,
reusing the elements of lines, scrolling with the arrow keys, Page Down and new lines, long lines, opening a file, the
save shortcut and the window's title, Windows line endings, reloading the window, and what `hlivewails` serves and
refuses.

Not covered by a test: the open and save dialogs, which are macOS's own windows, so File > Open, File > Save As, and
saving a document that has no file yet. Copy and paste, as it would change your clipboard. The server build in a
browser.

## How it works

- The browser does the editing, in a `<textarea>` with invisible text. That gives us the cursor, selection, undo,
  copy and paste, and keyboard input for every language, for free.
- Behind it is the same text with syntax colours, made in Go (`highlight.go`, using gotreesitter) and kept up to date by
  HLive each time the textarea changes (`editor.go`).
- The textarea is as big as its text (CSS `field-sizing`, which needs Safari 26.2 or Chrome 123), and sits on top of
  the coloured text in the same grid cell. The element around them scrolls both, so they can't get out of step.
- Each line has an ID and its element is reused until the line changes, so HLive only sends the lines that changed.
- Typing never waits for the parser. A changed line is shown straight away with the colours it had, and what was typed
  gets the colour of what it's next to. The parser then corrects it, which mostly changes nothing.
- Opening and saving are native menus and dialogs (`main.go`). Each file that's opened gets a new textarea, so the
  cursor starts at the top and undo doesn't reach back into the last file. HLive would change the old textarea to match
  the new one, so it's marked with `l.AttrOwnElement`.
- `hlivewails`, a module in the HLive repository, serves HLive pages from the Wails asset server, and swaps HLive's
  WebSocket for a Wails stream. No network port is opened. Each page is given an ID, which it sends back when it
  connects.

The only JavaScript of our own is `assets/editor.js`, for three things that need to know where the cursor is, which
the server doesn't. It makes the Tab key type a tab, it keeps the cursor's line in view by
scrolling as little as possible, where a browser would jump half a page, and it gives the textarea of a file that's
just been opened the focus.

## Known gaps

- A new line doesn't keep the indent of the one before.
- Only checked on macOS, and in Chromium using the server build.
