package page

import l "github.com/SamHennessy/hlive"

// DemoEditor is about examples/editor, a desktop app, so it can't be shown in the browser.
func DemoEditor() *l.Page {
	page := l.NewPage()

	DocPage(page, "HLive - Editor Demo", "Code Editor", "/demos/editor",
		"A desktop code editor with syntax colours, made in Go. It's an app, so you run it on your own computer.",

		l.T("section", l.Class("content-section"), l.Attrs{"id": "overview"},
			l.T("h2", "What It Is"),
			l.T("p",
				"A simple code editor in its own window, with native menus and dialogs for opening and saving files. It's built with HLive, ",
				externalLink("https://v3.wails.io/", "Wails"), ", and tree-sitter. It's a prototype, not an editor to do your work in.",
			),
			l.T("img", l.Attrs{
				"src":    "/assets/img/apps/editor.png",
				"alt":    "The code editor showing its own Go source, with line numbers and syntax colours",
				"width":  "1600",
				"height": "1200",
			},
				l.Style{"display": "block", "width": "100%", "height": "auto", "border": "1px solid #8884", "border-radius": "10px"},
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "demonstrates"},
			l.T("h2", "What It Demonstrates"),
			l.T("p", "An editor has to keep up with someone typing, so it's a good test of a page whose logic is on the Go side."),
			l.T("ul",
				l.T("li", l.T("strong", "Small updates. "), "Each line's element is reused until the line changes, so only the lines that changed are sent."),
				l.T("li", l.T("strong", "Typing that doesn't wait. "), "A changed line is shown straight away, and the parser corrects its colours afterwards."),
				l.T("li", l.T("strong", "Letting the browser do what it's good at. "), "The cursor, selection, undo, and copy and paste come from a ",
					inlineCode("textarea"), " that sits over the coloured text."),
				l.T("li", l.T("strong", "A real desktop app. "), inlineCode("hlivewails"), " serves the page inside the app, so no network port is opened."),
				l.T("li", l.T("strong", "A little JavaScript where it's needed. "), "One small file handles the Tab key, scrolling to the cursor, and focus."),
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "run"},
			l.T("h2", "Run It"),
			l.T("p",
				"You need Go, and what your computer needs to build a Wails app, which the ", l.T("a", l.Attrs{"href": "/macos-apps"}, "macOS"),
				", ", l.T("a", l.Attrs{"href": "/windows-apps"}, "Windows"), ", and ", l.T("a", l.Attrs{"href": "/linux-apps"}, "Linux"),
				" guides cover. It has only been checked on macOS. From the top folder of the repository:",
			),
			highlightBlock("shell", "cd hlivedocs/examples/editor"),
			highlightBlock("shell", "go run . editor.go"),
			l.T("p",
				"That opens the editor's own ", inlineCode("editor.go"), ". Give it any other file, or none to start with an empty one. "+
					"On macOS the linker may warn about newer macOS versions, and the build still works.",
			),

			l.T("h3", "In a Web Browser"),
			l.T("p", "To look at it with a browser's developer tools, build it with the ", inlineCode("server"), " tag. There's no window, and no menus, so you can't open or save files:"),
			highlightBlock("shell", "WAILS_SERVER_PORT=3210 go run -tags server . editor.go"),
			l.T("p", "Then open ", inlineCode("http://localhost:3210"), ". On Windows, set the variable first with ", inlineCode("$env:WAILS_SERVER_PORT=3210"), " in PowerShell."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "code"},
			l.T("h2", "Where to Look"),
			l.T("p", "In ", inlineCode("hlivedocs/examples/editor"), ":"),
			l.T("ul",
				l.T("li", inlineCode("main.go"), " makes the window and the menus."),
				l.T("li", inlineCode("editor.go"), " is the page."),
				l.T("li", inlineCode("highlight.go"), " colours the code."),
				l.T("li", inlineCode("README.md"), " says more about how it works, its tests, and what it can't do yet."),
			),
		),
	)

	return page
}
