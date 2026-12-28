package page

import l "github.com/SamHennessy/hlive"

// conceptReconnect is the Concepts section on what happens when a browser loses its connection.
func conceptReconnect() *l.Tag {
	return l.T("section", l.Class("content-section"), l.Attrs{"id": "reconnecting"},
		l.T("h2", "Reconnecting"),
		l.T("p",
			"Connections drop, for example when a phone changes from Wi-Fi to mobile data. The browser reconnects by itself, and "+
				"carries on with the same ", inlineCode("PageSession"), ". Anything that either side sent in the meantime is sent again, and "+
				"nothing is done twice. You don't need to do anything to turn this on.",
		),
		l.T("p",
			"Most of the time the user won't notice. If it takes longer than half a second, the page is covered with a \"Reconnecting…\" "+
				"message until it's back.",
		),

		l.T("h3", l.Attrs{"id": "session-gone"}, "When the Session Has Gone"),
		l.T("p",
			"A session can't be resumed if the browser was away for longer than the ",
			l.T("a", l.Attrs{"href": "#ending-a-session"}, inlineCode("DisconnectTimeout")), ", if the server was restarted, or if the "+
				"browser missed more than about 1 MB of changes. The browser then reloads the page by itself:",
		),
		l.T("ul",
			l.T("li",
				"The user gets a new ", inlineCode("Page"), ", so anything you only kept in your components is lost. Save what matters "+
					"somewhere else, such as a database.",
			),
			l.T("li",
				"What the user typed is put back, if the field has an ", inlineCode("id"), " or a ", inlineCode("name"), ". Passwords, "+
					"card details, files, and fields with ", inlineCode(`autocomplete="off"`), " are left empty.",
			),
			l.T("li",
				"It won't reload twice within 10 seconds, in case the reload isn't helping. The user is given a button to reload the page "+
					"instead.",
			),
		),
		l.T("p",
			"The user is also given the button if their session ended because of a ", l.T("a", l.Attrs{"href": "#panics"}, "panic"),
			", or they sent a message that's over the ", l.T("a", l.Attrs{"href": "#max-message-size"}, "maximum size"),
			", as the same thing could happen again.",
		),
		l.T("p",
			"A longer timeout gives users more time to come back, but each session uses memory while it waits, and counts towards your ",
			inlineCode("SessionLimit"), ":",
		),
		highlightBlock("go", `ps := l.NewPageServer(home)
ps.Sessions.DisconnectTimeout = 30 * time.Second`),

		l.T("h3", l.Attrs{"id": "disconnected-message"}, "Changing the Message"),
		l.T("p",
			"The cover has the ID ", inlineCode("hlive-disconnected"), ". Its ", inlineCode("data-state"), " is ",
			inlineCode("reconnecting"), ", or ", inlineCode("failed"), " when the user has to reload the page. The default look is set with "+
				"inline styles, so you need ", inlineCode("!important"), " to change it:",
		),
		highlightBlock("css", `#hlive-disconnected {
	background: rgba(255, 255, 255, 0.8) !important;
}

#hlive-disconnected[data-state="failed"] > div {
	background: #b00020 !important;
	color: #fff !important;
}`),
		l.T("p", "To change the words, add a script to the page's head:"),
		highlightBlock("go", "page.DOM().Head().Add(l.T(\"script\", l.HTML(`"+`
	hlive.text.reconnecting = "Hold on, we're getting you back…";
	hlive.text.failed = "We lost the connection.";
	hlive.text.reload = "Try again";
`+"`)))"),
		l.T("p",
			"The browser keeps trying for as long as the page is open. Set ", inlineCode("hlive.reconnectLimit"),
			" in the same script if you want it to give up after a number of tries.",
		),

		l.T("h3", l.Attrs{"id": "same-html"}, "Render the Same HTML Each Time"),
		l.T("p",
			"Your page is made once for the HTML request, and again for the WebSocket. If they're different, HLive's changes would be made "+
				"in the wrong place. To prevent that, the browser sends a hash of the page it has. If it doesn't match, the server sends the "+
				"whole page again.",
		),
		l.T("p",
			"That's what you want after you've deployed a new version, or if the page came from a CDN and is out of date. But if your page is "+
				"never the same twice, because it has the current time or a random value in it, then it's sent again every time it's loaded. "+
				"HLive logs \"the page has changed\" to ", inlineCode("hlive.LoggerDev"), " when it does this. To fix it, set those values in ",
			l.T("a", l.Attrs{"href": "#lifecycle"}, inlineCode("Mount")), ", as that isn't called for the HTML request.",
		),

		l.T("h3", l.Attrs{"id": "multiple-servers"}, "More Than One Server"),
		l.T("p",
			"You can run HLive on several servers behind a load balancer, and you don't need sticky sessions. The HTML and the WebSocket can "+
				"come from different servers. Once it's connected, a WebSocket stays on the same server.",
		),
		l.T("p",
			"A session is kept in the memory of one server. If a dropped connection comes back to a different one, the page is reloaded, as ",
			l.T("a", l.Attrs{"href": "#session-gone"}, "above"), ". Sticky sessions make that less likely, so they're worth turning on if "+
				"it's easy to do. They don't help when a server is replaced, so don't rely on them to keep a user's data.",
		),
	)
}
