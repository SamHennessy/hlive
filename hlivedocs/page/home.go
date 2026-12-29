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
	Describe(page, "HLive - Your whole app in Go",
		"For people who like Go and want to stay in it. Your pages are Go code, every page is live, and one codebase is your website, your desktop app, and your phone app. No JavaScript, no build step.",
	)

	layout(page, Header(), "/", []any{
		hhtml.Div(hhtml.Class("page-header"),
			hhtml.H1(hhtml.Class("page-title"), "Your whole app in Go"),
			hhtml.P(hhtml.Class("page-subtitle"), "For people who like Go and want to stay in it. Your pages are Go code, every page is live, and one codebase is your website, your desktop app, and your phone app. No JavaScript, no build step."),
		),

		hhtml.Section(hhtml.Class("content-section"), hhtml.Id("example"),
			hhtml.H3(hhtml.Class("live-demo"), "Live Demo"),
			hhtml.Div(hhtml.Class("feature-card live-demo"),
				hhtml.P(demoInput),
				hhtml.Hr(),
				hhtml.P("Hello, ", message),
			),

			hhtml.P("That box is an HLive page: each key you press goes to Go code on the server, and the greeting comes back. For something bigger, watch ", hhtml.A(hhtml.Href("/demos/clickers"), "10,000 buttons stay in sync"), " or ", hhtml.A(hhtml.Href("/demos/data-table"), "edit a data table"), " with everyone else who has it open."),

			hhtml.Details(hhtml.Class("source"),
				hhtml.Summary(hhtml.H3("Source")),
				highlightBlock("go", "func home() *l.Page {\n\tmessage := l.Box(\"\")\n\n\tinput := Input(\n\t\tType(\"text\"),\n\t\tl.On(\"keyup\", func(ctx context.Context, e l.Event) {\n\t\t\tmessage.Set(e.Value)\n\t\t}),\n\t)\n\n\tpage := l.NewPage()\n\tpage.DOM().Body().Add(\n\t\tDiv(input),\n\t\tHr(),\n\t\t\"Hello, \", message,\n\t)\n\n\treturn page\n}"),
				hhtml.P("That's all of the page's code. The ", hhtml.A(hhtml.Href("/tutorial"), "web quick start"), " makes a whole website, starting from an empty folder, and the platform guides turn it into an app."),
			),
		), // section example

		hhtml.Section(hhtml.Class("content-section"), hhtml.Id("intro"),
			hhtml.H2("Why HLive"),
			hhtml.P("Most ways to make a web app ask you to leave Go. There's a front end in another language, a build step for it, and a JSON API to join the two halves. That works, and plenty of people like it. HLive is for the people who don't."),
			hhtml.P("With HLive a page is plain Go code, in the same program as your logic. You make it with function calls, keep its state in variables, and handle a click with a Go function. The compiler checks it, your editor can refactor it, and ", hhtml.Code("go build"), " is the whole build."),
			hhtml.P("Every page is live. HLive renders your Go as HTML, keeps a connection open, and sends only the parts of the page your code changed, on every click and keystroke. Change shared data, and everyone looking at it sees the change."),
			hhtml.P("Start with a website, then make it a desktop app for ", hhtml.A(hhtml.Href("/macos-apps"), "Mac"), ", ", hhtml.A(hhtml.Href("/windows-apps"), "Windows"), ", and ", hhtml.A(hhtml.Href("/linux-apps"), "Linux"), ", with native menus and file dialogs, an ", hhtml.A(hhtml.Href("/ios-apps"), "iPhone app"), ", or an ", hhtml.A(hhtml.Href("/android-apps"), "Android app"), "."),
			hhtml.P("Working with a coding agent? The ", hhtml.A(hhtml.Href("/claude-code-plugin"), "Claude Code plugin"), " teaches it the API, how to lay out a project, and how to test a page in a real browser."),
			hhtml.P("New to this kind of app? ", hhtml.A(hhtml.Href("/how-it-works"), "How It Works"), " explains it from the beginning. You only need to know some Go, and what HTML is."),

			hhtml.Div(hhtml.Class("feature-grid"),
				hhtml.Div(hhtml.Class("feature-card"),
					hhtml.Div(hhtml.Class("feature-icon"), "🐹"),
					hhtml.H3("Go All the Way Through"),
					hhtml.P("Your UI and its logic are both Go, in the same program. There's no second language, and a website needs no JSON API between the page and the server."),
				),
				hhtml.Div(hhtml.Class("feature-card"),
					hhtml.Div(hhtml.Class("feature-icon"), "📦"),
					hhtml.H3("Just Go, Just go build"),
					hhtml.P("Pages are plain Go code, not templates, so the compiler checks them and your editor can rename and refactor them. No Node.js, no npm, no bundler, no code generation step."),
				),
				hhtml.Div(hhtml.Class("feature-card"),
					hhtml.Div(hhtml.Class("feature-icon"), "📡"),
					hhtml.H3("Live by Default"),
					hhtml.P("Every page has an open connection to your Go code. Change shared data and everyone looking at it sees the change, with no WebSocket code of your own."),
				),
				hhtml.Div(hhtml.Class("feature-card"),
					hhtml.Div(hhtml.Class("feature-icon"), "🖥️"),
					hhtml.H3("Every Platform, One Codebase"),
					hhtml.P("The pages you write for the web become your desktop and phone apps. Fix a bug once and it's fixed everywhere."),
				),
			),
		), // section intro

		hhtml.Section(hhtml.Class("content-section"), hhtml.Id("fit"),
			hhtml.H2("Is HLive for You?"),
			hhtml.P("HLive makes a few choices that not everyone will like. It will suit you if:"),
			hhtml.Ul(
				hhtml.Li("You like Go, and you'd rather write your pages in it than learn or look after a front end."),
				hhtml.Li("You want pages that update for everyone as things change, without writing the WebSocket code."),
				hhtml.Li("You want one codebase to be a website, a desktop app, and a phone app."),
				hhtml.Li("You want to be able to read every line of your app, in one language."),
			),
			hhtml.P("It probably won't suit you if:"),
			hhtml.Ul(
				hhtml.Li("You're happy with React, or your team has front-end developers who like their tools."),
				hhtml.Li("You want to pick from the thousands of ready-made components that JavaScript has."),
				hhtml.Li("Your website has to keep working with no connection. Every click goes to your Go code, so a website needs its server. An app runs your Go on the device, so it doesn't."),
			),
			hhtml.P("If you're not sure, ", hhtml.A(hhtml.Href("/similar-projects"), "Similar Projects"), " lists other ways to do this in Go, and ", hhtml.A(hhtml.Href("/inspiration"), "Inspiration"), " says where HLive's ideas came from."),
		), // section fit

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
	})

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
