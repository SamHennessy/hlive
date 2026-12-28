package demo

import (
	_ "embed"
	"log"
	"net/http"

	l "github.com/SamHennessy/hlive"
	. "github.com/SamHennessy/hlive/hhtml"
	docpage "github.com/SamHennessy/hlive/hlivedocs/page"
	"github.com/SamHennessy/hlive/hlivedocs/src/gild"
)

//go:embed datatable.go
var dataTableSource string

//go:embed datatable_data.go
var dataTableDataSource string

// DataTable is a table with the features you'd expect to find in one. The data is only changed for the current page session.
func DataTable() http.Handler {
	ps := l.NewPageServer(dataTablePage)
	// There's nothing large to send us
	ps.MaxMessageSize = 64 * 1024
	// A page of the table compresses well, and there's nothing secret on it
	ps.Upgrader.EnableCompression = true

	return ps
}

func dataTablePage() *l.Page {
	page := l.NewPage()

	docpage.DocPage(page, "HLive - Data Table Demo", "Data Table", "/demos/data-table",
		Div(Class("page-header"),
			H1(Class("page-title"), "Data Table"),
			P(Class("page-subtitle"),
				"Search, filter, sort, page, edit, add, and delete, without writing any JavaScript. Try anything you like: you have your "+
					"own copy of the data, and it's gone when you leave or reload the page.",
			),
		),
		Section(Class("content-section"), newDataTable().view()),
		Section(Class("content-section"), Id("how-it-works"),
			H2("How It Works"),
			Ul(
				Li(Strong("The data is in the page's session."), " It's a slice in a Go struct that's made for each visitor. Event handlers "+
					"for a page never overlap, so it doesn't need a lock or a database."),
				Li(Strong("Every change calls the same function."), " It makes the page match the data, and HLive works out what's different. "+
					"See ", A(Href("/concepts#differ"), "Differ"), "."),
				Li(Strong("Rows are kept while you can see them."), " If you delete one, the others aren't sent again. See ",
					A(Href("/concepts#lists"), "Lists"), "."),
				Li(Strong("Rows don't move while you're working."), " After an edit, a row stays where it is until you next search, filter, "+
					"or sort, even if it's now in the wrong place."),
				Li(Strong("Everything is checked on the server."), " That's where the code is running, so there's only one set of rules."),
			),
			P("You can also read the ", A(Href("/demos/data-table/source"), "source code"), "."),
		),
	)

	page.DOM().Head().Add(Link(Rel("stylesheet"), Href("/assets/datatable.css")))

	return page
}

// DataTableSource is on its own page so that the demo doesn't have to compare thousands of highlighted tags for each change.
func DataTableSource() *l.Page {
	page := l.NewPage()

	docpage.DocPage(page, "HLive - Data Table Source", "Data Table Source", "/demos/data-table",
		Div(Class("page-header"),
			H1(Class("page-title"), "Data Table Source"),
			P(Class("page-subtitle"), "The code for the ", A(Href("/demos/data-table"), "Data Table demo"), "."),
		),
		sourceSection("table", "The Table", dataTableSource),
		sourceSection("data", "The Data", dataTableDataSource),
	)

	return page
}

func sourceSection(id, title, source string) l.Adder {
	code, err := gild.Highlight(source, "go")
	if err != nil {
		log.Printf("gild: highlighting %q: %v", title, err)

		code = l.T("code", source)
	}

	return Section(Class("content-section"), Id(id),
		H2(title),
		Div(Class("code-block"), l.Attrs{"data-lang": "go"}, code),
	)
}
