package page

import l "github.com/SamHennessy/hlive"

func WindowsApps() *l.Page {
	return comingSoonApps("Windows", "/windows-apps")
}

func LinuxApps() *l.Page {
	return comingSoonApps("Linux", "/linux-apps")
}

// comingSoonApps is in the place of a guide that hasn't been written.
func comingSoonApps(platform, href string) *l.Page {
	page := l.NewPage()

	DocPage(page, "HLive - "+platform+" Apps", platform+" Apps", href,
		l.T("div", l.Class("page-header"),
			l.T("h1", l.Class("page-title"), platform+" Apps"),
			l.T("p", l.Class("page-subtitle"), "Coming soon."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "overview"},
			l.T("p",
				"There will be a step-by-step guide here. HLive's apps are made by ", externalLink("https://v3.wails.io/", "Wails"), ", which supports "+platform+
					", but HLive hasn't been checked on it yet.",
			),
			l.T("p",
				"If you'd like to try it now, Wails' documentation says what to install, and ", l.T("a", l.Attrs{"href": "/app-concepts"}, "App Concepts"),
				" covers what's the same on every platform.",
			),
		),
	)

	return page
}
