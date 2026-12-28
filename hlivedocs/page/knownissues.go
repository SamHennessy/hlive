package page

import l "github.com/SamHennessy/hlive"

func KnownIssues() *l.Page {
	page := l.NewPage()

	DocPage(page, "HLive - Known Issues", "Known Issues", "/known-issues",
		l.T("div", l.Class("page-header"),
			l.T("h1", l.Class("page-title"), "Known Issues"),
			l.T("p", l.Class("page-subtitle"), "A couple of sharp edges to be aware of while building with HLive."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "invalid-html"},
			l.T("h2", "Invalid HTML"),
			l.T("p",
				"If you use invalid HTML, typically by placing HTML where you should not, the browser will ignore it and not add it to the "+
					"browser's DOM. If the element were something like a ", l.T("code", l.Class("inline-code"), "span"), " tag, it may not be "+
					"perceivable that it's happened. If this happens, then the path finding for these tags and their children will not work, "+
					"or will work strangely.",
			),
			l.T("div", l.Class("warning-box"),
				l.T("p", "We don't have HTML validation rules in HLive, so there is no way of warning you that this is the problem."),
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "browser-quirks"},
			l.T("h2", "Browser Quirks"),
			l.T("p",
				"Browsers are complex things and sometimes act in unexpected ways. For example, if you have a table without a table body "+
					"tag (", l.T("code", l.Class("inline-code"), "tbody"), "), some browsers will add a ", l.T("code", l.Class("inline-code"), "tbody"),
				" to the DOM. This breaks HLive's element path finding. Another example is that if you have multiple text nodes next to each "+
					"other, some browsers will combine them.",
			),
			l.T("p",
				"We'll try to account for this where we can by mimicking the browser's behavior when doing a Tree Copy. We've done this for "+
					"the text quirk, but not the ", l.T("code", l.Class("inline-code"), "tbody"), " quirk yet.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "fields"},
			l.T("h2", "Changing Fields the User Has Changed"),
			l.T("p",
				"HLive doesn't know what the user has entered in a field, so setting it to the value that the server already has does nothing. "+
					"Use ", l.T("a", l.Attrs{"href": "/hlivekit/reset-field"}, "Reset Field"), " to clear or reset one.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "goroutine-panics"},
			l.T("h2", "Panics in Your Goroutines"),
			l.T("p",
				"A panic in an event handler only disconnects the user it happened to. A panic in a goroutine that you started with ",
				inlineCode("go"), " stops the whole server, and disconnects everyone. Go doesn't give HLive a way to catch it.",
			),
			l.T("p",
				"Use ", l.T("a", l.Attrs{"href": "/concepts#async"}, inlineCode("hlive.Async")), " for background work where you can, as it "+
					"turns a panic into an error. For a goroutine that keeps running, like a ticker, change the page inside ",
				l.T("a", l.Attrs{"href": "/concepts#do"}, inlineCode("hlive.Do")), ". A panic in there will only end that user's session.",
			),
		),

		l.T("div", l.Class("pagination"),
			l.T("a", l.Attrs{"href": "/security"}, "← Security"),
			l.T("a", l.Attrs{"href": "/inspiration"}, "Inspiration →"),
		),
	)

	return page
}
