package page

import l "github.com/SamHennessy/hlive"

func DesktopApps() *l.Page {
	page := l.NewPage()

	DocPage(page, "HLive - Desktop Apps", "Desktop Apps", "/desktop-apps",
		l.T("div", l.Class("page-header"),
			l.T("h1", l.Class("page-title"), "Desktop Apps"),
			l.T("p", l.Class("page-subtitle"), "Show your HLive pages in native windows, as an app that people install and run."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "overview"},
			l.T("p",
				"An HLive page doesn't have to be in a web browser. The same page, written the same way, can be the window of a desktop app, "+
					"with native menus and file dialogs. It's one program in Go, and there's still no JavaScript to write.",
			),
			l.T("p",
				"Only ", inlineCode("main.go"), " is different. Where a web app listens on a port, a desktop app opens windows. Nothing is "+
					"listening on the network: the pages are served from inside the app, and HLive's messages go over the window's own "+
					"connection to it.",
			),
			l.T("p",
				"The windows are made by ", l.T("a", l.Attrs{"href": "https://v3.wails.io/", "target": "_blank", "rel": "noopener noreferrer"}, "Wails"),
				", a Go library for desktop apps. HLive works with it through ", inlineCode("hlivewails"), ", a module in the HLive repository.",
			),
			l.T("div", l.Class("note-box"),
				l.T("p",
					l.T("strong", "Note: "), "so far this has only been checked on macOS.",
				),
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "install"},
			l.T("h2", "Install"),
			l.T("p", inlineCode("hlivewails"), " is a module of its own, so that a web app doesn't get Wails as a dependency:"),
			highlightBlock("shell", "go get github.com/SamHennessy/hlive/hlivewails"),
			l.T("p",
				"Wails uses cgo and your system's web view. On a Mac you need Xcode's command line tools. For Linux and Windows, see ",
				l.T("a", l.Attrs{"href": "https://v3.wails.io/", "target": "_blank", "rel": "noopener noreferrer"}, "Wails' documentation"), ".",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "first-app"},
			l.T("h2", "Your First App"),
			l.T("p", "This is a whole app. It has one window, with a button that counts its clicks:"),
			highlightBlock("go", `package main

import (
	"context"
	"embed"
	"log"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivewails"
	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed assets/*
var assets embed.FS

func main() {
	app, bridge := hlivewails.New(application.Options{
		Name: "Clicker",
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	}, assets)

	bridge.AddPage("/", home)

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:  "Clicker",
		URL:    "/",
		Width:  800,
		Height: 600,
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

func home(_ context.Context) *l.Page {
	count := l.NewLockBox(0)

	page := l.NewPage()
	page.DOM().Title().Add("Clicker")
	page.DOM().Head().Add(l.T("link", l.Attrs{"rel": "stylesheet", "href": "/assets/app.css"}))
	page.DOM().Body().Add(
		l.C("button", l.On("click", func(context.Context, l.Event) {
			count.Lock(func(v int) int { return v + 1 })
		}), "Clicks: ", count),
	)

	return page
}`),
			l.T("p", "Put a stylesheet at ", inlineCode("assets/app.css"), ", and run it:"),
			highlightBlock("shell", "go run ."),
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
				" as there is on the web, as the app and its window are on the same computer and don't lose each other.",
			),
			l.T("p",
				"So keep what has to last outside of the page: make it in ", inlineCode("main"), ", and use it in the page function. "+
					"A desktop app has one user, so that's often a single struct.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "menus-and-dialogs"},
			l.T("h2", "Menus and Dialogs"),
			l.T("p",
				"Menus and dialogs are the system's own, and you make them with Wails. A menu item's function isn't an HLive event handler, "+
					"so HLive doesn't know to look for changes when it's done. It's the same as ",
				l.T("a", l.Attrs{"href": "/concepts#do"}, "changing a page from a goroutine"), ": keep the page's context, and make the change inside ",
				inlineCode("hlive.Do"), ".",
			),
			l.T("p", "Here the page shows a file's path, which is set from a menu:"),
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
			l.T("p", "And in ", inlineCode("main"), ", after the window is made:"),
			highlightBlock("go", `menu := app.Menu.New()
if runtime.GOOS == "darwin" {
	menu.AddRole(application.AppMenu)
}

file := menu.AddSubmenu("File")
file.Add("Open…").SetAccelerator("CmdOrCtrl+O").OnClick(func(*application.Context) {
	path, err := app.Dialog.OpenFile().CanChooseFiles(true).PromptForSingleSelection()
	if err != nil || path == "" {
		return
	}

	v.show(path)
})

// Copy, paste, and undo need this on a Mac
menu.AddRole(application.EditMenu)
app.Menu.SetApplicationMenu(menu)`),
			l.T("ul",
				l.T("li",
					"On a Mac, copy, paste, and undo don't work in your page's fields without ", inlineCode("application.EditMenu"), ".",
				),
				l.T("li",
					inlineCode("app.Dialog"), " also has ", inlineCode("SaveFile"), ", ", inlineCode("Error"), ", and others. Use them rather than "+
						"making a dialog out of HTML.",
				),
				l.T("li",
					inlineCode("NewWithOptions"), " returns the window. Keep it to change the title with ", inlineCode("SetTitle"), ".",
				),
			),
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
				"A window doesn't have a browser's developer tools to hand. Build the app with the ", inlineCode("server"),
				" tag, and it's served to web browsers on your computer instead:",
			),
			highlightBlock("shell", "WAILS_SERVER_PORT=3210 go run -tags server ."),
			l.T("p",
				"Open ", inlineCode("http://localhost:3210"), " and everything on the ", l.T("a", l.Attrs{"href": "/debugging"}, "Debugging"),
				" page applies. There are no menus or dialogs, so it's for working on your pages.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "testing"},
			l.T("h2", "Testing the Real Window"),
			l.T("p",
				"Your pages can be tested in a browser as they would be for a web app. To test the app itself, ", inlineCode("hlivewails/wailstest"),
				" drives its real window. It gives the window the same key and mouse events that the system does, runs JavaScript in the "+
					"page, and saves pictures and video of it. Nothing is typed into your other apps, and it needs no permissions. It's for "+
					"macOS only.",
			),
			l.T("p",
				"The app has to have the program's main thread, so it's run from ", inlineCode("TestMain"), ". The tests open a window on "+
					"your screen, so put them behind a build tag:",
			),
			highlightBlock("go", `//go:build uitest && darwin

package main

var ui *wailstest.Window

func TestMain(m *testing.M) {
	// newApp is what main does, without app.Run
	app, window := newApp()

	go func() {
		var err error

		if ui, err = wailstest.Attach(window); err != nil {
			log.Fatal(err)
		}

		// Wait for HLive to connect
		if err := ui.WaitFor(`+"`"+`typeof hlive !== "undefined" && hlive.ready`+"`"+`); err != nil {
			log.Fatal(err)
		}

		// The app never returns, so the tests end the process
		os.Exit(m.Run())
	}()

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

func TestTyping(t *testing.T) {
	if err := ui.Type("hello"); err != nil {
		t.Fatal(err)
	}

	if err := ui.WaitFor(`+"`"+`document.querySelector("textarea").value === "hello"`+"`"+`); err != nil {
		t.Fatal(err)
	}

	if err := ui.Snapshot("typed.png"); err != nil {
		t.Error(err)
	}
}`),
			highlightBlock("shell", "go test -tags uitest -v ."),
			l.T("ul",
				l.T("li",
					l.T("strong", "Wait, don't sleep. "), "A key press returns before the app has answered. Use ", inlineCode("WaitFor"),
					" with what the page should become.",
				),
				l.T("li",
					"There's also ", inlineCode("Key"), " for one key with modifiers, which works for menu shortcuts, ", inlineCode("Click"),
					", ", inlineCode("Eval"), " to get a value from the page, ", inlineCode("Title"), " for the window's title, and ",
					inlineCode("Record"), " for a video of the run.",
				),
				l.T("li",
					"The system's dialogs can't be driven. Put what a menu item does in a function, and call that from the test.",
				),
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "shipping"},
			l.T("h2", "Giving It to People"),
			l.T("p",
				inlineCode("go build"), " makes a program that you can run. To make an app with an icon that can be installed, use Wails' own "+
					"tools, which are in ", l.T("a", l.Attrs{"href": "https://v3.wails.io/", "target": "_blank", "rel": "noopener noreferrer"}, "its documentation"), ".",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "example"},
			l.T("h2", "A Bigger Example"),
			l.T("p",
				"There's a code editor in ",
				l.T("a", l.Attrs{"href": "https://github.com/SamHennessy/hlive/tree/main/hlivedocs/examples/editor", "target": "_blank", "rel": "noopener noreferrer"}, "this site's repository"),
				". It opens and saves files from native menus, colours the code as you type, and is tested in its real window.",
			),
		),
	)

	return page
}
