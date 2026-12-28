package page

import l "github.com/SamHennessy/hlive"

func HLiveKitScroll() *l.Page {
	return hkPage("Scroll", "Scroll", "/hlivekit/scroll",
		hkPageHeader("Scroll", "Move the browser's scroll position from the server, either to an element or to a pixel offset."),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "overview"},
			l.T("h2", "Overview"),
			l.T("p",
				"Two small, related helpers cover the two ways you'd normally reach for scroll control in JavaScript. ",
				l.T("code", l.Class("inline-code"), "ScrollIntoView"), " calls the browser's ", l.T("code", l.Class("inline-code"), "element.scrollIntoView()"),
				" on the element you attach it to. ", l.T("code", l.Class("inline-code"), "ScrollTop"), " sets an element's ",
				l.T("code", l.Class("inline-code"), "scrollTop"), " directly to a pixel value — useful for a scrollable container rather "+
					"than the page itself. Neither removes itself automatically, so if you don't want the scroll to repeat on the next "+
					"unrelated render, remove the attribute once it's done its job.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "api"},
			l.T("h2", "API"),
			l.T("ul",
				l.T("li", l.T("code", l.Class("inline-code"), "hlivekit.ScrollIntoView(alignToTop bool) l.Attributer"), " — scroll this element into view."),
				l.T("li", l.T("code", l.Class("inline-code"), "hlivekit.ScrollIntoViewRemove(tag l.Adder)"), " — remove the scroll-into-view attribute."),
				l.T("li", l.T("code", l.Class("inline-code"), "hlivekit.ScrollTop(val int) l.Attributer"), " — set this element's ", l.T("code", l.Class("inline-code"), "scrollTop"), " to ", l.T("code", l.Class("inline-code"), "val"), " pixels."),
				l.T("li", l.T("code", l.Class("inline-code"), "hlivekit.ScrollTopRemove(tag l.Adder)"), " — remove the scroll-top attribute."),
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "use-case"},
			l.T("h2", "Use case"),
			l.T("p",
				"After a form fails validation, scroll the first invalid field into view so the user notices the error without hunting for "+
					"it. Or, after re-sorting a long scrollable results panel, reset it to the top with ", l.T("code", l.Class("inline-code"), "ScrollTop(0)"),
				" so the new order starts from a known position instead of an arbitrary scroll offset from the old one.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "code-sample"},
			l.T("h2", "Code sample"),
			highlightBlock("go", `errorField.Add(l.PreventDefault(), l.On("submit", func(ctx context.Context, e l.Event) {
	if !valid() {
		errorField.Add(hlivekit.ScrollIntoView(true))
		errorField.Add(l.OnOnce("focus", func(ctx context.Context, _ l.Event) {
			hlivekit.ScrollIntoViewRemove(errorField)
		}))

		return
	}

	// ...
}))

resultsPanel.Add(l.On("click", func(ctx context.Context, e l.Event) {
	resort()
	resultsPanel.Add(hlivekit.ScrollTop(0))
}))`),
		),
	)
}
