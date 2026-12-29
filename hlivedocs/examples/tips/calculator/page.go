// Package calculator is the page that every version of the app shows.
package calculator

import (
	"embed"

	l "github.com/SamHennessy/hlive"
)

//go:embed assets/*
var Assets embed.FS

// Page makes the page. The platform is the name of its stylesheet. If ready isn't nil, it's called when the page has
// connected, with a function that changes the tip from outside the page.
func Page(platform string, ready func(choose func(percent int))) *l.Page {
	page := l.NewPage()
	page.DOM().HTML().Add(l.Attrs{"lang": "en"})
	page.DOM().Title().Add("Tips")
	page.DOM().Head().Add(
		l.T("meta", l.Attrs{"name": "viewport", "content": "width=device-width, initial-scale=1, viewport-fit=cover"}),
		l.T("link", l.Attrs{"rel": "stylesheet", "href": "/assets/app.css"}),
		l.T("link", l.Attrs{"rel": "stylesheet", "href": "/assets/" + platform + ".css"}),
	)
	page.DOM().Body().Add(calculator(ready))

	return page
}
