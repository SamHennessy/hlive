package page

import l "github.com/SamHennessy/hlive"

func Security() *l.Page {
	page := l.NewPage()

	DocPage(page, "HLive - Security", "Security", "/security",
		l.T("div", l.Class("page-header"),
			l.T("h1", l.Class("page-title"), "Security"),
			l.T("p", l.Class("page-subtitle"), "How HLive stops other sites from acting as your users, and what's left for you to do."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "csrf"},
			l.T("h2", "Requests From Other Sites"),
			l.T("p",
				"When a user is logged in to your site, another site can try to make their browser send you a request. The browser may add your "+
					"cookies to it, so it looks like the user did it. This is called cross-site request forgery (CSRF), and it's often stopped by "+
					"adding a secret token to each form.",
			),
			l.T("p",
				"You don't need a token for HLive. Your event handlers can only be called using the page's WebSocket, and browsers say which site is "+
					"opening one. If it's not the site that the page is on, the connection is refused. A different port or subdomain counts as another site.",
			),

			l.T("h3", l.Attrs{"id": "page-function"}, "Don't Change Data in the Page Function"),
			l.T("p",
				"Any site can link to your page, and your page function is called before the connection is checked. Only use it to read data. ",
				inlineCode("Mount"), " and event handlers are only called after the check.",
			),

			l.T("h3", l.Attrs{"id": "check-origin"}, "Keep the Check"),
			l.T("p",
				"You can replace the check with ", inlineCode("Upgrader.CheckOrigin"), ". Don't use one that always returns ", inlineCode("true"),
				", even though it's often suggested. Any site could then open your page as the user, read it, and call its event handlers.",
			),

			l.T("h3", l.Attrs{"id": "proxies"}, "If You Use a Proxy"),
			l.T("p",
				"The check compares the browser's ", inlineCode("Origin"), " header with the ", inlineCode("Host"), " header. Some proxies change ",
				inlineCode("Host"), ", and then every connection is refused: the page is shown, but then it says \"Reconnecting…\". There's a warning in ",
				l.T("a", l.Attrs{"href": "/debugging#logging"}, "your logs"), " that says \"request origin not allowed\", with both headers.",
			),
			l.T("p",
				"It's best to have the proxy pass on the original ", inlineCode("Host"), ". Caddy does this already. For nginx add ",
				inlineCode("proxy_set_header Host $host;"), ". If you can't change the proxy, list the address that your users see:",
			),
			highlightBlock("go", `ps := l.NewPageServer(home)
ps.Upgrader.CheckOrigin = func(r *http.Request) bool {
	return r.Header.Get("Origin") == "https://www.example.com"
}`),

			l.T("h3", l.Attrs{"id": "html-forms"}, "Your Other Handlers"),
			l.T("p",
				"This is only for HLive pages. If you also have normal HTML forms, or an API that uses cookies, protect those with Go's ",
				externalLink("https://pkg.go.dev/net/http#CrossOriginProtection", "http.CrossOriginProtection"), ":",
			),
			highlightBlock("go", `mux := http.NewServeMux()
mux.Handle("/", l.NewPageServer(home))
mux.HandleFunc("POST /login", login)

err := http.ListenAndServe(":3000", http.NewCrossOriginProtection().Handler(mux))`),
			l.T("p",
				"It's fine to have your HLive pages behind it too, but it doesn't replace the check above. A WebSocket starts as a ",
				inlineCode("GET"), ", and it allows all of those.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "framing"},
			l.T("h2", "Showing Your Page Inside Another Site"),
			l.T("p",
				"Another site can put your page in an ", inlineCode("iframe"), ", make it invisible, and get the user to click on something that's "+
					"under it. This is called clickjacking. It's your real page, so it connects and the click works. A CSRF token wouldn't stop it.",
			),
			l.T("p",
				"Browsers don't usually send your login cookie in this case, but they will if it's set with ", inlineCode("SameSite=None"),
				", or if the other site is one of your own subdomains. HLive doesn't block this, as you may want your page to be used in other sites. "+
					"To only allow your own site, add a header:",
			),
			highlightBlock("go", `func ownFramesOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "frame-ancestors 'self'")
		next.ServeHTTP(w, r)
	})
}

http.Handle("/", ownFramesOnly(l.NewPageServer(home)))`),
			l.T("p", "Use ", inlineCode("'none'"), " instead of ", inlineCode("'self'"), " if you don't use frames at all."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "session-id"},
			l.T("h2", "Keep Session IDs Secret"),
			l.T("p",
				"Each ", l.T("a", l.Attrs{"href": "/concepts#pagesession"}, inlineCode("PageSession")), " has a random ID that can't be guessed. "+
					"The browser uses it to ", l.T("a", l.Attrs{"href": "/concepts#reconnecting"}, "reconnect"), " to its session, so anyone who has "+
					"it can take over the session until it ends. HLive doesn't put it in URLs, and only logs the first 8 characters.",
			),
			l.T("p",
				"If you use ", inlineCode("page.GetSessionID()"), ", don't show it to other users, and don't log all of it.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "compression"},
			l.T("h2", "Compression and Secrets"),
			l.T("p",
				"Compressing a page that has a secret on it can let someone work out the secret. See ",
				l.T("a", l.Attrs{"href": "/concepts#compression"}, "Compression"), " for when it's safe.",
			),
		),

		l.T("div", l.Class("pagination"),
			l.T("a", l.Attrs{"href": "/debugging"}, "← Debugging"),
			l.T("a", l.Attrs{"href": "/known-issues"}, "Known Issues →"),
		),
	)

	return page
}
