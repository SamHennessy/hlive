package page

import (
	"context"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hhtml"
)

func Home() *l.Page {
	message := l.Box("")

	demoInput := hhtml.Input(
		hhtml.Type("text"), hhtml.Placeholder("Type something..."), l.Attrs{"aria-label": "Type something"},
		l.On("keyup", func(_ context.Context, e l.Event) {
			message.Set(e.Value)
		}),
	)

	page := l.NewPage()
	pageHead(page)
	Describe(page, "HLive - Web, desktop, and mobile apps in Go",
		"Web, desktop, and mobile from one codebase. No JavaScript, no npm, no second language. Write your pages in Go and ship them as a website, a desktop app, and a phone app.",
	)

	page.DOM().Body().Add(
		hhtml.Div(hhtml.Class("container"),
			Header(),

			Sidebar("/"),

			hhtml.Main(hhtml.Class("main"),
				hhtml.Div(hhtml.Class("content"),
					hhtml.Div(hhtml.Class("page-header"),
						hhtml.H1(hhtml.Class("page-title"), "Your whole app in Go"),
						hhtml.P(hhtml.Class("page-subtitle"), "Web, desktop, and mobile from one codebase. No JavaScript, no npm, no second language. Write your pages in Go and ship them as a website, a desktop app, and a phone app."),
					),

					hhtml.Section(hhtml.Class("content-section"), hhtml.Id("example"),
						hhtml.H3("Live Demo"),
						hhtml.Div(hhtml.Class("feature-card live-demo"),
							hhtml.P(demoInput),
							hhtml.Hr(),
							hhtml.P("Hello, ", message),
						),

						hhtml.Details(hhtml.Class("source"),
							hhtml.Summary(hhtml.H3("Source")),
							highlightBlock("go", "func home() *l.Page {\n\tmessage := l.Box(\"\")\n\n\tinput := Input(\n\t\tType(\"text\"),\n\t\tl.On(\"keyup\", func(ctx context.Context, e l.Event) {\n\t\t\tmessage.Set(e.Value)\n\t\t}),\n\t)\n\n\tpage := l.NewPage()\n\tpage.DOM().Body().Add(\n\t\tDiv(input),\n\t\tHr(),\n\t\t\"Hello, \", message,\n\t)\n\n\treturn page\n}"),
							hhtml.P("That's all of the page's code. The ", hhtml.A(hhtml.Href("/tutorial"), "web quick start"), " makes a whole website, starting from an empty folder, and the platform guides turn it into an app."),
						),
					), // section example

					hhtml.Section(hhtml.Class("content-section"), hhtml.Id("intro"),
						hhtml.H2("Why HLive"),
						hhtml.P("An app usually means three projects: a backend, a web front end, and a mobile app, each with its own language and its own copy of your logic. HLive makes it one codebase in one language. It's for Go developers who'd rather not maintain a front end. Your pages and your logic are Go code in one place, and the same pages run in a browser, in a desktop window, and on a phone."),
						hhtml.P("There is no client-side code to write. HLive renders your Go as HTML, keeps a connection open, and sends only the parts of the page your code changed, on every click and keystroke."),
						hhtml.P("Start with a website, then make it a desktop app for ", hhtml.A(hhtml.Href("/macos-apps"), "Mac"), ", ", hhtml.A(hhtml.Href("/windows-apps"), "Windows"), ", and ", hhtml.A(hhtml.Href("/linux-apps"), "Linux"), ", with native menus and file dialogs, an ", hhtml.A(hhtml.Href("/ios-apps"), "iPhone app"), ", or an ", hhtml.A(hhtml.Href("/android-apps"), "Android app"), "."),
						hhtml.P("New to this kind of app? ", hhtml.A(hhtml.Href("/how-it-works"), "How It Works"), " explains it from the beginning. You only need to know some Go, and what HTML is."),

						hhtml.Div(hhtml.Class("feature-grid"),
							hhtml.Div(hhtml.Class("feature-card"),
								hhtml.Div(hhtml.Class("feature-icon"), "🖥️"),
								hhtml.H3("Every Platform, One Codebase"),
								hhtml.P("The pages you write for the web become your desktop and phone apps. Fix a bug once and it's fixed everywhere."),
							),
							hhtml.Div(hhtml.Class("feature-card"),
								hhtml.Div(hhtml.Class("feature-icon"), "🚫"),
								hhtml.H3("No JavaScript, No Front-End Project"),
								hhtml.P("Your UI and its logic are both Go, in the same program. A website needs no JSON API between the page and the server, and an app that talks to a server shares its Go types with it."),
							),
							hhtml.Div(hhtml.Class("feature-card"),
								hhtml.Div(hhtml.Class("feature-icon"), "📡"),
								hhtml.H3("Live by Default"),
								hhtml.P("Every page has an open connection to your Go code. Change shared data and everyone looking at it sees the change, with no WebSocket code of your own."),
							),
							hhtml.Div(hhtml.Class("feature-card"),
								hhtml.Div(hhtml.Class("feature-icon"), "📦"),
								hhtml.H3("Just Go, Just go build"),
								hhtml.P("Pages are plain Go code, not templates, so the compiler checks them and your editor can rename and refactor them. No Node.js, no npm, no bundler, no code generation step."),
							),
						),
					), // section intro

					hhtml.Section(hhtml.Class("content-section"), hhtml.Id("next"),
						hhtml.H2("Where to Next?"),
						hhtml.Div(hhtml.Class("next-grid"),
							nextCard("/tutorial", "🚀", "Web Quick Start",
								"Start with an empty folder and finish with a tip calculator that works on computers and phones, one step at a time.",
								"Start building",
							),
							nextCard("/examples", "🧩", "Examples",
								"Small programs that each show one feature, from a button click to file uploads, with a live demo and the source.",
								"Browse the examples",
							),
							nextCard("/demos", "⚡", "Demos",
								"See how HLive holds up: a data table you can edit, 10,000 buttons that stay in sync, and a latency meter.",
								"Try the demos",
							),
						),
					), // section next

				), // content
			),
		),
		PageInteractivityScript(),
	)

	return page
}

// nextCard is a card that links to somewhere to go after the home page. All of it can be clicked.
func nextCard(href, icon, title, description, action string) *l.Tag {
	return l.T("a", l.Class("next-card"), l.Attrs{"href": href},
		l.T("span", l.Class("next-icon"), l.Attrs{"aria-hidden": "true"}, icon),
		l.T("h3", title),
		l.T("p", description),
		l.T("span", l.Class("next-action"), action, " ", l.T("span", l.Class("next-arrow"), l.Attrs{"aria-hidden": "true"}, "→")),
	)
}
