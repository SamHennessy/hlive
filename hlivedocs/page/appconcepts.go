package page

import l "github.com/SamHennessy/hlive"

// AppConcepts is what's the same in an app on every platform.
func AppConcepts() *l.Page {
	page := l.NewPage()

	DocPage(page, "HLive - App Concepts", "App Concepts", "/app-concepts",
		l.T("div", l.Class("page-header"),
			l.T("h1", l.Class("page-title"), "App Concepts"),
			l.T("p", l.Class("page-subtitle"), "How an HLive page works when it's in an app. It's the same on every platform."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "overview"},
			l.T("p", "To make your first app, follow the guide for its platform, and come back here when you want to know more:"),
			l.T("ul",
				l.T("li", l.T("a", l.Attrs{"href": "/macos-apps"}, "macOS")),
				l.T("li", l.T("a", l.Attrs{"href": "/windows-apps"}, "Windows")),
				l.T("li", l.T("a", l.Attrs{"href": "/linux-apps"}, "Linux")),
				l.T("li", l.T("a", l.Attrs{"href": "/ios-apps"}, "iOS")),
				l.T("li", l.T("a", l.Attrs{"href": "/android-apps"}, "Android")),
			),
			l.T("p", l.T("a", l.Attrs{"href": "/multi-platform"}, "Multi Platform"), " makes one project that has all of them, and a website."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "what-is-different"},
			l.T("h2", "What's Different from the Web"),
			l.T("p",
				"Your pages are written the same way. Only ", inlineCode("main.go"), " is different. Where a web app listens on a port, an app opens a window. Nothing is "+
					"listening on the network: the pages are served from inside the app, and HLive's messages go over the window's own "+
					"connection to it.",
			),
			l.T("p",
				"The windows are made by ", externalLink("https://v3.wails.io/", "Wails"), ", a Go library for apps. HLive works with it through ", inlineCode("hlivewails"),
				", a module in the HLive repository. It's a module of its own, so that a web app doesn't get Wails as a dependency:",
			),
			highlightBlock("shell", "go get github.com/SamHennessy/hlive/hlivewails"),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "pages-and-files"},
			l.T("h2", "Pages and Files"),
			highlightBlock("go", `app, bridge := hlivewails.New(application.Options{Name: "Tips"}, assets)

bridge.AddPage("/", home)
bridge.AddPage("/settings", settings)`),
			l.T("ul",
				l.T("li",
					inlineCode("hlivewails.New"), " takes Wails' options, and returns the Wails app and a bridge. The app is Wails' own, so "+
						"everything in its documentation about windows, menus, and dialogs works here.",
				),
				l.T("li",
					inlineCode("bridge.AddPage"), " is the routing. It takes a URL path, and a function that makes the page. A window shows "+
						"the page that's at its ", inlineCode("URL"), ".",
				),
				l.T("li",
					"The second argument of ", inlineCode("New"), " is where your files are. Anything under ", inlineCode("/assets/"),
					" is served from it, so the folder you embed has to be named ", inlineCode("assets"), ". Use ", inlineCode("nil"),
					" if you have none.",
				),
				l.T("li",
					"The page function is like the one you'd give to ", inlineCode("l.NewPageServer"), " on the web. It's also given a context, "+
						"which is cancelled when the window has finished with the page.",
				),
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "page-lifetime"},
			l.T("h2", "How Long a Page Lasts"),
			l.T("p",
				"A page lasts as long as its window's connection. The page function is called each time a window loads the page, and again "+
					"if the window is reloaded. There's no ", l.T("a", l.Attrs{"href": "/concepts#reconnecting"}, "session to come back to"),
				" as there is on the web, as the app and its window are on the same device and don't lose each other.",
			),
			l.T("p",
				"So keep what has to last outside of the page: make it in ", inlineCode("main"), ", and use it in the page function. "+
					"An app has one user, so that's often a single struct.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "from-outside"},
			l.T("h2", "Changing a Page from Outside"),
			l.T("p",
				"A menu, a dialog, or anything else that Wails calls isn't an HLive event handler, "+
					"so HLive doesn't know to look for changes when it's done. It's the same as ",
				l.T("a", l.Attrs{"href": "/concepts#do"}, "changing a page from a goroutine"), ": keep the page's context, and make the change inside ",
				inlineCode("hlive.Do"), ".",
			),
			l.T("p", "Here the page shows a file's path, and ", inlineCode("show"), " can be called from anywhere:"),
			highlightBlock("go", `// viewer is what the app knows, and the page that's showing it.
type viewer struct {
	path *l.LockBox[string]

	mu sync.Mutex
	// The page's session, nil until the window has connected
	ctx context.Context
}

func (v *viewer) page(_ context.Context) *l.Page {
	root := l.CM("main", "File: ", v.path)

	root.SetMount(func(ctx context.Context) {
		v.mu.Lock()
		v.ctx = ctx
		v.mu.Unlock()
	})

	page := l.NewPage()
	page.DOM().Body().Add(root)

	return page
}

// show is for code that isn't an event handler, like a menu.
func (v *viewer) show(path string) {
	v.mu.Lock()
	ctx := v.ctx
	v.mu.Unlock()

	if ctx == nil {
		v.path.Set(path)

		return
	}

	l.Do(ctx, func(context.Context) {
		v.path.Set(path)
	})
}`),
			l.T("p", "Make the ", inlineCode("viewer"), " in ", inlineCode("main"), ", so that it's there before the page is, and lasts longer:"),
			highlightBlock("go", `v := &viewer{path: l.NewLockBox("")}

bridge.AddPage("/", v.page)`),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "new-element"},
			l.T("h2", "Opening Something Else in the Same Place"),
			l.T("p",
				"When you swap a component for a new one in the same place, HLive changes the element that's in the window to match, "+
					"instead of making a new one. That's what keeps the user's focus. It also keeps what the browser knows about the "+
					"element, and for a text field that includes its undo history. If the field now has a different document in it, undo "+
					"would bring back the old one.",
			),
			l.T("p", "To have a component start with a new element, give it ", inlineCode("l.AttrOwnElement"), ":"),
			highlightBlock("go", `editor := l.C("textarea", l.Attrs{l.AttrOwnElement: ""}, text)`),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "in-a-browser"},
			l.T("h2", "Trying It in a Web Browser"),
			l.T("p",
				"An app doesn't have a browser's developer tools to hand. Build the app with the ", inlineCode("server"),
				" tag, and it's served to web browsers on your computer instead:",
			),
			highlightBlock("shell", "WAILS_SERVER_PORT=3210 go run -tags server ."),
			l.T("p",
				"Open ", inlineCode("http://localhost:3210"), " and everything on the ", l.T("a", l.Attrs{"href": "/debugging"}, "Debugging"),
				" page applies. There are no menus or dialogs, and no status bar or on-screen keyboard, so it's for working on your pages. Check the look in the real app.",
			),
		),
	)

	return page
}
