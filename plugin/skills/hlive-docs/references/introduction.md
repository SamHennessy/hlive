<!-- Generated from the hlivedocs pages by `make docs` in hlivedocs. Don't edit. -->

# Your whole app in Go

For people who like Go and want to stay in it. Your pages are Go code, every page is live, and one codebase is your website, your desktop app, and your phone app. No JavaScript, no build step.

That box is an HLive page: each key you press goes to Go code on the server, and the greeting comes back. For something bigger, watch [10,000 buttons stay in sync](https://hlive.thefam.uk/demos/clickers) or [edit a data table](https://hlive.thefam.uk/demos/data-table) with everyone else who has it open.

### Source

```go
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
```

That's all of the page's code. The [web quick start](tutorial.md) makes a whole website, starting from an empty folder, and the platform guides turn it into an app.

## Why HLive

Most ways to make a web app ask you to leave Go. There's a front end in another language, a build step for it, and a JSON API to join the two halves. That works, and plenty of people like it. HLive is for the people who don't.

With HLive a page is plain Go code, in the same program as your logic. You make it with function calls, keep its state in variables, and handle a click with a Go function. The compiler checks it, your editor can refactor it, and `go build` is the whole build.

Every page is live. HLive renders your Go as HTML, keeps a connection open, and sends only the parts of the page your code changed, on every click and keystroke. Change shared data, and everyone looking at it sees the change.

Start with a website, then make it a desktop app for [Mac](macos-apps.md), [Windows](windows-apps.md), and [Linux](linux-apps.md), with native menus and file dialogs, an [iPhone app](ios-apps.md), or an [Android app](android-apps.md).

Working with a coding agent? The [Claude Code plugin](claude-code-plugin.md) teaches it the API, how to lay out a project, and how to test a page in a real browser.

New to this kind of app? [How It Works](how-it-works.md) explains it from the beginning. You only need to know some Go, and what HTML is.

### Go All the Way Through

Your UI and its logic are both Go, in the same program. There's no second language, and a website needs no JSON API between the page and the server.

### Just Go, Just go build

Pages are plain Go code, not templates, so the compiler checks them and your editor can rename and refactor them. No Node.js, no npm, no bundler, no code generation step.

### Live by Default

Every page has an open connection to your Go code. Change shared data and everyone looking at it sees the change, with no WebSocket code of your own.

### Every Platform, One Codebase

The pages you write for the web become your desktop and phone apps. Fix a bug once and it's fixed everywhere.

## Is HLive for You?

HLive makes a few choices that not everyone will like. It will suit you if:

- You like Go, and you'd rather write your pages in it than learn or look after a front end.
- You want pages that update for everyone as things change, without writing the WebSocket code.
- You want one codebase to be a website, a desktop app, and a phone app.
- You want to be able to read every line of your app, in one language.

It probably won't suit you if:

- You're happy with React, or your team has front-end developers who like their tools.
- You want to pick from the thousands of ready-made components that JavaScript has.
- Your website has to keep working with no connection. Every click goes to your Go code, so a website needs its server. An app runs your Go on the device, so it doesn't.

If you're not sure, [Similar Projects](similar-projects.md) lists other ways to do this in Go, and [Inspiration](inspiration.md) says where HLive's ideas came from.

## Where to Next?

### Web Quick Start

Start with an empty folder and finish with a tip calculator that works on computers and phones, one step at a time.

[Start building](tutorial.md)

### Examples

Small programs that each show one feature, from a button click to file uploads, with a live demo and the source.

[Browse the examples](examples.md)

### Demos

See how HLive holds up: a data table you can edit, 10,000 buttons that stay in sync, and a latency meter.

[Try the demos](demos.md)
