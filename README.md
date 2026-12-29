# HLive

**Your whole app in Go.**

For people who like Go and want to stay in it. Your pages are Go code, every page is live, and one codebase is your
website, your desktop app, and your phone app. No JavaScript, no build step.

[Website and live demos](https://hlive.thefam.uk/)

## Why HLive

Most ways to make a web app ask you to leave Go. There's a front end in another language, a build step for it, and a
JSON API to join the two halves. That works, and plenty of people like it. HLive is for the people who don't.

With HLive a page is plain Go code, in the same program as your logic. You make it with function calls, keep its state
in variables, and handle a click with a Go function. The compiler checks it, your editor can refactor it, and
`go build` is the whole build.

Every page is live. HLive renders your Go as HTML, keeps a connection open, and sends only the parts of the page your
code changed, on every click and keystroke. Change shared data, and everyone looking at it sees the change.

- **Go all the way through.** Your UI and its logic are both Go, in the same program. There's no second language, and
  a website needs no JSON API between the page and the server.
- **Just Go, just `go build`.** Pages are plain Go code, not templates, so the compiler checks them and your editor can
  rename and refactor them. No Node.js, no npm, no bundler, no code generation step.
- **Live by default.** Every page has an open connection to your Go code. Change shared data and everyone looking at it
  sees the change, with no WebSocket code of your own.
- **Every platform, one codebase.** The pages you write for the web become your desktop and phone apps. Fix a bug once
  and it's fixed everywhere.

Working with a coding agent? The [HLive plugin](https://hlive.thefam.uk/coding-agents), for Claude Code, Codex, and Grok
Build, teaches it the API,
how to lay out a project, and how to test a page in a real browser.

## Is HLive for you?

HLive makes a few choices that not everyone will like. It will suit you if:

- You like Go, and you'd rather write your pages in it than learn or look after a front end.
- You want pages that update for everyone as things change, without writing the WebSocket code.
- You want one codebase to be a website, a desktop app, and a phone app.
- You want to be able to read every line of your app, in one language.

It probably won't suit you if:

- You're happy with React, or your team has front-end developers who like their tools.
- You want to pick from the thousands of ready-made components that JavaScript has.
- Your website has to keep working with no connection. Every click goes to your Go code, so a website needs its
  server. An app runs your Go on the device, so it doesn't.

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

- [Demos](https://hlive.thefam.uk/demos): see how HLive holds up, with a data table you can edit, 10,000 buttons that
  stay in sync, and a latency meter.
- [Web Quick Start](https://hlive.thefam.uk/tutorial): start with an empty folder and finish with a tip calculator that
  works on computers and phones, one step at a time.
- [Examples](https://hlive.thefam.uk/examples): small programs that each show one feature, from a button click to file
  uploads, with a live demo and the source.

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
