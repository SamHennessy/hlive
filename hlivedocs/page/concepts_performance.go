package page

import l "github.com/SamHennessy/hlive"

// conceptPerformance is the Concepts section on keeping large pages fast.
func conceptPerformance() *l.Tag {
	return l.T("section", l.Class("content-section"), l.Attrs{"id": "performance"},
		l.T("h2", "Performance"),
		l.T("p",
			"Every render checks the whole page against what the browser has, and copies only what's different. That's fast enough to "+
				"ignore for most pages: a small change to a page with 1,000 components takes well under a millisecond, and changing all of "+
				"them takes a few. If you have a large page, or a lot of users, these make the most difference.",
		),

		l.T("h3", l.Attrs{"id": "reuse-components"}, "Reuse Components"),
		l.T("p",
			"A new component gets a new ID, and new IDs for its event bindings. If you make new components to show different data in the "+
				"same place, such as the next page of a table with clickable cells, all of those are sent along with the text. Make the "+
				"components once, and change what's in them:",
		),
		highlightBlock("go", `// Made once, and used for every page of the table
name := l.NewLockBox("")
cell := l.C("td", name, l.On("click", edit))

// Only the text is sent to the browser
name.Set(people[i].Name)`),
		l.T("p",
			"For a table of 1,000 clickable cells, that's a third of the changes, a quarter of the data, and less than half the time on the "+
				"server. Plain tags don't have an ID, so there's nothing to gain from keeping those.",
		),
		l.T("p",
			"If a row has things that only the browser knows, like text that's been typed into it, then it needs to stay with its data. Use a "+
				"component for each row, as in ", l.T("a", l.Attrs{"href": "#lists"}, "Lists"), ".",
		),

		l.T("h3", l.Attrs{"id": "render-less"}, "Render Less"),
		l.T("p",
			"The whole page is rendered after every event, even if nothing changed. For an event that happens often, like ",
			inlineCode("input"), ", turn off ", l.T("a", l.Attrs{"href": "#autorender-and-manual-render"}, inlineCode("AutoRender")),
			" if there's nothing to show. If there is, a ", l.T("a", l.Attrs{"href": "#local-render-concept"}, "local render"),
			" of a small component is much faster than rendering a large page around it.",
		),

		l.T("h3", l.Attrs{"id": "compression"}, "Compression"),
		l.T("p",
			"Pages and large messages are often less than a fifth of the size when compressed. That can save more time than everything else "+
				"here for a user with a slow connection. It's off by default:",
		),
		highlightBlock("go", `ps := l.NewPageServer(home)
ps.Compress = true

http.Handle("/", ps)`),
		l.T("p",
			inlineCode("Compress"), " covers the page's HTML and the WebSocket messages. "+
				"If you have a proxy that already compresses HTML, you can turn it on for only the messages:",
		),
		highlightBlock("go", `ps.Upgrader.EnableCompression = true`),
		l.T("p",
			"If you set the status code yourself, leave ", inlineCode("Compress"), " off for that response. See ",
			l.T("a", l.Attrs{"href": "#using-the-response"}, "Using the Response"), ".",
		),
		l.T("div", l.Class("warning-box"),
			l.T("p",
				"Don't compress a page that has a secret on it, like a CSRF token, along with text that someone else can choose. The size of "+
					"the compressed data can be used to guess the secret. This is known as the BREACH attack.",
			),
		),

		l.T("p", "The ", l.T("a", l.Attrs{"href": "/demos/data-table"}, "Data Table demo"), " puts these into practice."),
	)
}
