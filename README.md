# HLive

Build interactive, real-time web UIs in pure Go. No JavaScript, no npm, no build step — just Go code that talks to the browser over a WebSocket.

If you know Go, you already have everything you need to build a modern, interactive web app. HLive lets you skip the second language: no JavaScript to write, no npm dependencies to audit, no frontend build pipeline to maintain, and no state to keep in sync by hand between a Go backend and a JS frontend. You write one program, in Go. HLive renders it as HTML, opens a WebSocket, and pushes only the DOM changes your Go code actually made — live, on every keystroke or click, without you writing a single line of client-side code.

[Learn more and see live demos](https://hlive.thefam.uk/)

## macOS apps

[hlivewails](hlivewails) runs HLive pages in the windows of a [Wails v3](https://v3.wails.io/) Mac app. It's a module
of its own, so HLive doesn't depend on Wails. Windows and Linux are coming soon.

## iOS and Android apps

`hlivewails` runs HLive pages in phone apps too. The [to-do example](hlivedocs/examples/todo) is a website, an iPhone app,
and an Android app. They share the code for what a to-do list does, and each has the look of its own platform.

The [tips example](hlivedocs/examples/tips) is one page that's a website, and an app for macOS, Windows, Linux, iOS, and
Android.

## Contributing

Contributions welcome

### Run tests

#### Setup

Install Play wright Go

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

That doesn't run the tests of `hlivewails`, as it's a module of its own. To run both:

```shell
make test
```

