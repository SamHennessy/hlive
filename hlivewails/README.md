# hlivewails

Run HLive pages in the windows of a [Wails v3](https://v3.wails.io/) desktop app.

HLive's own browser code is used unchanged. The pages are served by the Wails asset server, and HLive's WebSocket is
swapped for a Wails stream, so no network port is opened.

It's a module of its own, so that HLive itself doesn't depend on Wails.

```bash
go get github.com/SamHennessy/hlive/hlivewails
```

## Use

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
	// Files under /assets/ are served from assets, which can be nil
	app, bridge := hlivewails.New(application.Options{Name: "Example"}, assets)

	// Called for each window that opens the page, and again if it's reloaded
	bridge.AddPage("/", func(ctx context.Context) *l.Page {
		count := l.NewLockBox(0)

		page := l.NewPage()
		page.DOM().Body().Add(
			l.C("button", l.On("click", func(context.Context, l.Event) {
				count.Lock(func(v int) int { return v + 1 })
			}), "Clicks: ", count),
		)

		return page
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{Title: "Example", URL: "/"})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

The context given to the page function is cancelled when the window has finished with the page.

A page lives as long as its connection. If the connection is lost, or the window is reloaded, the window gets a new
page, so keep anything that has to outlive a page outside of it.

## In a web browser

Build the app with the `server` tag and Wails serves it to web browsers instead, on localhost. That's a way to try the
app with a browser's developer tools, or to have it driven by a tool that can control a browser.

```bash
WAILS_SERVER_PORT=3210 go run -tags server .
```

## Testing the real window

`wailstest` drives the window of the running app, for tests. It gives the window the same key and mouse events that
macOS does, runs JavaScript in the page, and saves pictures and video of what the web view is showing. Nothing is typed
into other apps and no permissions are needed. It's macOS only for now.

The app has to run on the main thread, so the tests are started from `TestMain`:

```go
var ui *wailstest.Window

func TestMain(m *testing.M) {
	// What main does, without running it
	app, window := newApp()

	go func() {
		var err error

		if ui, err = wailstest.Attach(window); err != nil {
			log.Fatal(err)
		}

		// The app never returns, so the tests end the process
		os.Exit(m.Run())
	}()

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

```go
func TestTyping(t *testing.T) {
	if err := ui.Type("hello"); err != nil {
		t.Fatal(err)
	}

	if err := ui.WaitFor(`document.querySelector("textarea").value === "hello"`); err != nil {
		t.Fatal(err)
	}

	if err := ui.Snapshot("typed.png"); err != nil {
		t.Error(err)
	}
}
```

The pictures are drawn by the web view on request, so they have the page and nothing else, and may not show a problem
that's only in how the window is put on screen.

`ui.Record("run.mp4")` makes a video until its `Stop` is called. Keep these tests behind a build tag, as they open a
window on your screen and bring it to the front.

## Tests

```bash
go test ./...
```

That's the tests of this module. The window itself is tested by the editor example, in `hlivedocs/examples/editor`.
