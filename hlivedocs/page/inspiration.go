package page

import l "github.com/SamHennessy/hlive"

func externalLink(href, label string) *l.Tag {
	return l.T("a", l.Attrs{"href": href, "target": "_blank", "rel": "noopener noreferrer"}, label)
}

func Inspiration() *l.Page {
	page := l.NewPage()

	DocPage(page, "HLive - Inspiration", "Inspiration", "/inspiration",
		l.T("div", l.Class("page-header"),
			l.T("h1", l.Class("page-title"), "Inspiration"),
			l.T("p", l.Class("page-subtitle"), "Projects and ideas that shaped HLive's design."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "phoenix-liveview"},
			l.T("h2", "Phoenix LiveView"),
			l.T("p", "For the concept of server-side rendering for dynamic applications."),
			l.T("p", externalLink("https://hexdocs.pm/phoenix_live_view/Phoenix.LiveView.html", "hexdocs.pm/phoenix_live_view/Phoenix.LiveView.html")),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "gomponents"},
			l.T("h2", "gomponents"),
			l.T("p", "For its HTML API."),
			l.T("p", externalLink("https://github.com/maragudk/gomponents", "github.com/maragudk/gomponents")),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "reactjs-and-jsx"},
			l.T("h2", "ReactJS and JSX"),
			l.T("p", "For its component approach and template system."),
			l.T("p", externalLink("https://reactjs.org/", "reactjs.org")),
		),

		l.T("div", l.Class("pagination"),
			l.T("a", l.Attrs{"href": "/known-issues"}, "← Known Issues"),
			l.T("a", l.Attrs{"href": "/similar-projects"}, "Similar Projects →"),
		),
	)

	return page
}
