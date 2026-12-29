package page

import l "github.com/SamHennessy/hlive"

// DemoToDo is about examples/todo. Its apps can't be shown in the browser.
func DemoToDo() *l.Page {
	page := l.NewPage()

	DocPage(page, "HLive - To-Do Demo", "To-Do Apps", "/demos/todo",
		"One to-do list as a website, an iPhone app, and an Android app. You run them on your own computer.",

		l.T("section", l.Class("content-section"), l.Attrs{"id": "overview"},
			l.T("h2", "What It Is"),
			l.T("p",
				"A to-do list you can add to, rename, filter, and delete from, made three times over. What the list does is written "+
					"once. How it looks is written for each place it's used, so each one follows that place's conventions: a card on "+
					"the web, a grouped list with swipe to delete on iPhone, and Material 3 on Android.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "demonstrates"},
			l.T("h2", "What It Demonstrates"),
			l.T("ul",
				l.T("li", l.T("strong", "Sharing the logic. "), "The ", inlineCode("todo"), " package holds the list. It doesn't know about HLive or phones."),
				l.T("li", l.T("strong", "Apps that feel at home. "), "Each has its own page and stylesheet, and the apps have no JavaScript of their own."),
				l.T("li", l.T("strong", "Every page stays up to date. "), "A handler only asks for a change. The list tells each open page, "+
					"which shows what's in it now. Open the website in two tabs to see it."),
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "website"},
			l.T("h2", "Run the Website"),
			l.T("p", "You only need Go. From the top folder of the repository:"),
			highlightBlock("shell", "cd hlivedocs/examples/todo"),
			highlightBlock("shell", "go run ./web"),
			l.T("p",
				"Then open ", inlineCode("http://localhost:3000"), ". The list is saved in ", inlineCode("todo.json"),
				". If something else is using that port, pick another with ", inlineCode("go run ./web -addr localhost:3212"), ".",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "iphone"},
			l.T("h2", "Run the iPhone App"),
			l.T("p",
				"You need a Mac with Xcode, opened once so that it can finish installing, and an iOS simulator. You also need Wails' "+
					"command. The ", l.T("a", l.Attrs{"href": "/ios-apps"}, "iOS guide"), " has more about setting this up.",
			),
			highlightBlock("shell", "go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0"),
			l.T("p", "Then, from ", inlineCode("hlivedocs/examples/todo"), ":"),
			highlightBlock("shell", "cd ios && wails3 task ios:run"),
			l.T("p", "The first build takes a few minutes."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "android"},
			l.T("h2", "Run the Android App"),
			l.T("p",
				"You need Wails' command, as above, a JDK (17 or 21), the Android SDK with the NDK, and an emulator. The ",
				l.T("a", l.Attrs{"href": "/android-apps"}, "Android guide"), " shows how to get them. Start the emulator, then from ",
				inlineCode("hlivedocs/examples/todo"), ":",
			),
			highlightBlock("shell", "cd android && wails3 task android:run"),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "browser"},
			l.T("h2", "Try the Apps Without a Phone"),
			l.T("p",
				"Built with the ", inlineCode("server"), " tag, an app's page is served to your browser, with no Xcode or Android SDK. "+
					"It shows how the page works, but not how it looks on a phone. From ", inlineCode("hlivedocs/examples/todo/ios"),
				" or ", inlineCode("hlivedocs/examples/todo/android"), ":",
			),
			highlightBlock("shell", "WAILS_SERVER_PORT=3213 go run -tags server ."),
			l.T("p", "Then open ", inlineCode("http://localhost:3213"), "."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "code"},
			l.T("h2", "Where to Look"),
			l.T("p",
				"In ", inlineCode("hlivedocs/examples/todo"), ", start with ", inlineCode("todo/list.go"), ", then the ", inlineCode("page.go"),
				" in ", inlineCode("web"), ", ", inlineCode("ios"), ", or ", inlineCode("android"), ". ", inlineCode("README.md"),
				" says more, including how to test the apps and how to start your own from them.",
			),
		),
	)

	return page
}
