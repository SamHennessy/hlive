package page

import l "github.com/SamHennessy/hlive"

// Demos is the /demos listing page.
func Demos() *l.Page {
	page := l.NewPage()

	DocPage(page, "HLive - Demos", "Demos", "/demos",
		"Larger things built with HLive, to see how it holds up.",

		l.T("section", l.Class("content-section"),
			l.T("ul",
				l.T("li",
					l.T("a", l.Attrs{"href": "/demos/data-table"}, "Data Table"),
					" — search, filter, sort, page, and edit a table of people.",
				),
				l.T("li",
					l.T("a", l.Attrs{"href": "/demos/clickers"}, "10,000 Clickers"),
					" — 10,000 buttons that stay in sync for everyone looking at the page.",
				),
				l.T("li",
					l.T("a", l.Attrs{"href": "/demos/latency"}, "Latency"),
					" — how long a small and a big change take, measured as you make them.",
				),
			),
			l.T("h2", "Run on Your Computer"),
			l.T("p", "These are apps, so they can't be shown in the browser. Each page says how to run them."),
			l.T("ul",
				l.T("li",
					l.T("a", l.Attrs{"href": "/demos/editor"}, "Code Editor"),
					" — a desktop code editor with syntax colours.",
				),
				l.T("li",
					l.T("a", l.Attrs{"href": "/demos/todo"}, "To-Do Apps"),
					" — one list as a website, an iPhone app, and an Android app.",
				),
			),
			l.T("p", "For small programs that each show a single feature, see the ", l.T("a", l.Attrs{"href": "/examples"}, "examples"), "."),
		),
	)

	return page
}
