package examples

import (
	"log"

	l "github.com/SamHennessy/hlive"
	docpage "github.com/SamHennessy/hlive/hlivedocs/page"
	"github.com/SamHennessy/hlive/hlivedocs/src/gild"
)

// exampleSection renders an example's description, live demo, and its
// embedded Go source.
func exampleSection(ex example) *l.Tag {
	children := []any{l.T("h2", ex.title)}

	for _, p := range ex.description {
		children = append(children, l.T("p", p))
	}

	children = append(children, l.T("h3", "Live Demo"))

	openLink := l.T("a", l.Class("demo-live-link"),
		l.Attrs{"href": ex.liveHref(), "target": "_blank", "rel": "noopener noreferrer"},
		"Open live demo in a new tab ↗",
	)

	// A demo with a note can't be shown in a frame, so it only has the link
	if ex.demoNote != "" {
		children = append(children, l.T("p", ex.demoNote), openLink)
	} else {
		children = append(children,
			l.T("iframe", l.Class("demo-frame"), l.Attrs{
				"src":     ex.liveHref(),
				"loading": "lazy",
				"title":   ex.title + " live demo",
				"style":   "height: " + ex.demoHeight,
			}),
			openLink,
		)
	}

	code, err := gild.Highlight(ex.source, "go")
	if err != nil {
		log.Printf("gild: highlighting example %q: %v", ex.slug, err)
		code = l.T("code", ex.source)
	}

	children = append(children,
		l.T("h3", "Source"),
		l.T("div", l.Class("code-block"), l.Attrs{"data-lang": "go"},
			code,
		),
	)

	attrs := append([]any{l.Class("content-section"), l.Attrs{"id": ex.slug}}, children...)

	return l.T("section", attrs...)
}

// navStep is one stop in the site's overall reading order, used to compute
// prev/next pagination links.
type navStep struct {
	href  string
	label string
}

// pageSequence is the full ordered walk from the tutorial, through the
// examples overview and every example, into HLiveKit.
func pageSequence() []navStep {
	steps := []navStep{
		{"/tutorial", "Web Quick Start"},
		{"/examples", "Overview"},
	}

	for _, ex := range allExamples() {
		steps = append(steps, navStep{ex.href(), ex.title})
	}

	return append(steps, navStep{"/hlivekit", "HLiveKit"})
}

// paginationFor renders the prev/next links for the page at href.
func paginationFor(href string) *l.Tag {
	steps := pageSequence()

	idx := -1
	for i, s := range steps {
		if s.href == href {
			idx = i

			break
		}
	}

	var links []any
	if idx > 0 {
		links = append(links, l.T("a", l.Attrs{"href": steps[idx-1].href}, "← "+steps[idx-1].label))
	}
	if idx >= 0 && idx < len(steps)-1 {
		links = append(links, l.T("a", l.Attrs{"href": steps[idx+1].href}, steps[idx+1].label+" →"))
	}

	return l.T("div", append([]any{l.Class("pagination")}, links...)...)
}

// renderExamplePage builds the standalone page for a single example.
func renderExamplePage(slug string) *l.Page {
	ex := exampleBySlug(slug)

	page := l.NewPage()
	docpage.DocPage(page, "HLive - "+ex.title+" Example", ex.title, ex.href(),
		ex.subtitle,
		exampleSection(ex),
		paginationFor(ex.href()),
	)

	return page
}

// describeDemo gives an example's live demo page the title and description of its example.
func describeDemo(page *l.Page, slug string) {
	ex := exampleBySlug(slug)

	docpage.Describe(page, ex.title+" Example", ex.subtitle)
}
