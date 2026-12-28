package page

import l "github.com/SamHennessy/hlive"

func HLiveKitDiffApply() *l.Page {
	return hkPage("Diff Apply", "Diff Apply", "/hlivekit/diff-apply",
		hkPageHeader("Diff Apply", "Run server-side logic the instant a DOM change actually lands in the browser."),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "overview"},
			l.T("h2", "Overview"),
			l.T("p",
				"HLive's WebSocket render sends a diff down to the browser, but a handler doesn't normally know when — or whether — that diff "+
					"has actually been applied to the real DOM. ", l.T("code", l.Class("inline-code"), "hlivekit.OnDiffApply"), " binds a special "+
					"client-side event that fires the moment the browser finishes applying a diff containing the element it's attached to, "+
					"closing that loop.",
			),
			l.T("p",
				"Because the event fires on the very diff that adds the attribute, it also fires the first time the element itself is created "+
					"— useful for triggering a CSS transition on a freshly inserted node once it's guaranteed to exist in the DOM.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "api"},
			l.T("h2", "API"),
			l.T("ul",
				l.T("li", l.T("code", l.Class("inline-code"), "hlivekit.OnDiffApply(handler l.EventHandler) *l.ElementGroup"), " — fires ", l.T("code", l.Class("inline-code"), "handler"), " every time a diff touching this element is applied."),
				l.T("li", l.T("code", l.Class("inline-code"), "hlivekit.OnDiffApplyOnce(handler l.EventHandler) *l.ElementGroup"), " — fires once, then removes itself."),
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "use-case"},
			l.T("h2", "Use case"),
			l.T("p",
				"Chaining together a continuously running animation: each frame's diff apply callback computes the next frame and renders it, "+
					"one step at a time, with the browser itself pacing the loop instead of a server-side timer racing ahead of what's "+
					"actually on screen. See the ", l.T("a", l.Attrs{"href": "/examples/animation"}, "Animation example"), ".",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "code-sample"},
			l.T("h2", "Code sample"),
			l.T("p", "Adapted from the ", l.T("a", l.Attrs{"href": "/examples/diff-apply"}, "Diff Apply example"), ":"),
			highlightBlock("go", `container := l.NewComponent("code")

Button("Trigger", l.On("click", func(ctx context.Context, e l.Event) {
	container.Add(P("Click"))

	container.Add(
		hlivekit.OnDiffApply(func(ctx context.Context, e l.Event) {
			container.Add(P("Diff Applied"))
			// Remove the binding so it doesn't fire on unrelated renders.
			container.RemoveEventBinding(e.Binding.ID)
		}),
	)
}))`),
		),
	)
}
