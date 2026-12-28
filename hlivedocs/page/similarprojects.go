package page

import l "github.com/SamHennessy/hlive"

func SimilarProjects() *l.Page {
	page := l.NewPage()

	DocPage(page, "HLive - Similar Projects", "Similar Projects", "/similar-projects",
		l.T("div", l.Class("page-header"),
			l.T("h1", l.Class("page-title"), "Similar Projects"),
			l.T("p", l.Class("page-subtitle"), "Other Go libraries exploring live, server-rendered views."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "golive"},
			l.T("h2", "GoLive"),
			l.T("p", externalLink("https://github.com/brendonmatos/golive", "github.com/brendonmatos/golive")),
			l.T("p", "Live views for GoLang with reactive HTML over WebSockets."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "live"},
			l.T("h2", "live"),
			l.T("p", externalLink("https://github.com/jfyne/live", "github.com/jfyne/live")),
			l.T("p", "Live views and components for Golang."),
		),

		l.T("div", l.Class("pagination"),
			l.T("a", l.Attrs{"href": "/inspiration"}, "← Inspiration"),
			l.T("a", l.Attrs{"href": "https://github.com/SamHennessy/hlive", "target": "_blank", "rel": "noopener noreferrer"}, "View on GitHub →"),
		),
	)

	return page
}
