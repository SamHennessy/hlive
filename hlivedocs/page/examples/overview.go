package examples

import (
	l "github.com/SamHennessy/hlive"
	. "github.com/SamHennessy/hlive/hhtml"
	docpage "github.com/SamHennessy/hlive/hlivedocs/page"
)

// Overview is the /examples listing page: an intro plus every example
// grouped as Simple or Advanced, each linking to its own standalone page.
func Overview() *l.Page {
	page := l.NewPage()

	var simple, advanced []any
	for _, ex := range allExamples() {
		item := Li(
			A(Href(ex.href()), ex.title),
			" — "+ex.subtitle,
		)

		if ex.group == "Simple" {
			simple = append(simple, item)
		} else {
			advanced = append(advanced, item)
		}
	}

	docpage.DocPage(page, "HLive - Examples", "Examples", "/examples",
		pageHeader("Examples", "Runnable programs demonstrating HLive features, from a single button to file uploads."),

		Section(Class("content-section"), Id("examples-intro"),
			P(
				"Each example below is a small, runnable Go program that lives in the ",
				A(Href("https://github.com/SamHennessy/hlive"), Target("_blank"), Rel("noopener noreferrer"), "HLive repository"),
				". Every example also has its own page here with its real source code embedded, so you can read it without cloning anything.",
			),
		),

		Section(Class("content-section"), Id("simple"),
			H2("Simple"),
			Ul(simple...),
		),

		Section(Class("content-section"), Id("advanced"),
			H2("Advanced"),
			Ul(advanced...),
		),

		paginationFor("/examples"),
	)

	return page
}
