package page

import l "github.com/SamHennessy/hlive"

func Observer() *l.Page {
	page := l.NewPage()

	DocPage(page, "HLive - Observer", "Observer", "/observer",
		"A dashboard that shows what a running HLive app is doing: its sessions, the Go runtime, goroutines, logs, and traffic.",

		l.T("section", l.Class("content-section"), l.Attrs{"id": "security"},
			l.T("h2", "Keep It Private"),
			l.T("p",
				"The observer shows stack traces, your logs, the paths that people are visiting, and what your program was built from. ",
				l.T("strong", "Put it behind a login, or only listen on an address that the public can't reach."),
				" It doesn't have a login of its own.",
			),
			l.T("p",
				"Session IDs are never shown, only the first 8 characters. It can't change anything unless you turn on ", inlineCode("Actions"), ".",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "setup"},
			l.T("h2", "Set Up"),
			l.T("p",
				"The observer is in the ", inlineCode("hliveobserver"), " package. It's a handler, so mount it at a path that ends with a slash. "+
					"Give it the ", inlineCode("Sessions"), " of each ", inlineCode("PageServer"), " that you want to see.",
			),
			highlightBlock("go", `func main() {
	logs := hliveobserver.NewLogBuffer(500)
	// Panics and refused connections
	l.Logger = slog.New(logs.Wrap(slog.NewJSONHandler(os.Stderr, nil)))
	// Mistakes, like slow event handlers
	l.LoggerDev = slog.New(logs.Wrap(slog.NewTextHandler(os.Stderr, nil)))

	traffic := hliveobserver.NewTraffic(200)

	home := l.NewPageServer(homePage)

	mux := http.NewServeMux()
	mux.Handle("/", home)
	mux.Handle("/debug/hlive/", requireAdmin(hliveobserver.New(context.Background(), hliveobserver.Config{
		Sessions: []hliveobserver.Sessions{{Name: "app", Store: home.Sessions}},
		Logs:     logs,
		Traffic:  traffic,
	})))

	log.Fatal(http.ListenAndServe(":3000", traffic.Middleware(mux)))
}`),
			l.T("p",
				inlineCode("requireAdmin"), " is your own middleware. Everything in ", inlineCode("Config"), " is optional: without ",
				inlineCode("Logs"), " or ", inlineCode("Traffic"), " those parts of the dashboard are empty.",
			),
			l.T("p",
				"If you make a ", inlineCode("PageServer"), " for each request, give them one shared ", inlineCode("PageSessionStore"),
				", and give that to the observer.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "tabs"},
			l.T("h2", "What It Shows"),
			l.T("ul",
				l.T("li", l.T("strong", "Overview: "), "memory, goroutines, garbage collection pauses, sessions, and requests a second over time, and totals for each app."),
				l.T("li", l.T("strong", "Sessions: "), "each session's page, state, waiting messages, running event handler, and how much it has sent. "+
					"A session that's been busy for more than a second, or has a lot waiting, is highlighted."),
				l.T("li", l.T("strong", "Goroutines: "), "goroutines grouped by their stack."),
				l.T("li", l.T("strong", "Logs & Traffic: "), "recent log records, and HTTP requests by route. WebSockets aren't counted."),
				l.T("li", l.T("strong", "System: "), "the Go version, dependencies, and build settings. Compiler and linker flags are left out, "+
					"as they're sometimes used for secrets."),
			),
			l.T("p", "Press ", inlineCode("1"), " to ", inlineCode("5"), " to change tab, ", inlineCode("/"), " to search, and ",
				inlineCode("p"), " to pause."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "actions"},
			l.T("h2", "Actions"),
			l.T("p",
				"Set ", inlineCode("Actions: true"), " to be able to end a session, run the garbage collector, and clear the logs and traffic. "+
					"Each one is logged with ", inlineCode("hlive.Logger"), ". Anyone who can see the dashboard can use them.",
			),
			l.T("p",
				"Ending a session makes its browser load the page again, so what was only in your Go values is lost. It can't stop an event handler "+
					"that's already running.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "snapshots"},
			l.T("h2", "Using the Numbers Yourself"),
			l.T("p",
				inlineCode("PageSessionStore.Snapshot"), " has what the dashboard shows about sessions, to send to your own monitoring. It never "+
					"waits for a session, so it's safe to call from anywhere.",
			),
			highlightBlock("go", `snap := home.Sessions.Snapshot()

slog.Info("sessions", "count", snap.Count, "limit", snap.Limit, "panics", snap.Panics)

for _, sess := range snap.Sessions {
	if !sess.BusySince.IsZero() && time.Since(sess.BusySince) > 10*time.Second {
		slog.Warn("stuck session", "sess", sess.LogID, "handler", sess.Handler)
	}
}`),
		),

		l.T("div", l.Class("pagination"),
			l.T("a", l.Attrs{"href": "/debugging"}, "← Debugging"),
			l.T("a", l.Attrs{"href": "/security"}, "Security →"),
		),
	)

	return page
}
