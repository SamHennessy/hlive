package page

import l "github.com/SamHennessy/hlive"

func HowItWorks() *l.Page {
	page := l.NewPage()

	DocPage(page, "HLive - How It Works", "How It Works", "/how-it-works",
		l.T("div", l.Class("page-header"),
			l.T("h1", l.Class("page-title"), "How It Works"),
			l.T("p", l.Class("page-subtitle"), "What happens between a click in the browser and your Go code. You only need to know some Go, and what HTML is."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "how-we-got-here"},
			l.T("h2", "How We Got Here"),
			l.T("p", "There have been a few answers to the question of where a web page's program runs:"),
			l.T("ol",
				l.T("li",
					l.T("strong", "On the server, once per page. "), "The browser asks for a page, and a program, like a CGI script, prints HTML and exits. "+
						"To change anything the browser has to ask for a whole new page. It's simple, but the page is like a printout.",
				),
				l.T("li",
					l.T("strong", "Some of it in the browser. "), "The browser turns HTML into the DOM, a tree of objects in memory with one for each tag. "+
						"JavaScript in the page can change that tree, and what's on the screen changes with it, without a new page. You now have "+
						"two programs, and what each of them knows has to be kept the same.",
				),
				l.T("li",
					l.T("strong", "Most of it in the browser. "), "Finding and changing the right parts of the tree by hand gets hard as a page grows. With "+
						"a library like React you describe what the page should look like, and it works out what to change. The server mostly "+
						"sends data. There are still two programs, and the one in the browser is now the large one.",
				),
				l.T("li",
					l.T("strong", "Back on the server, but it stays running. "), "This is what HLive does, and Phoenix LiveView before it. You still describe "+
						"what the page should look like, but on the server. A small script in the browser, that you don't write or change, sends "+
						"what the user does to the server and makes the changes that come back.",
				),
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "the-idea"},
			l.T("h2", "The Idea"),
			l.T("p",
				"All of your program is on the server, and it's written in Go. The browser is used as a screen, a keyboard, and a mouse.",
			),
			l.T("p", "We'll follow one button, that counts how many times it's been clicked:"),
			highlightBlock("go", `func home() *l.Page {
	count := l.Box(0)

	page := l.NewPage()
	page.DOM().Body().Add(
		l.C("button", "Clicks: ", count, l.On("click", func(context.Context, l.Event) {
			count.Lock(func(v int) int { return v + 1 })
		})),
	)

	return page
}`),
			l.T("ul",
				l.T("li", inlineCode("l.NewPage()"), " makes the tags that every page has, like ", inlineCode("body"), "."),
				l.T("li", inlineCode(`l.C("button", ...)`), " makes a ", inlineCode("<button>"), " tag. What follows is what goes in it."),
				l.T("li", inlineCode("l.On"), " says which function to call when the button is clicked."),
				l.T("li",
					inlineCode("l.Box"), " holds a value that can change. The button has the box in it, not a copy of the number, so it always "+
						"shows what's in the box now.",
				),
			),
			l.T("p", "Nothing here tells the browser to change the text. The handler only changes the number."),

			l.T("h3", l.Attrs{"id": "desktop-programs"}, "If You've Written Desktop Programs"),
			l.T("p",
				"This should look familiar. You make a window with a button in it, give the button a handler, and keep what you need in variables. "+
					"HLive runs the loop that waits for events. The difference is that the window is in a browser, on another computer.",
			),
			l.T("p",
				"It's also a little like an immediate mode GUI, as you don't update the button yourself, you only change the data. But your code "+
					"doesn't draw the page again each time. ", inlineCode("home"), " makes the page once, and HLive keeps it and looks for what's different.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "step-by-step"},
			l.T("h2", "Step by Step"),
			l.T("p", "These are the messages that matter, from opening the page to the number changing:"),
			l.T("div", l.Class("code-block"), l.T("code", `Browser                                Server

  1.  ──── GET / ───────────────────▶  home() makes a page
      ◀─── the page as HTML ─────────  and throws it away

  2.  ──── open a WebSocket ────────▶  home() makes a page
                                       and keeps it

  3.  ──── "5-1 was clicked" ───────▶  your handler runs
  4.                                   what's different?
  5.  ◀─── "change this text" ───────`)),

			l.T("h3", l.Attrs{"id": "step-html"}, "1. The Browser Asks for the Page"),
			l.T("p",
				"This is a normal HTTP request. HLive calls ", inlineCode("home"), ", turns the page into HTML, and sends it. That's all this ",
				inlineCode("Page"), " is for, so it's then thrown away. The user can already see the page:",
			),
			highlightBlock("html", `<button hid="5" hon="5-1|click">Clicks: 0</button>`),
			l.T("p",
				"HLive added two attributes. ", inlineCode("hid"), " is the component's ID, and ", inlineCode("hon"), " says that there's a handler "+
					"for clicks, with its own ID.",
			),

			l.T("h3", l.Attrs{"id": "step-connect"}, "2. The Browser Connects"),
			l.T("p",
				"A small script in the page opens a WebSocket, a connection that stays open so that both sides can send messages at any time. "+
					"HLive calls ", inlineCode("home"), " again. This time the ", inlineCode("Page"), " is kept in memory for as long as the user "+
					"is connected. It belongs to this one browser tab, so ", inlineCode("count"), " can be a simple variable.",
			),

			l.T("h3", l.Attrs{"id": "step-event"}, "3. The User Clicks"),
			l.T("p", "The script sends a message with the ID of the handler (we've left out the mouse position):"),
			highlightBlock("javascript", `{"t": "e", "i": "5-1"}`),
			l.T("p", "HLive finds the handler with that ID and calls it. It's your Go function, so it can use your database, or anything else on the server."),

			l.T("h3", l.Attrs{"id": "step-diff"}, "4. HLive Works Out What Changed"),
			l.T("p",
				"The browser has its tree of tags, the DOM. HLive has a tree of the same tags on the server, often called a virtual DOM. It also "+
					"remembers what it last sent. After your handler returns, it compares the two:",
			),
			l.T("div", l.Class("code-block"), l.T("code", `What the browser has      What the page is now

body                      body
└─ button                 └─ button
   └─ "Clicks: 0"            └─ "Clicks: 1"   ◀─ different`)),
			l.T("p", "This is called a diff. Only the button's text is different, so that's all it sends:"),
			l.T("div", l.Class("code-block"), l.T("code", "d|u|5|>0|t|Clicks: 1")),
			l.T("p",
				"It says: a difference (", inlineCode("d"), "), update (", inlineCode("u"), "), in component ", inlineCode("5"), ", its first child (",
				inlineCode(">0"), "), the text (", inlineCode("t"), "). The last part is the new text.",
			),

			l.T("h3", l.Attrs{"id": "step-apply"}, "5. The Browser Makes the Change"),
			l.T("p",
				"The script finds the button and changes its text. Nothing else on the page is touched, so the user keeps their place and anything "+
					"they've typed. Steps 3 to 5 are repeated for each event.",
			),
			l.T("p",
				"The server can also start at step 4, without the user doing anything. That's how you'd show a clock, or a message from another "+
					"user. See ", l.T("a", l.Attrs{"href": "/concepts#async-and-do"}, "Async and Do"), ".",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "performance-goals"},
			l.T("h2", "Performance Goals"),
			l.T("ul",
				l.T("li",
					l.T("strong", "Show the page quickly. "), "The first response is complete HTML, so there's something to read before any "+
						"script has run.",
				),
				l.T("li",
					l.T("strong", "Download very little. "), "An empty page is about 17 KB, or 6 KB if it's compressed. That includes all of HLive's "+
						"JavaScript, and it doesn't grow with the amount of Go code you write.",
				),
				l.T("li",
					l.T("strong", "Only send what changed. "), "The update above is 21 bytes. The user's device doesn't have to work out what to do, "+
						"so it can be an old phone.",
				),
				l.T("li",
					l.T("strong", "Be fast without you thinking about it. "), "Rendering the whole page after each event should be quick enough for "+
						"most pages. See ", l.T("a", l.Attrs{"href": "/concepts#performance"}, "Performance"), " for when it isn't.",
				),
			),
			l.T("p", "This has a price, so it's not right for everything:"),
			l.T("ul",
				l.T("li",
					l.T("strong", "Every event goes to the server and back. "), "It's hard to notice if the server is near the user. If it's far "+
						"away there's a delay before anything changes. For the few things that can't wait, use CSS or a ",
					l.T("a", l.Attrs{"href": "/plugins#preempt"}, "preempt"), ".",
				),
				l.T("li",
					l.T("strong", "It needs a connection. "), "The page can't be used offline, or for things that need to be smooth, like a game or a "+
						"drawing app.",
				),
				l.T("li",
					l.T("strong", "Each open tab uses memory on the server. "), "How much depends on the size of the page, and what you keep for it.",
				),
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "webassembly"},
			l.T("h2", "Why Not WebAssembly?"),
			l.T("p",
				"Go can be compiled to WebAssembly (WASM) and run in the browser. That also lets you avoid JavaScript, but it doesn't fit the "+
					"goals above:",
			),
			l.T("ul",
				l.T("li",
					l.T("strong", "It's a large download. "), "A Go program that only prints \"hi\" is about 2.4 MB, or 700 KB compressed. That's "+
						"over 100 times the size of an empty HLive page, and it grows with your code and the packages it uses.",
				),
				l.T("li",
					l.T("strong", "Nothing works until it's loaded. "), "The browser has to download it and start it before your code can do anything.",
				),
				l.T("li",
					l.T("strong", "You still need an API. "), "Your code is on the user's device, so it can't use your database or be trusted with "+
						"secrets. You have to write a server for it to talk to, and keep the two in step.",
				),
				l.T("li",
					l.T("strong", "It can't change the page by itself. "), "WebAssembly has to go through JavaScript to do that.",
				),
			),
			l.T("p",
				"It's a better choice than HLive if your app has to work offline, or does a lot of work on the user's device, like editing images.",
			),
		),

		l.T("div", l.Class("pagination"),
			l.T("a", l.Attrs{"href": "/tutorial"}, "← Quick Start Tutorial"),
			l.T("a", l.Attrs{"href": "/concepts"}, "Concepts →"),
		),
	)

	return page
}
