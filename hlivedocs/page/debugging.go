package page

import l "github.com/SamHennessy/hlive"

func Debugging() *l.Page {
	page := l.NewPage()

	DocPage(page, "HLive - Debugging", "Debugging", "/debugging",
		"How to see what HLive is doing, in the server's logs and in the browser.",

		l.T("section", l.Class("content-section"), l.Attrs{"id": "logging"},
			l.T("h2", "Logging"),
			l.T("p", "HLive uses Go's ", inlineCode("log/slog"), ". There are three loggers, and you can replace any of them:"),
			l.T("ul",
				l.T("li",
					inlineCode("hlive.LoggerDev"), " tells you about mistakes in your code: a value that can't be added to a page, a slow event "+
						"handler, or a component that's on more than one page. Look here first. It's written to stderr as text.",
				),
				l.T("li",
					inlineCode("hlive.Logger"), " is for problems while running, like a panic, or a connection that was refused. Keep this one in "+
						"production. It's written to stderr as JSON.",
				),
				l.T("li",
					"Each page has its own logger, for the details of what that page is doing. It's off until you set it.",
				),
			),
			l.T("p", "To see everything for one page, including each message sent to the browser, use HLive's trace level:"),
			highlightBlock("go", `logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
	Level: l.LevelTrace, // Lower than slog.LevelDebug, there's a lot of it
}))

page := l.NewPage()
page.SetLogger(logger)`),
			l.T("p",
				"Those messages have the data that's on the page, so don't leave this on in production. To add something to all of a page's logs, like "+
					"a user ID, pass it ", inlineCode("logger.With(...)"), ".",
			),
			l.T("p", "The global loggers are used by every session. Set them once, before you start the server:"),
			highlightBlock("go", `func main() {
	l.Logger = logger
	l.LoggerDev = slog.New(slog.DiscardHandler) // Not needed in production

	http.Handle("/", l.NewPageServer(home))
	// ...
}`),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "observer"},
			l.T("h2", "A Running App"),
			l.T("p",
				"To see what each session is doing, along with the runtime and your logs, add the ",
				l.T("a", l.Attrs{"href": "/observer"}, "observer"), " dashboard.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "in-the-browser"},
			l.T("h2", "In the Browser"),
			l.T("p", "Open your browser's developer tools. These are the places to look:"),
			l.T("ul",
				l.T("li",
					l.T("strong", "Elements: "), "a component has its ID in ", inlineCode("hid"), ", and its event bindings in ", inlineCode("hon"),
					". If there's no ", inlineCode("hon"), ", the browser won't send any events for it.",
				),
				l.T("li",
					l.T("strong", "Network: "), "find the WebSocket request, it has ", inlineCode("hlive=1"), " in its URL. Its messages are "+
						"everything that's sent in both directions. If there's nothing when you click, the problem is in the browser. If the click "+
						"is sent but nothing comes back, look at your handler.",
				),
				l.T("li",
					l.T("strong", "Console: "), "HLive's script is available as ", inlineCode("hlive"), ". ", inlineCode("hlive.ready"),
					" is true once the page is connected and can send events.",
				),
			),

			l.T("h3", l.Attrs{"id": "reading-messages"}, "Reading the Messages"),
			l.T("p", "A change to the page has six parts, separated by ", inlineCode("|"), ":"),
			l.T("div", l.Class("code-block"), l.T("code", "d|u|5|>0|t|Clicks: 1")),
			l.T("ol",
				l.T("li", inlineCode("d"), " for a change to the page. ", inlineCode("s"), " is about the session, and ", inlineCode("r"), " about the connection."),
				l.T("li", "Create (", inlineCode("c"), "), update (", inlineCode("u"), "), delete (", inlineCode("d"), "), or move (", inlineCode("m"), ")."),
				l.T("li", "The ID of the component to start from, or ", inlineCode("doc"), " for the whole page."),
				l.T("li", "How to get to the node from there. ", inlineCode(">0>2"), " is the third child of the first child."),
				l.T("li", "Text (", inlineCode("t"), "), HTML (", inlineCode("h"), "), an attribute (", inlineCode("a"), "), or the new position (", inlineCode("i"), "). It's empty when deleting a node."),
				l.T("li", "The content. A line break is sent as ", inlineCode(`\n`), ", and a backslash as ", inlineCode(`\\`), "."),
			),
			l.T("p", "To see them in the console as they arrive, add this to your page while you're developing:"),
			highlightBlock("go", `page.DOM().Head().Add(l.T("script", l.HTML(`+"`"+`
	hlive.debug = true;
	hlive.beforeProcessMessage.set("log", (msg) => {
		console.log(msg);

		return msg;
	});
`+"`"+`)))`),
			l.T("p",
				inlineCode("hlive.debug"), " shows HLive's own log messages in the console, like when it connects or can't find a node. They're "+
					"also sent to the server, and are in the page's log as \"ws log\".",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "common-problems"},
			l.T("h2", "Common Problems"),
			l.T("ul",
				l.T("li",
					l.T("strong", "The change is in the wrong place, or \"child not found\" is logged. "), "The browser's page isn't the same as the "+
						"server's. It's usually ", l.T("a", l.Attrs{"href": "/known-issues#invalid-html"}, "invalid HTML"), ", or a script or browser "+
						"extension that changed the page.",
				),
				l.T("li",
					l.T("strong", "The value changed but the page didn't. "), "Check that you added the ", inlineCode("l.Box"), " to the page, and "+
						"not the value from it. If it was changed outside of an event handler, use ",
					l.T("a", l.Attrs{"href": "/concepts#do"}, inlineCode("hlive.Do")), ". If it was changed in ", inlineCode("Mount"), ", see ",
					l.T("a", l.Attrs{"href": "/concepts#mount-order"}, "Changing Other Parts of the Page"), ".",
				),
				l.T("li",
					l.T("strong", "A field still has the user's text in it. "), "Use ", l.T("a", l.Attrs{"href": "/hlivekit/reset-field"}, "Reset Field"), ".",
				),
				l.T("li",
					l.T("strong", "The page jumps, or loses what was typed, just after it loads. "), "It's a different page each time it's made. See ",
					l.T("a", l.Attrs{"href": "/concepts#same-html"}, "Render the Same HTML Each Time"), ".",
				),
				l.T("li",
					l.T("strong", "The page stops responding for a while. "), "Look for \"slow handler\" in the logs, and use ",
					l.T("a", l.Attrs{"href": "/concepts#async"}, inlineCode("hlive.Async")), " for the slow part.",
				),
				l.T("li",
					l.T("strong", "\"You've been disconnected\" is shown straight away. "), "There was probably a panic. It's in the logs, with a stack trace.",
				),
				l.T("li",
					l.T("strong", "\"Reconnecting…\" is shown soon after the page loads. "), "The browser can't connect. Look for \"websocket refused\" "+
						"in the logs. If it says \"request origin not allowed\", see ",
					l.T("a", l.Attrs{"href": "/security#proxies"}, "If You Use a Proxy"), ". If it says \"'upgrade' token not found\", you have a "+
						"proxy that isn't passing on WebSockets.",
				),
			),
		),

		l.T("div", l.Class("pagination"),
			l.T("a", l.Attrs{"href": "/plugins"}, "← Plugins"),
			l.T("a", l.Attrs{"href": "/security"}, "Security →"),
		),
	)

	return page
}
