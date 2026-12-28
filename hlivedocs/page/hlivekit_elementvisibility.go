package page

import l "github.com/SamHennessy/hlive"

func HLiveKitElementVisibility() *l.Page {
	return hkPage("Element Visibility", "Element Visibility", "/hlivekit/element-visibility",
		hkPageHeader("Element Visibility", "Fire a server handler when an element scrolls into or out of the viewport."),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "overview"},
			l.T("h2", "Overview"),
			l.T("p",
				"Element Visibility wraps the browser's IntersectionObserver API. Bind ", l.T("code", l.Class("inline-code"), "hlivekit.OnElementVisible"),
				" to an element and your handler runs on the server every time that element's visibility in the viewport changes, with no "+
					"polling and no scroll-event listeners of your own to write.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "api"},
			l.T("h2", "API"),
			l.T("ul",
				l.T("li", l.T("code", l.Class("inline-code"), "hlivekit.OnElementVisible(handler l.EventHandler) *l.ElementGroup"), " — fires ", l.T("code", l.Class("inline-code"), "handler"), " every time this element's visibility changes."),
				l.T("li", l.T("code", l.Class("inline-code"), "hlivekit.OnElementVisibleOnce(handler l.EventHandler) *l.ElementGroup"), " — fires once, then removes itself."),
				l.T("li", l.T("code", l.Class("inline-code"), "hlivekit.ElementVisible() l.Attributer"), " — enable visibility tracking on an element without attaching a handler."),
				l.T("li", l.T("code", l.Class("inline-code"), "hlivekit.ElementVisibleRemove(tag l.Adder)"), " — stop tracking an element's visibility."),
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "use-case"},
			l.T("h2", "Use case"),
			l.T("p",
				"Infinite scroll: put a sentinel element at the bottom of a feed and load the next page with ",
				l.T("code", l.Class("inline-code"), "OnElementVisibleOnce"), " the moment it enters the viewport, instead of tracking scroll "+
					"position by hand. The same hook also works for lazy-loading images or marking a section as \"read\" once the user has "+
					"actually scrolled to it.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "code-sample"},
			l.T("h2", "Code sample"),
			highlightBlock("go", `feed := hlivekit.NewComponentList("div")

// A sentinel at the bottom of the feed triggers the next page load
// the moment it scrolls into view.
sentinel := l.NewComponent("div",
	hlivekit.OnElementVisibleOnce(func(ctx context.Context, e l.Event) {
		for _, item := range fetchNextPage() {
			feed.AddItem(l.NewComponentMountable("div", item.Title))
		}
	}),
)

page.DOM().Body().Add(feed, sentinel)`),
		),
	)
}
