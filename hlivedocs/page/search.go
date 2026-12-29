package page

import (
	"context"
	"log"
	"net/http"
	"net/url"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivedocs/search"
	"github.com/SamHennessy/hlive/hlivedocs/sessions"
)

// SearchPath is the page with all of a search's results.
const SearchPath = "/search"

const (
	// dropdownResults is how many results there's room for under the header's search box
	dropdownResults = 6
	pageResults     = 30
)

// index is set once, before the site is served. Without it searches find nothing.
var index *search.Index

func SetSearchIndex(x *search.Index) {
	index = x
}

func find(q string, limit int) []search.Result {
	if index == nil {
		return nil
	}

	results, err := index.Search(q, limit)
	if err != nil {
		log.Printf("search: %q: %v", q, err) //nolint:gosec // %q escapes what was typed
	}

	return results
}

// searchBox is the header's search. Results show under it while typing, and Enter goes to the page with all of them.
func searchBox(q string) *l.Tag {
	results := l.Box(l.G())

	input := l.C("input",
		l.Attrs{
			"type": "search", "name": "q", "value": q, "placeholder": "Search the docs", "aria-label": "Search the docs",
			"autocomplete": "off",
		},
		l.On("input", func(_ context.Context, e l.Event) {
			results.Set(dropdown(e.Value))
		}),
	)

	return l.T("form", l.Class("search"), l.Attrs{"role": "search", "action": SearchPath, "method": "get"},
		input,
		l.T("div", l.Class("search-results"), results),
	)
}

func dropdown(q string) *l.NodeGroup {
	if len(q) == 0 {
		return l.G()
	}

	found := find(q, dropdownResults)
	if len(found) == 0 {
		return l.G(l.T("p", l.Class("search-none"), "Nothing found"))
	}

	return l.G(
		resultList(found),
		l.T("a", l.Class("search-all"), l.Attrs{"href": SearchPath + "?q=" + url.QueryEscape(q)}, "See all results"),
	)
}

func resultList(results []search.Result) *l.Tag {
	list := l.T("ul", l.Class("result-list"))

	for _, r := range results {
		// The HTML from the index is escaped, and l.HTML needs one root element
		title := l.T("span", l.Class("result-title"), l.HTML("<span>"+r.TitleHTML+"</span>"))
		if r.HeadingHTML != "" {
			title.Add(" › ", l.HTML("<span>"+r.HeadingHTML+"</span>"))
		}

		list.Add(l.T("li",
			l.T("a", l.Attrs{"href": r.Href},
				title,
				l.T("span", l.Class("result-snippet"), l.HTML("<span>"+r.SnippetHTML+"</span>")),
			),
		))
	}

	return list
}

// SearchHandler serves the page with all of a search's results, for the search in its address.
func SearchHandler() http.Handler {
	// Every request has its own page function, for its search, and they all share the sessions of the docs
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")

		l.NewPageServerWithSessionStore(func() *l.Page { return searchPage(q) }, sessions.Docs).ServeHTTP(w, r)
	})
}

func searchPage(q string) *l.Page {
	p := l.NewPage()
	Describe(p, "HLive - Search", "Search the HLive documentation.")

	description := "Type in the box above, and press Enter."

	var results any

	if q != "" {
		found := find(q, pageResults)

		switch len(found) {
		case 0:
			description = "Nothing found for “" + q + "”."
		default:
			description = "The best matches for “" + q + "”."
			results = resultList(found)
		}
	}

	layout(p, DocHeader("Search", q), SearchPath, []any{
		l.T("div", l.Class("page-header"),
			l.T("h1", l.Class("page-title"), "Search"),
			l.T("p", l.Class("page-subtitle"), description),
		),
		l.T("section", l.Class("content-section search-page"), results),
	})

	return p
}
