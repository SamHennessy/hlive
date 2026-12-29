package page

import l "github.com/SamHennessy/hlive"

func MacOSApps(c *computerChoice) *l.Page {
	page := l.NewPage()

	guidePage(c, page, "HLive - macOS", "macOS", "/macos-apps",
		l.T("div", l.Class("page-header"),
			l.T("h1", l.Class("page-title"), "macOS"),
			l.T("p", l.Class("page-subtitle"), "Make an interactive Mac app, step by step."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "overview"},
			l.T("p",
				"You'll start with an empty folder, and end with a tip calculator that has its own window, menu, and icon. The app is made by ",
				externalLink("https://v3.wails.io/", "Wails"), ", and HLive works with it through a module called ", inlineCode("hlivewails"), ".",
			),
			appGuideAgentNote("hlive-macos"),
			windowPictures(picture{"macos-app.png", "The finished tip calculator in a Mac window, with a bill of 80.50, a tip of 12.08, and a total of 92.58"}),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "install"},
			l.T("h2", "What You Need"),
			desktopNeeds(c, "macOS", "windows linux"),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "first-app"},
			l.T("h2", "Step 1: A Window"),
			l.T("p", "Make a new module, and a folder for the app's stylesheet:"),
			moduleStep(c),
			l.T("p", "Save this as ", inlineCode("main.go"), ":"),
			highlightBlock("go", macOSAppMain),
			l.T("p",
				inlineCode("home"), " makes the page, and the window shows the page that's at its ", inlineCode("URL"), ". The ", inlineCode("Mac"),
				" option quits the app when its window is closed. Leave it out if yours should stay open, as many Mac apps do.",
			),
			l.T("p", "Save this as ", inlineCode("assets/app.css"), ":"),
			highlightBlock("css", `:root { color-scheme: light dark; background: Canvas; }

body { font: 1rem system-ui; }

input, button { font: inherit; }`),
			l.T("p", "Then get the modules that it uses:"),
			highlightBlock("shell", "go mod tidy"),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "run"},
			l.T("h2", "Step 2: Run It"),
			highlightBlock("shell", "go run ."),
			desktopRunNotes(),
			l.T("p", "The first build takes a minute or so. Then you'll see:"),
			windowPictures(picture{"macos-hello.png", "A Mac window with the title Tips, and the words Hello from Go"}),
			onComputer("windows linux", l.T("p", "The pictures here are of a Mac. On your computer, the window has your own system's frame.")),
		),

		appGuideInteractive(interactiveStep{
			number: 3, run: "go run .", device: "computer",
			result: windowPictures(picture{"macos-plain.png", "The calculator in a Mac window without any styling, with a bill typed in"}),
		}),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "look"},
			l.T("h2", "Step 4: Make It Look Like a Mac App"),
			l.T("p", "The page is right, so this only needs a stylesheet. Replace what's in ", inlineCode("assets/app.css"), ":"),
			highlightBlock("css", macOSAppCSS),
			l.T("p", "Run it again:"),
			desktopLookNote("macOS", "windows linux"),
			windowPictures(
				picture{"macos-app.png", "The finished calculator in light mode, with rounded groups and a segmented control"},
				picture{"macos-dark.png", "The same in dark mode"},
			),
			l.T("ul",
				l.T("li", inlineCode("-apple-system-body"), " is Apple's own font, at the size that Mac apps use. It's smaller than on a phone, and so are the rows, as a mouse is more exact than a finger."),
				l.T("li", inlineCode("AccentColor"), " is the colour that the person has chosen in System Settings."),
				l.T("li",
					"Text in an app's window can't usually be selected, and the pointer stays an arrow. ", inlineCode("user-select"), " and ", inlineCode("cursor"),
					" do that. Turn selecting back on for fields.",
				),
			),
			l.T("p",
				externalLink("https://developer.apple.com/design/human-interface-guidelines", "Apple's Human Interface Guidelines"), " say what belongs where in a Mac app.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "menus"},
			l.T("h2", "Step 5: Add a Menu"),
			l.T("p", "People look in the menu bar for what an app can do, and for its keyboard shortcuts. Save this as ", inlineCode("menu.go"), ":"),
			highlightBlock("go", macOSAppMenu),
			l.T("p", "Use it in ", inlineCode("main.go"), ", after ", inlineCode("bridge.AddPage"), ":"),
			highlightBlock("go", "app.Menu.SetApplicationMenu(newMenu(app))"),
			onComputer("windows linux",
				l.T("p", "A Mac has one menu bar, at the top of the screen. On your computer it belongs to a window, so have the window use it too:"),
				highlightBlock("go", `app.Window.NewWithOptions(application.WebviewWindowOptions{
	Title: "Tips", URL: "/", Width: 360, Height: 280,
	UseApplicationMenu: true,
})`),
			),
			l.T("p",
				"A menu item's function isn't an HLive event handler, so HLive doesn't know to look for changes when it's done. ", inlineCode("l.Do"),
				" makes the change on the page's behalf. In ", inlineCode("page.go"), ", have ", inlineCode("calculator"), " return a ",
				inlineCode("*l.ComponentMountable"), ", which can do something once the window has connected:",
			),
			highlightBlock("go", "func calculator() *l.ComponentMountable {"),
			l.T("p", "Then replace its ", inlineCode("return"), ", and everything after that, with:"),
			highlightBlock("go", macOSAppRoot),
			desktopShortcut(),
			l.T("ul",
				l.T("li", "Copy, paste, and undo don't work in your page's fields without ", inlineCode("application.EditMenu"), "."),
				l.T("li", inlineCode("application.AppMenu"), " is the one with the app's name, which has Quit. It's only for a Mac, and Wails leaves it out on other systems."),
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "shipping"},
			l.T("h2", "Step 6: Make It an App"),
			l.T("p", inlineCode("go build"), " makes a program that you can run. For an app with an icon, which people can put in their Applications folder, get Wails' command:"),
			highlightBlock("shell", "go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0"),
			l.T("p", "It makes the icon and settings, in a folder called ", inlineCode("build"), ":"),
			highlightBlock("shell", "wails3 generate build-assets -name tips -dir build -productname Tips -productidentifier com.example.tips"),
			l.T("p",
				"The identifier has to be different from every other app's. Start it with a domain name that you own, backwards. The folder has files for other "+
					"systems too, which you can ignore.",
			),
			appGuideNoFrontEnd(`

  generate:icons:
    internal: true`),
			l.T("p", "Save this as ", inlineCode("Taskfile.yml"), ", next to ", inlineCode("main.go"), ":"),
			highlightBlock("yaml", `version: '3'

includes:
  common: ./build/Taskfile.yml
  darwin: ./build/darwin/Taskfile.yml

vars:
  APP_NAME: tips
  BIN_DIR: bin`),
			l.T("p", "And make the app:"),
			macOSBuild(c),
			l.T("p",
				"To replace the icon, change ", inlineCode("build/darwin/icons.icns"), ". Before you give the app to other people it has to be signed on a Mac, "+
					"with an Apple developer account, or macOS warns them about it. ", externalLink("https://v3.wails.io/", "Wails' documentation"), " covers that.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "dialogs"},
			l.T("h2", "Opening Files and Other Dialogs"),
			l.T("p",
				"Dialogs are the system's own, and you make them with Wails. This File menu goes in ", inlineCode("newMenu"), ", before the Edit menu. ",
				inlineCode("v.show"), " changes the page, and is in ", l.T("a", l.Attrs{"href": "/app-concepts#from-outside"}, "App Concepts"), ":",
			),
			highlightBlock("go", `file := menu.AddSubmenu("File")
file.Add("Open…").SetAccelerator("CmdOrCtrl+O").OnClick(func(*application.Context) {
	path, err := app.Dialog.OpenFile().CanChooseFiles(true).PromptForSingleSelection()
	if err != nil || path == "" {
		return
	}

	v.show(path)
})`),
			l.T("ul",
				l.T("li",
					inlineCode("app.Dialog"), " also has ", inlineCode("SaveFile"), ", ", inlineCode("Error"), ", and others. Use them rather than "+
						"making a dialog out of HTML.",
				),
				l.T("li",
					inlineCode("NewWithOptions"), " returns the window. Keep it to change the title with ", inlineCode("SetTitle"), ", to the file's name for example.",
				),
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

		l.T("section", l.Class("content-section"), l.Attrs{"id": "next"},
			l.T("h2", "What to Know Next"),
			l.T("ul",
				l.T("li",
					l.T("a", l.Attrs{"href": "/app-concepts"}, "App Concepts"), " has what's the same on every platform: how long a page lasts, changing it from "+
						"outside, and opening your app in a web browser to use its developer tools.",
				),
				l.T("li",
					"There's a ", externalLink("https://github.com/SamHennessy/hlive/tree/main/hlivedocs/examples/editor", "code editor"), " in this site's repository. It opens "+
						"and saves files from native menus, colours the code as you type, and is tested in its real window.",
				),
				l.T("li", "If you use git, leave out what the builds make: ", inlineCode("bin/"), " and ", inlineCode(".task/"), "."),
			),
		),
	)

	return page
}

// macOSBuild makes the Mac app, on any computer.
func macOSBuild(c *computerChoice) *l.Tag {
	return c.steps(
		onComputer("mac",
			highlightBlock("shell", `wails3 task darwin:package
open bin/tips.app`),
		),
		onComputer("windows linux",
			l.T("p",
				"This is for a Mac with Apple silicon. For one with an Intel processor, use ", inlineCode("amd64"), " instead of ", inlineCode("arm64"), ":",
			),
			desktopGitBash(),
			highlightBlock("shell", "wails3 task darwin:package ARCH=arm64 EXTRA_TAGS=purego"),
			desktopPurego("Apple's"),
			l.T("p", "Copy ", inlineCode("bin/tips.app"), " to a Mac to run it."),
			onComputer("windows",
				l.T("p", "Windows doesn't mark files as programs, so do that once it's on the Mac:"),
				highlightBlock("shell", "chmod +x tips.app/Contents/MacOS/tips"),
			),
		),
	)
}

const macOSAppMain = `package main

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
		Name: "Tips",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	}, assets)

	bridge.AddPage("/", home)

	app.Window.NewWithOptions(application.WebviewWindowOptions{Title: "Tips", URL: "/", Width: 360, Height: 240})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

func home(context.Context) *l.Page {
	page := l.NewPage()
	page.DOM().HTML().Add(l.Attrs{"lang": "en"})
	page.DOM().Title().Add("Tips")
	page.DOM().Head().Add(
		l.T("link", l.Attrs{"rel": "stylesheet", "href": "/assets/app.css"}),
	)
	page.DOM().Body().Add("Hello from Go")

	return page
}`

const macOSAppCSS = `:root {
	color-scheme: light dark;
	--window: #ececec;
	--group: #f7f7f7;
	--separator: #0000001a;
	--secondary: #00000080;
	--track: #0000000f;
	--thumb: #ffffff;
}

@media (prefers-color-scheme: dark) {
	:root {
		--window: #1e1e1e;
		--group: #282828;
		--separator: #ffffff1a;
		--secondary: #ffffff8c;
		--track: #ffffff14;
		--thumb: #636363;
	}
}

* { box-sizing: border-box; }

body {
	margin: 0;
	padding: 20px;
	background: var(--window);
	font: -apple-system-body;
	cursor: default;
	-webkit-user-select: none;
}

/* The title bar has the app's name */
h1 { display: none; }

/* A row in a group */
.field, dl div {
	display: flex;
	align-items: center;
	justify-content: space-between;
	min-height: 36px;
	padding: 0 10px;
}

.field, dl { margin: 0 0 16px; background: var(--group); border: 1px solid var(--separator); border-radius: 8px; }

input {
	width: 100px;
	padding: 3px 6px;
	border: 1px solid var(--separator);
	border-radius: 5px;
	background: Field;
	font: inherit;
	text-align: right;
	-webkit-user-select: text;
}

/* The system's own focus ring, in the accent color that the person has chosen */
input:focus { outline: 3px solid color-mix(in srgb, AccentColor 50%, transparent); outline-offset: 0; }

/* A segmented control */
.choices { display: flex; margin: 0 0 16px; padding: 2px; background: var(--track); border-radius: 7px; }

button { flex: 1; height: 22px; border: 0; border-radius: 5px; background: none; color: inherit; font: inherit; }
button[aria-pressed="true"] { background: var(--thumb); box-shadow: 0 1px 2px #00000033; }

dl { margin: 0; }
dl div + div { border-top: 1px solid var(--separator); }
dd { margin: 0; color: var(--secondary); font-variant-numeric: tabular-nums; }`

const macOSAppMenu = `package main

import (
	"fmt"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// choosePercent changes the page. The page sets it, so it's nil until the window has connected.
var choosePercent atomic.Pointer[func(percent int)]

func newMenu(app *application.App) *application.Menu {
	menu := app.Menu.New()
	menu.AddRole(application.AppMenu)
	// Copy, paste, and undo need this
	menu.AddRole(application.EditMenu)

	tip := menu.AddSubmenu("Tip")
	for i, percent := range []int{10, 15, 20} {
		tip.Add(fmt.Sprintf("%d%%", percent)).
			SetAccelerator(fmt.Sprintf("CmdOrCtrl+%d", i+1)).
			OnClick(func(*application.Context) {
				if choose := choosePercent.Load(); choose != nil {
					(*choose)(percent)
				}
			})
	}

	menu.AddRole(application.WindowMenu)

	return menu
}`

const macOSAppRoot = `	root := l.CM("main",
		l.T("h1", "Tips"),
		l.T("label", l.Class("field"), l.T("span", "Bill"), input),
		choices,
		l.T("dl",
			l.T("div", l.T("dt", "Tip"), l.T("dd", tip)),
			l.T("div", l.T("dt", "Total"), l.T("dd", total)),
		),
	)

	root.SetMount(func(ctx context.Context) {
		choose := func(value int) {
			l.Do(ctx, func(context.Context) {
				percent = value
				update()
			})
		}
		choosePercent.Store(&choose)
	})

	return root
}`
