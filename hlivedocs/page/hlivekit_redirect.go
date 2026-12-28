package page

import l "github.com/SamHennessy/hlive"

func HLiveKitRedirect() *l.Page {
	return hkPage("Redirect", "Redirect", "/hlivekit/redirect",
		hkPageHeader("Redirect", "Send the browser to a new URL from a server-side event handler."),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "overview"},
			l.T("h2", "Overview"),
			l.T("p",
				l.T("code", l.Class("inline-code"), "hlivekit.Redirect"), " sets ", l.T("code", l.Class("inline-code"), "window.location.href"),
				" in the browser from an attribute the server adds. Add it to any element from inside an event handler and, as soon as the "+
					"diff carrying it applies, the browser navigates — a full page load, not a WebSocket-only view swap, so it works just as "+
					"well for leaving the app entirely as it does for moving between its own pages.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "api"},
			l.T("h2", "API"),
			l.T("ul",
				l.T("li", l.T("code", l.Class("inline-code"), "hlivekit.Redirect(url string) l.Attributer"), " — navigate the browser to ", l.T("code", l.Class("inline-code"), "url"), "."),
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "use-case"},
			l.T("h2", "Use case"),
			l.T("p",
				"After a login form succeeds, send the user on to their dashboard. After deleting a resource, send them back to its list "+
					"page rather than leaving them looking at a now-empty detail view.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "code-sample"},
			l.T("h2", "Code sample"),
			highlightBlock("go", `form.Add(l.PreventDefault(), l.On("submit", func(ctx context.Context, e l.Event) {
	user, err := login(email.Get(), password.Get())
	if err != nil {
		errMessage.Set(err.Error())

		return
	}

	form.Add(hlivekit.Redirect("/dashboard"))
}))`),
		),
	)
}
