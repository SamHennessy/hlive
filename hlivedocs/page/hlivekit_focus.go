package page

import l "github.com/SamHennessy/hlive"

func HLiveKitFocus() *l.Page {
	return hkPage("Focus", "Focus", "/hlivekit/focus",
		hkPageHeader("Focus", "Give an input browser focus from the server, with no JavaScript of your own."),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "overview"},
			l.T("h2", "Overview"),
			l.T("p",
				"The ability to give focus to an element in the browser from the server-side. Add ", l.T("code", l.Class("inline-code"), "hlivekit.Focus()"),
				" to any element and, the next time the diff applies, the browser calls ", l.T("code", l.Class("inline-code"), "element.focus()"),
				" on it. Nothing removes the attribute automatically, so if you don't want the element re-focused on every future render, "+
					"remove it yourself once it's done its job — typically from a ", l.T("code", l.Class("inline-code"), "focus"), " event "+
					"bound with ", l.T("code", l.Class("inline-code"), "l.OnOnce"), ".",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "api"},
			l.T("h2", "API"),
			l.T("ul",
				l.T("li", l.T("code", l.Class("inline-code"), "hlivekit.Focus() l.Attributer"), " — add to an element to focus it on the next diff."),
				l.T("li", l.T("code", l.Class("inline-code"), "hlivekit.FocusRemove(tag l.Adder)"), " — remove the focus attribute so it doesn't refocus on a later render."),
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "use-case"},
			l.T("h2", "Use case"),
			l.T("p",
				"A to-do list row that flips into an inline edit form when you click an edit button — the text input should be focused the "+
					"instant it becomes visible, so the user can start typing immediately instead of clicking into it themselves.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "code-sample"},
			l.T("h2", "Code sample"),
			l.T("p", "Adapted from the ", l.T("a", l.Attrs{"href": "/examples/to-do-list"}, "To Do List example"), ":"),
			highlightBlock("go", `Button("Edit", l.On("click", func(ctx context.Context, _ l.Event) {
	labelForm.Add(l.StyleOff{"display"})

	labelInput.Add(hlivekit.Focus(), l.OnOnce("focus", func(ctx context.Context, _ l.Event) {
		// Don't refocus this input on every future render.
		hlivekit.FocusRemove(labelInput)

		l.Render(ctx)
	}))
}))`),
		),
	)
}
