package page

import l "github.com/SamHennessy/hlive"

// HLiveKitOverview is the /hlivekit listing page: an intro plus every
// HLiveKit feature, each linking to its own standalone page.
func HLiveKitOverview() *l.Page {
	var items []any
	for _, f := range hkFeatures() {
		items = append(items, l.T("li",
			l.T("a", l.Attrs{"href": f.href}, f.title),
			" — "+f.subtitle,
		))
	}

	return hkPage("Overview", "HLiveKit", "/hlivekit",
		hkPageHeader("HLiveKit", "A companion toolkit of small, focused helpers for the things HLive's core doesn't cover on its own."),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "hlivekit-intro"},
			l.T("p",
				"Each feature below lives in ", l.T("code", l.Class("inline-code"), "github.com/SamHennessy/hlive/hlivekit"),
				", HLive's companion toolkit package. Where the core framework stays deliberately small — Tags, Components, Events, and the "+
					"diffing engine — hlivekit builds on top of it to solve the problems almost every real app runs into: dynamic lists of "+
					"components, giving an input focus, real-time updates across sessions, scrolling and redirecting from the server, and more.",
			),
			l.T("p",
				"Every page below has its own overview, API surface, use case, and a code sample grounded in HLiveKit's real source.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "features"},
			l.T("h2", "Features"),
			l.T("ul", items...),
		),
	)
}
