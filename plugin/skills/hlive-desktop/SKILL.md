---
name: hlive-desktop
description: >-
  Build a desktop app with HLive: pages shown in native windows instead of a
  web browser, using the hlivewails module
  (github.com/SamHennessy/hlive/hlivewails) and Wails v3. Use when an HLive
  task mentions a desktop app, a native window, menus, file dialogs, Wails, or
  hlivewails, when turning an HLive web app into a desktop app, or when
  testing an HLive desktop app's real window with wailstest.
---

# HLive desktop apps

An HLive page can be shown in a native window instead of a web browser. The
page code is the same: `l.T`/`l.C`, `l.On`, `l.Box`, hhtml, and hlivekit all
work as they do on the web (see the **hlive-core** skill). What changes is
`main.go`, which opens windows instead of listening on a port.

The windows come from [Wails v3](https://v3.wails.io/), through the
`hlivewails` module. It serves the pages from inside the app and carries
HLive's messages over Wails' own connection, so **no network port is opened**.

`hlivewails` is a module of its own, so HLive doesn't depend on Wails:

```shell
go get github.com/SamHennessy/hlive/hlivewails
```

Wails needs cgo and your system's web view. On a Mac that's Xcode's command
line tools. For Linux and Windows see Wails' docs. `hlivewails` has only been
checked on macOS so far, say so if the user is on something else.

## A whole app

```go
package main

import (
	"context"
	"embed"
	"log"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivewails"
	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed assets/*
var assets embed.FS

func main() {
	app, bridge := hlivewails.New(application.Options{
		Name: "Clicker",
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	}, assets)

	bridge.AddPage("/", home)

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:  "Clicker",
		URL:    "/",
		Width:  800,
		Height: 600,
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

func home(_ context.Context) *l.Page {
	count := l.NewLockBox(0)

	page := l.NewPage()
	page.DOM().Title().Add("Clicker")
	page.DOM().Head().Add(l.T("link", l.Attrs{"rel": "stylesheet", "href": "/assets/app.css"}))
	page.DOM().Body().Add(
		l.C("button", l.On("click", func(context.Context, l.Event) {
			count.Lock(func(v int) int { return v + 1 })
		}), "Clicks: ", count),
	)

	return page
}
```

- `hlivewails.New` takes the Wails options and returns the Wails app and a
  `Bridge`. Everything else about the app is plain Wails: `app.Window`,
  `app.Menu`, `app.Dialog`. **Don't use `l.NewPageServer` or `http.Handle`.**
- `bridge.AddPage(path, func(ctx context.Context) *l.Page)` is the routing.
  A window shows a page by its `URL`. Add pages before `app.Run()`.
- The second argument of `New` is an `fs.FS`. Files under `/assets/` are
  served from it, so the embedded folder has to be named `assets`. Pass `nil`
  if there are none.
- Run it with `go run .`, build it with `go build`. To make an installable
  app with an icon, use Wails' own tools.

## A page lives as long as its window's connection

The page function is called each time a window loads the page, and again if
the window is reloaded. There's no session to come back to: when the
connection goes, the page is finished and its `ctx` is cancelled, and the
window loads a new one.

So **keep what has to last outside the page**, in a value made in `main` and
captured by the page function, as you would for state shared between users on
the web. A desktop app has one user, so this is usually just one struct.

## Changing the page from a menu or dialog

Menu and dialog handlers are Wails callbacks, not HLive event handlers, so
HLive doesn't render after them. Keep the page's context from a mountable
component, and make the change inside `l.Do`:

```go
// viewer is what the app knows, and the page that's showing it.
type viewer struct {
	path *l.LockBox[string]

	mu sync.Mutex
	// The page's session, nil until the window has connected
	ctx context.Context
}

func (v *viewer) page(_ context.Context) *l.Page {
	root := l.CM("main", "File: ", v.path)

	root.SetMount(func(ctx context.Context) {
		v.mu.Lock()
		v.ctx = ctx
		v.mu.Unlock()
	})

	page := l.NewPage()
	page.DOM().Body().Add(root)

	return page
}

// show is for code that isn't an event handler, like a menu.
func (v *viewer) show(path string) {
	v.mu.Lock()
	ctx := v.ctx
	v.mu.Unlock()

	if ctx == nil {
		v.path.Set(path)

		return
	}

	l.Do(ctx, func(context.Context) {
		v.path.Set(path)
	})
}
```

```go
menu := app.Menu.New()
if runtime.GOOS == "darwin" {
	menu.AddRole(application.AppMenu)
}

file := menu.AddSubmenu("File")
file.Add("Open…").SetAccelerator("CmdOrCtrl+O").OnClick(func(*application.Context) {
	path, err := app.Dialog.OpenFile().CanChooseFiles(true).PromptForSingleSelection()
	if err != nil || path == "" {
		return
	}

	v.show(path)
})

// Copy, paste, and undo need this on a Mac
menu.AddRole(application.EditMenu)
app.Menu.SetApplicationMenu(menu)
```

- On a Mac, add `application.EditMenu` or copy, paste, and undo won't work in
  the page's fields.
- `app.Dialog.OpenFile()`, `SaveFile()`, `Error()`, and the rest are native
  dialogs. Use them instead of building dialogs in HTML.
- To set the window's title, keep the `*application.WebviewWindow` that
  `NewWithOptions` returns and call `SetTitle`.

## Starting with a new element

When a component is swapped for a new one in the same place, HLive keeps the
browser's element. For a textarea that's been given a different document, that
keeps the old document's undo history. Add `l.Attrs{l.AttrOwnElement: ""}` to
the new component to get a new element (see **hlive-core**).

## Try it in a web browser

Build with the `server` tag and Wails serves the same app to web browsers on
localhost. Use it for the browser's developer tools, or to drive the app with
a browser automation tool:

```shell
WAILS_SERVER_PORT=3210 go run -tags server .
```

Menus and dialogs don't exist there, so it's for working on pages.

## Testing the real window

`hlivewails/wailstest` drives the app's own window: real key and mouse events,
JavaScript in the page, pictures, and video. It's macOS only, opens the window
on screen, and needs no permissions. The **hlive-testing** skill's Playwright
tests are still the way to test pages on their own.

The app has to own the main thread, so run it from `TestMain` and put the
tests behind a build tag:

```go
//go:build uitest && darwin

package main

var ui *wailstest.Window

func TestMain(m *testing.M) {
	// newApp is what main does, without app.Run
	app, window := newApp()

	go func() {
		var err error

		if ui, err = wailstest.Attach(window); err != nil {
			log.Fatal(err)
		}

		// Wait for HLive to connect
		if err := ui.WaitFor(`typeof hlive !== "undefined" && hlive.ready`); err != nil {
			log.Fatal(err)
		}

		// The app never returns, so the tests end the process
		os.Exit(m.Run())
	}()

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

func TestTyping(t *testing.T) {
	if err := ui.Type("hello"); err != nil {
		t.Fatal(err)
	}

	if err := ui.WaitFor(`document.querySelector("textarea").value === "hello"`); err != nil {
		t.Fatal(err)
	}
}
```

```shell
go test -tags uitest -run UI -v .
```

| Call | What it does |
|---|---|
| `ui.Type("text")` | Presses the key for each character, `\n` is Enter |
| `ui.Key("z", wailstest.Command)` | One key, with modifiers. Menu shortcuts work |
| `ui.Click(x, y)` | Clicks a point in the page, in CSS pixels |
| `ui.Eval(js, &result)` | Runs JavaScript, `return` a value to get it back |
| `ui.WaitFor(expr)` | Waits until a JavaScript expression is true |
| `ui.Title()` | The window's title bar |
| `ui.Snapshot("a.png")` | A picture of the page |
| `ui.Record("run.mp4")` | A video, until `Stop()` is called on what it returns |

- **Wait, don't sleep.** A key press returns before the server has answered.
  Use `WaitFor` on what the page should become.
- Native dialogs are the system's own windows and can't be driven. Put what a
  menu item does in a function, and call that from the test.
- Set `ui.Pause` to slow the keys down when recording a video to watch.

## Checklist

- `hlivewails.New` and `bridge.AddPage`, no `l.NewPageServer`.
- Embedded files are in a folder named `assets`, linked as `/assets/...`.
- State that has to outlive a page is made in `main`.
- Changes from menus, dialogs, and goroutines are made inside `l.Do`.
- On a Mac, the menu has `application.EditMenu`.
