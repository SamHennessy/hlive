package page

import l "github.com/SamHennessy/hlive"

func HLiveKitPreemptDisable() *l.Page {
	return hkPage("Preempt Disable", "Preempt Disable", "/hlivekit/preempt-disable",
		hkPageHeader("Preempt Disable", "Disable a control in the browser the instant it's clicked, before the round trip to the server even starts."),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "overview"},
			l.T("h2", "Overview"),
			l.T("p",
				"Every click normally has to travel to the server and a diff has to come back before the browser reflects anything. For a "+
					"button that shouldn't be clicked twice — a submit button, a \"Like\" button — that round trip is exactly the window "+
					"where a second click sneaks through. ", l.T("code", l.Class("inline-code"), "hlivekit.PreemptDisableOn"), " wraps an "+
					"event binding so its element is disabled in the browser's DOM ", l.T("em", "before"), " the click event is even sent to "+
					"the server, closing that window entirely, and then updates the page's own state to match once the handler runs.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "api"},
			l.T("h2", "API"),
			l.T("ul",
				l.T("li", l.T("code", l.Class("inline-code"), "hlivekit.PreemptDisableOn(eb *l.EventBinding) *l.ElementGroup"), " — wrap a click binding so its component disables itself the instant it's clicked."),
			),
			l.T("ul",
				l.T("li", "A submit button still submits its form."),
				l.T("li",
					"With ", inlineCode("l.OnOnce"), ", the button is only disabled once. If you turn it back on it stays on.",
				),
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "use-case"},
			l.T("h2", "Use case"),
			l.T("p",
				"A checkout \"Place Order\" button behind a slow payment call: without preempt-disable, an impatient double-click will run "+
					"the handler twice, and place two orders. Disabling the button on the very first click removes that "+
					"failure mode without you writing any client-side debounce logic.",
			),
			l.T("p",
				"Disabling the button doesn't stop a slow handler from holding up the rest of the page. Use ",
				l.T("a", l.Attrs{"href": "/concepts#async"}, inlineCode("hlive.Async")), " for the slow part. The button stays disabled until "+
					"you turn it back on, so do that when the work has finished.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "code-sample"},
			l.T("h2", "Code sample"),
			l.T("p", "Adapted from the ", l.T("a", l.Attrs{"href": "/examples/preempt"}, "Preempt example"), ":"),
			highlightBlock("go", `btn := l.C("button", "Place Order")

btn.Add(hlivekit.PreemptDisableOn(l.On("click", func(ctx context.Context, _ l.Event) {
	// The button is already disabled in the browser by the time
	// this handler starts running.
	l.Async(ctx, placeOrder, func(_ context.Context, order Order, err error) {
		if err != nil {
			message.Set("Your order wasn't placed, please try again.")
			// Let them try again
			btn.Add(l.AttrsOff{"disabled"})

			return
		}

		message.Set("Thank you! Your order number is " + order.Number)
	})
})))`),
		),
	)
}
