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
			l.T("h2", "Add It to Your App"),
			l.T("p",
				"The observer is the ", inlineCode("hliveobserver"), " package, which is part of HLive, so there's nothing extra to install. "+
					"It works with web apps that use a ", inlineCode("PageServer"), ", not with Wails apps.",
			),
			highlightBlock("bash", `go get github.com/SamHennessy/hlive@latest`),
			l.T("p",
				"There are three things to do: collect your logs, record your HTTP requests, and mount the dashboard with the ",
				inlineCode("Sessions"), " of your ", inlineCode("PageServer"), ".",
			),
			highlightBlock("go", `func main() {
	// 1. Keep recent logs, and still write them to stderr
	logs := hliveobserver.NewLogBuffer(500)
	handler := logs.Wrap(slog.NewTextHandler(os.Stderr, nil))
	// Your app's logs
	slog.SetDefault(slog.New(handler))
	// HLive's: panics, and mistakes like slow event handlers
	l.Logger = slog.New(handler)
	l.LoggerDev = slog.New(handler)

	// 2. Record HTTP requests
	traffic := hliveobserver.NewTraffic(200)

	// 3. Mount the dashboard
	home := l.NewPageServer(homePage)

	mux := http.NewServeMux()
	mux.Handle("/", home)
	observer := hliveobserver.New(context.Background(), hliveobserver.Config{
		Sessions: []hliveobserver.Sessions{
			{Name: "app", Store: home.Sessions},
		},
		Logs:    logs,
		Traffic: traffic,
	})
	mux.Handle("/debug/hlive/", requireAdmin(observer))

	// Around the router, to group requests by route
	log.Fatal(http.ListenAndServe(":3000", traffic.Middleware(mux)))
}`),
			l.T("p",
				"Then open ", inlineCode("/debug/hlive/"), ". You can use any path, as long as it ends with a slash. ",
				inlineCode("requireAdmin"), " is yours to write, see below.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "access"},
			l.T("h2", "Choose Who Can Get In"),
			l.T("h3", l.Attrs{"id": "login"}, "Use Your Own Login"),
			l.T("p", "Wrap the handler with the check that your app already has for administrators."),
			highlightBlock("go", `func requireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// isAdmin is your own check of who's logged in
		if !isAdmin(r) {
			http.NotFound(w, r)

			return
		}

		next.ServeHTTP(w, r)
	})
}`),
			l.T("p",
				"The check also runs when the dashboard opens its WebSocket. A browser sends cookies with that, but your code can't "+
					"add other headers to it, so use a cookie.",
			),
			l.T("h3", l.Attrs{"id": "private-address"}, "Or Use a Private Address"),
			l.T("p", "If your app doesn't have a login, serve the dashboard on an address that only the server itself can reach. "+
				"Do this instead of adding it to your app's router, so remove that line."),
			highlightBlock("go", `admin := http.NewServeMux()
admin.Handle("/debug/hlive/", observer) // what hliveobserver.New returned

go func() {
	log.Println(http.ListenAndServe("localhost:3001", admin))
}()`),
			l.T("p", "From your computer, make a tunnel to the server, then open ", inlineCode("http://localhost:3001/debug/hlive/"), "."),
			highlightBlock("bash", `ssh -L 3001:localhost:3001 you@your-server`),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "config"},
			l.T("h2", "Settings"),
			l.T("p", "Everything in ", inlineCode("Config"), " is optional."),
			l.T("ul",
				l.T("li", inlineCode("Sessions"), ": the session stores to show, each with a name."),
				l.T("li", inlineCode("Logs"), " and ", inlineCode("Traffic"), ": without them, those parts of the dashboard are empty."),
				l.T("li", inlineCode("Actions"), ": allow changes, see ", l.T("a", l.Attrs{"href": "#actions"}, "Actions"), ". Off by default."),
				l.T("li", inlineCode("Title"), ": the dashboard's heading."),
				l.T("li", inlineCode("Links"), ": links at the top, back to your app for example."),
				l.T("li", inlineCode("SampleInterval"), ": how often memory and the like are measured. A second by default."),
				l.T("li", inlineCode("IncludeSelf"), ": also list the dashboard's own sessions."),
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "page-servers"},
			l.T("h2", "More Than One PageServer"),
			l.T("p", "Add each one to ", inlineCode("Sessions"), " with its own name."),
			highlightBlock("go", `Sessions: []hliveobserver.Sessions{
	{Name: "home", Store: home.Sessions},
	{Name: "admin", Store: admin.Sessions},
},`),
			l.T("p",
				"If you make a ", inlineCode("PageServer"), " for each request, for example to give the page a value from the URL, "+
					"give them all one store, and give that store to the observer.",
			),
			highlightBlock("go", `store := l.NewPageSessionStore()

mux.HandleFunc("/users/{id}", func(w http.ResponseWriter, r *http.Request) {
	page := func() *l.Page { return userPage(r.PathValue("id")) }
	server := l.NewPageServerWithSessionStore(page, store)
	server.ServeHTTP(w, r)
})

// In hliveobserver.Config:
//	Sessions: []hliveobserver.Sessions{{Name: "users", Store: store}},`),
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

		l.T("section", l.Class("content-section"), l.Attrs{"id": "troubleshooting"},
			l.T("h2", "If Something's Missing"),
			l.T("ul",
				l.T("li", l.T("strong", "No sessions: "), "the store you gave isn't the one your pages use. See ",
					l.T("a", l.Attrs{"href": "#page-servers"}, "More Than One PageServer"), "."),
				l.T("li", l.T("strong", "No logs: "), "only what's written through the handler from ", inlineCode("Wrap"), " is kept."),
				l.T("li", l.T("strong", "The app hangs when it logs: "), "don't pass ", inlineCode("slog.Default().Handler()"), " to ",
					inlineCode("Wrap"), " and then call ", inlineCode("slog.SetDefault"), ". It deadlocks. Use a handler of your own."),
				l.T("li", l.T("strong", "The dashboard doesn't update: "), "it uses a WebSocket, so a proxy in front of your app has to "+
					"allow them on this path too."),
			),
		),

		l.T("div", l.Class("pagination"),
			l.T("a", l.Attrs{"href": "/debugging"}, "← Debugging"),
			l.T("a", l.Attrs{"href": "/htmltohlive"}, "HTML to HLive →"),
		),
	)

	return page
}
