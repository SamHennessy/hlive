package page

import (
	"context"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hhtml"
)

func Home() *l.Page {
	message := l.Box("")

	demoInput := hhtml.Input(
		hhtml.Type("text"), hhtml.Placeholder("Type something..."),
		l.On("keyup", func(_ context.Context, e l.Event) {
			message.Set(e.Value)
		}),
	)

	page := l.NewPage()
	page.DOM().Title().Add("HLive - Documentation")
	page.DOM().Head().Add(
		hhtml.Link(hhtml.Rel("stylesheet"), hhtml.Href("/assets/main.css")),
		hhtml.Link(hhtml.Rel("stylesheet"), hhtml.Href("/assets/gild.css")),
	)

	page.DOM().Body().Add(
		hhtml.Div(hhtml.Class("container"),
			Header(),

			Sidebar("/"),

			hhtml.Main(hhtml.Class("main"),
				hhtml.Div(hhtml.Class("content"),
					hhtml.Div(hhtml.Class("hero"),
						hhtml.H1("HLive"),
						hhtml.P("Build interactive, real-time web UIs in pure Go. No JavaScript, no npm, no build step — just Go code that talks to the browser over a WebSocket."),
						hhtml.Div(hhtml.Class("cta-buttons"),
							hhtml.A(hhtml.Class("btn btn-primary"), hhtml.Href("/tutorial"), "Get Started"),
							hhtml.A(hhtml.Class("btn btn-secondary"), hhtml.Href("https://github.com/SamHennessy/hlive"), "View on Github"),
						),
					), // hero

					hhtml.Section(hhtml.Class("section"), hhtml.Id("intro"),
						hhtml.H2("Why HLive"),
						hhtml.P("If you know Go, you already have everything you need to build a modern, interactive web app. HLive lets you skip the second language: no JavaScript to write, no npm dependencies to audit, no frontend build pipeline to maintain, and no state to keep in sync by hand between a Go backend and a JS frontend. You write one program, in Go. HLive renders it as HTML, opens a WebSocket, and pushes only the DOM changes your Go code actually made — live, on every keystroke or click, without you writing a single line of client-side code."),
						hhtml.P("New to this kind of web app? ", hhtml.A(hhtml.Href("/how-it-works"), "How It Works"), " explains it from the beginning. You only need to know some Go, and what HTML is."),
						hhtml.P("The same pages can also be a ", hhtml.A(hhtml.Href("/macos-apps"), "Mac app"), ", in a native window with menus and file dialogs, an ", hhtml.A(hhtml.Href("/ios-apps"), "iPhone app"), " or ", hhtml.A(hhtml.Href("/android-apps"), "Android app"), "."),

						hhtml.Div(hhtml.Class("feature-grid"),
							hhtml.Div(hhtml.Class("feature-card"),
								hhtml.Div(hhtml.Class("feature-icon"), "🧠"),
								hhtml.H3("One Language, Full Stack"),
								hhtml.P("Write your entire UI and its logic in Go. No context-switching to JavaScript, no duplicating validation or state between client and server."),
							),
							hhtml.Div(hhtml.Class("feature-card"),
								hhtml.Div(hhtml.Class("feature-icon"), "📡"),
								hhtml.H3("Live Over WebSocket"),
								hhtml.P("After the first request, HLive keeps a per-user session running server-side and streams minimal DOM patches over a WebSocket — your UI updates in real time without a page reload."),
							),
							hhtml.Div(hhtml.Class("feature-card"),
								hhtml.Div(hhtml.Class("feature-icon"), "🧩"),
								hhtml.H3("Components, Not Templates"),
								hhtml.P("Build your UI from Tag and Component values in real Go code, and bind browser events like click or keyup straight to Go handler functions."),
							),
							hhtml.Div(hhtml.Class("feature-card"),
								hhtml.Div(hhtml.Class("feature-icon"), "📦"),
								hhtml.H3("Zero JS Toolchain"),
								hhtml.P("No Node.js, no npm, no bundler, no client build step. Your entire build is go build."),
							),
						),
					), // section intro

					hhtml.Section(hhtml.Class("section"), hhtml.Id("example"),
						hhtml.H2("See It In Action"),
						hhtml.P("Type into the input below and watch the page update live, no JavaScript to write, just the Go handler shown underneath:"),

						hhtml.H3("Live Demo"),
						hhtml.Div(hhtml.Class("feature-card"),
							hhtml.P(demoInput),
							hhtml.Hr(),
							hhtml.P("Hello, ", message),
						),

						hhtml.H3("Source"),
						highlightBlock("go", "func home() *l.Page {\n\tmessage := l.Box(\"\")\n\n\tinput := Input(\n\t\tType(\"text\"),\n\t\tl.On(\"keyup\", func(ctx context.Context, e l.Event) {\n\t\t\tmessage.Set(e.Value)\n\t\t}),\n\t)\n\n\tpage := l.NewPage()\n\tpage.DOM().Body().Add(\n\t\tDiv(input),\n\t\tHr(),\n\t\t\"Hello, \", message,\n\t)\n\n\treturn page\n}"),

						hhtml.P("That's the whole interactive example — see the full ", hhtml.A(hhtml.Href("/tutorial"), "tutorial"), " for the runnable version with routing."),
					), // section example

					hhtml.Section(hhtml.Class("section"), hhtml.Id("installation"),
						hhtml.H2("Installation"),
						hhtml.P("Add HLive to your Go module:"),

						highlightBlock("shell", "go get github.com/SamHennessy/hlive@latest"),

						hhtml.P("Then check out the ", hhtml.A(hhtml.Href("/tutorial"), "Quick Start Tutorial"), " to build your first page."),
					), // section install

				), // content
			),
		),
	)

	return page
}
