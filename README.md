# HLive

**Your whole app in Go.**

Web, desktop, and mobile from one codebase. No JavaScript, no npm, no second language. Write your pages in Go and ship
them as a website, a desktop app, and a phone app.

[Website and live demos](https://hlive.thefam.uk/)

## Why HLive

An app usually means three projects: a backend, a web front end, and a mobile app, each with its own language and its
own copy of your logic. HLive makes it one codebase in one language. It's for Go developers who'd rather not maintain a
front end. Your pages and your logic are Go code in one place, and the same pages run in a browser, in a desktop window,
and on a phone.

There is no client-side code to write. HLive renders your Go as HTML, keeps a connection open, and sends only the parts
of the page your code changed, on every click and keystroke.

- **Every platform, one codebase.** The pages you write for the web become your desktop and phone apps. Fix a bug once
  and it's fixed everywhere.
- **No JavaScript, no front-end project.** Your UI and its logic are both Go, in the same program. A website needs no
  JSON API between the page and the server, and an app that talks to a server shares its Go types with it.
- **Live by default.** Every page has an open connection to your Go code. Change shared data and everyone looking at it
  sees the change, with no WebSocket code of your own.
- **Just Go, just `go build`.** Pages are plain Go code, not templates, so the compiler checks them and your editor can
  rename and refactor them. No Node.js, no npm, no bundler, no code generation step.

## See it in action

A page that greets you as you type:

```go
package main

import (
	"context"
	"log"
	"net/http"

	l "github.com/SamHennessy/hlive"
	. "github.com/SamHennessy/hlive/hhtml"
)

func home() *l.Page {
	message := l.Box("")

	input := Input(
		Type("text"),
		l.On("keyup", func(ctx context.Context, e l.Event) {
			message.Set(e.Value)
		}),
	)

	page := l.NewPage()
	page.DOM().Body().Add(
		Div(input),
		Hr(),
		"Hello, ", message,
	)

	return page
}

func main() {
	http.Handle("/", l.NewPageServer(home))
	log.Fatal(http.ListenAndServe("localhost:3000", nil))
}
```

New to this kind of app? [How It Works](https://hlive.thefam.uk/how-it-works) explains it from the beginning. You only
need to know some Go, and what HTML is.

## Web, desktop, and mobile

Start with a website, then make it a desktop app for [Mac](https://hlive.thefam.uk/macos-apps),
[Windows](https://hlive.thefam.uk/windows-apps), and [Linux](https://hlive.thefam.uk/linux-apps), with native menus and
file dialogs, an [iPhone app](https://hlive.thefam.uk/ios-apps), or an
[Android app](https://hlive.thefam.uk/android-apps).

The apps are made by [Wails v3](https://v3.wails.io/), and [hlivewails](hlivewails) runs HLive pages in them. It's a
module of its own, so HLive doesn't depend on Wails.

The [to-do example](hlivedocs/examples/todo) is a website, an iPhone app, and an Android app. They share the code for
what a to-do list does, and each has the look of its own platform. The [tips example](hlivedocs/examples/tips) is one
page that's a website, and an app for macOS, Windows, Linux, iOS, and Android.

## Where to next?

- [Web Quick Start](https://hlive.thefam.uk/tutorial): start with an empty folder and finish with a tip calculator that
  works on computers and phones, one step at a time.
- [Examples](https://hlive.thefam.uk/examples): small programs that each show one feature, from a button click to file
  uploads, with a live demo and the source.
- [Demos](https://hlive.thefam.uk/demos): see how HLive holds up, with a data table you can edit, 10,000 buttons that
  stay in sync, and a latency meter.

## Contributing

Contributions welcome.

### Run tests

#### Setup

Install Playwright Go:

```shell
make install-test
```

or

```shell
go run github.com/playwright-community/playwright-go/cmd/playwright install --with-deps
```

#### Run

```shell
go test ./...
```

That doesn't run the tests of `hlivewails` or `hlivedocs`, as they're modules of their own. To run those too:

```shell
make test
```
