package page

import l "github.com/SamHennessy/hlive"

// conceptRequest is the Concepts section on using the HTTP request and response with a page.
func conceptRequest() *l.Tag {
	return l.T("section", l.Class("content-section"), l.Attrs{"id": "using-the-request"},
		l.T("h2", "Using the Request"),
		l.T("p",
			"Your page function doesn't have any parameters. To use something from the request, like the path or a cookie, make the ",
			inlineCode("PageServer"), " in your own handler:",
		),
		highlightBlock("go", `// Shared by every request, so that a dropped connection can be resumed
sessions := l.NewPageSessionStore()

http.HandleFunc("/products/{id}", func(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	ps := l.NewPageServerWithSessionStore(func() *l.Page {
		return product(id)
	}, sessions)

	ps.ServeHTTP(w, r)
})`),
		l.T("p",
			"This runs for both of the ", l.T("a", l.Attrs{"href": "#html-vs-websocket"}, "requests that are made for a page"),
			". The path, query parameters, and cookies are the same in both, so you'll make the same page.",
		),
		l.T("p",
			"Copy the values you need, instead of using the request in your event handlers. They're from when the browser connected, and "+
				"aren't updated if it ", l.T("a", l.Attrs{"href": "#reconnecting"}, "reconnects"), ". If a user's access can be taken away "+
				"while they have the page open, check it again in your event handlers.",
		),

		l.T("h3", l.Attrs{"id": "using-the-response"}, "Using the Response"),
		l.T("p",
			"You can only change the response to the first request, the one for the HTML. Set any cookies, headers, or status code before "+
				"you call ", inlineCode("ServeHTTP"), ". For example, to use a 404 status when there's no product:",
		),
		highlightBlock("go", `ps.Compress = found

// Not for the WebSocket request
if !found && r.URL.Query().Get("hlive") == "" {
	w.WriteHeader(http.StatusNotFound)
}

ps.ServeHTTP(w, r)`),
		l.T("ul",
			l.T("li",
				"On the WebSocket request, cookies and headers are ignored. Calling ", inlineCode("WriteHeader"),
				" stops the browser from connecting.",
			),
			l.T("li",
				"Turn off ", l.T("a", l.Attrs{"href": "#compression"}, inlineCode("Compress")), " if you call ", inlineCode("WriteHeader"),
				". It's too late to tell the browser that the page is compressed, so it would show the compressed data.",
			),
			l.T("li",
				"There's no response in an event handler. To set a cookie, ", l.T("a", l.Attrs{"href": "/hlivekit/redirect"}, "redirect"),
				" the browser to a normal HTTP handler that sets it.",
			),
		),
	)
}
