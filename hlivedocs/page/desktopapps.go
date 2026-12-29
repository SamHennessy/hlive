package page

import l "github.com/SamHennessy/hlive"

func WindowsApps(c *computerChoice) *l.Page {
	return desktopAppGuide(c, desktopPlatform{
		name: "Windows", others: "mac linux", href: "/windows-apps",
		css: windowsAppCSS,
		cssNotes: l.T("ul",
			l.T("li", inlineCode("Segoe UI Variable"), " is the font of Windows 11, and ", inlineCode("Segoe UI"), " is for Windows 10."),
			l.T("li", inlineCode("AccentColor"), " is the colour that the person has chosen in Settings."),
			l.T("li",
				"Text in an app's window can't usually be selected, and the pointer stays an arrow. ", inlineCode("user-select"), " and ", inlineCode("cursor"),
				" do that. Turn selecting back on for fields.",
			),
		),
		guidelines: l.T("p", externalLink("https://learn.microsoft.com/windows/apps/design/", "Microsoft's design guidance"), " says what belongs where in a Windows app."),
		taskfile:   "windows: ./build/windows/Taskfile.yml",
		ship: l.G(
			l.T("p", "And make the app:"),
			windowsBuild(c),
			l.T("p",
				"To replace the icon, change ", inlineCode("build/windows/icon.ico"), ". Before you give the app to other people it should be signed, or Windows warns them about it. ",
				externalLink("https://v3.wails.io/", "Wails' documentation"), " covers that.",
			),
		),
		ignore: l.G(inlineCode("bin/"), " and ", inlineCode(".task/")),
		checked: l.G(
			l.T("strong", "Not yet checked. "), "This guide is the ", l.T("a", l.Attrs{"href": "/macos-apps"}, "macOS guide"),
			", changed to what Wails says is different on Windows. The app has been built for Windows on a Mac and on Linux, but it hasn't been run on Windows yet, so a step may be wrong. If one is, please ",
			externalLink("https://github.com/SamHennessy/hlive/issues", "say so"), ".",
		),
		iconTask: `

  generate:icons:
    internal: true`,
	})
}

func LinuxApps(c *computerChoice) *l.Page {
	return desktopAppGuide(c, desktopPlatform{
		name: "Linux", others: "mac windows", href: "/linux-apps",
		css: linuxAppCSS,
		cssNotes: l.T("ul",
			l.T("li",
				inlineCode("system-ui"), " is the font that the person's desktop uses. Linux has many desktops, and this stylesheet is close to GNOME's. ",
				"Don't copy one too exactly, as it'll look out of place on the others.",
			),
			l.T("li", inlineCode("AccentColor"), " is the colour that the person has chosen, where the desktop has one."),
			l.T("li",
				"Text in an app's window can't usually be selected, and the pointer stays an arrow. ", inlineCode("user-select"), " and ", inlineCode("cursor"),
				" do that. Turn selecting back on for fields.",
			),
		),
		guidelines: l.T("p", externalLink("https://developer.gnome.org/hig/", "GNOME's Human Interface Guidelines"), " say what belongs where in a GNOME app."),
		taskfile:   "linux: ./build/linux/Taskfile.yml",
		ship: l.G(
			l.T("p", "And make the app:"),
			linuxBuild(c),
			l.T("p",
				"To replace the icon, change ", inlineCode("build/appicon.png"), ". A package's name and description are in ", inlineCode("build/linux/nfpm/nfpm.yaml"), ".",
			),
		),
		ignore: l.G(inlineCode("bin/"), " and ", inlineCode(".task/")),
		checked: l.G(
			"This has been checked on Ubuntu 24.04 in a container, and not yet on a real desktop. If a step is wrong on yours, please ",
			externalLink("https://github.com/SamHennessy/hlive/issues", "say so"), ".",
		),
		finished: windowPictures(picture{"linux-app.png", "The finished tip calculator with a File, Edit, and Tip menu, a bill of 80.50, a tip of 16.10, and a total of 96.60"}),
		iconTask: `

  generate:icons:
    internal: true
    dir: build
    cmds:
      - wails3 generate icons -input appicon.png -macfilename "" -windowsfilename "" -linuxoutputdir linux/icons -linuxsizes 16,32,48,64,128,256,512`,
	})
}

// The desktop guides can be followed on any computer. The app runs on the reader's own system while they make it, and the
// last step builds it for the guide's.

// desktopNeeds is what to install, to run the app on the reader's computer. others are the computers that aren't the guide's.
func desktopNeeds(c *computerChoice, name, others string) *l.NodeGroup {
	return l.G(
		desktopTools(c),
		onComputer(others,
			l.T("p", "While you make the app, you'll run it on the computer that you have. The last step builds it for "+name+"."),
		),
	)
}

func desktopRunNotes() *l.Tag {
	return onComputer("windows", l.T("p", "A console window opens with the app when it's run this way. A finished app doesn't have one."))
}

func desktopLookNote(name, others string) *l.Tag {
	return onComputer(others,
		l.T("p", "The font and the accent colour come from the system that the app is on, so it won't look quite right until it's on "+name+"."),
	)
}

func desktopShortcut() *l.Tag {
	return l.T("p", "Run it, type a bill, and press ⌘3 on a Mac, or Ctrl+3 on Windows or Linux. The tip changes to 20%.")
}

// desktopGitBash is for the builds that use commands which Windows doesn't have, such as cp.
func desktopGitBash() *l.Tag {
	return onComputer("windows",
		l.T("p",
			"Run this one in Git Bash, which comes with ", externalLink("https://git-scm.com/download/win", "Git for Windows"),
			", as the build uses commands that PowerShell doesn't have. It hasn't been tried on Windows yet.",
		),
	)
}

func desktopPurego(whose string) *l.Tag {
	return l.T("p",
		inlineCode("purego"), " builds the app without "+whose+" C compiler, so it works from any system. Wails says that it's experimental, so try the app well before you give it to people.",
	)
}

// desktopPlatform is what's different about desktopAppGuide on each platform.
type desktopPlatform struct {
	name string
	href string
	// The other computers, see onComputer
	others   string
	css      string
	cssNotes any
	// Where the platform's design guidance is
	guidelines any
	// The platform's line in Taskfile.yml
	taskfile string
	// How to make the app
	ship any
	// What to leave out of git
	ignore any
	// What has and hasn't been checked
	checked any
	// The finished app, if there's a picture of it
	finished any
	// The icon task in build/Taskfile.yml
	iconTask string
}

// desktopAppGuide is the Windows and Linux guides. They make the same app as the macOS guide.
func desktopAppGuide(c *computerChoice, p desktopPlatform) *l.Page {
	page := l.NewPage()

	guidePage(c, page, "HLive - "+p.name, p.name, p.href,
		l.T("div", l.Class("page-header"),
			l.T("h1", l.Class("page-title"), p.name),
			l.T("p", l.Class("page-subtitle"), "Make an interactive "+p.name+" app, step by step."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "overview"},
			l.T("p",
				"You'll start with an empty folder, and end with a tip calculator that has its own window, menu, and icon. The app is made by ",
				externalLink("https://v3.wails.io/", "Wails"), ", and HLive works with it through a module called ", inlineCode("hlivewails"), ".",
			),
			l.T("div", l.Class("note-box"), l.T("p", p.checked)),
			p.finished,
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "install"},
			l.T("h2", "What You Need"),
			desktopNeeds(c, p.name, p.others),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "first-app"},
			l.T("h2", "Step 1: A Window"),
			l.T("p", "Make a new module, and a folder for the app's stylesheet:"),
			moduleStep(c),
			l.T("p", "Save this as ", inlineCode("main.go"), ":"),
			highlightBlock("go", desktopAppMain),
			l.T("p",
				inlineCode("home"), " makes the page, and the window shows the page that's at its ", inlineCode("URL"), ". The app quits when its window is closed.",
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
			l.T("p", "The first build takes a minute or so. Then you'll see a window with the title Tips, and the words Hello from Go."),
			desktopRunNotes(),
		),

		appGuideInteractive(interactiveStep{
			number: 3, run: "go run .", device: "computer",
			result: l.T("p", "The bill has a field, the tip has three buttons, and the tip and total change as you type."),
		}),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "look"},
			l.T("h2", "Step 4: Make It Look Like a "+p.name+" App"),
			l.T("p", "The page is right, so this only needs a stylesheet. Replace what's in ", inlineCode("assets/app.css"), ":"),
			highlightBlock("css", p.css),
			l.T("p", "Run it again. It follows the system's light or dark mode."),
			desktopLookNote(p.name, p.others),
			p.cssNotes,
			p.guidelines,
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "menus"},
			l.T("h2", "Step 5: Add a Menu"),
			l.T("p", "People look in the menu bar for what an app can do, and for its keyboard shortcuts. Save this as ", inlineCode("menu.go"), ":"),
			highlightBlock("go", desktopAppMenu),
			l.T("p",
				"On "+p.name+" a menu bar belongs to a window. In ", inlineCode("main.go"), ", set the menu after ", inlineCode("bridge.AddPage"),
				", and have the window use it:",
			),
			highlightBlock("go", `app.Menu.SetApplicationMenu(newMenu(app))

app.Window.NewWithOptions(application.WebviewWindowOptions{
	Title: "Tips", URL: "/", Width: 360, Height: 280,
	UseApplicationMenu: true,
})`),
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
				l.T("li", inlineCode("CmdOrCtrl"), " is the Control key on "+p.name+", and Command on a Mac."),
				l.T("li",
					"On a Mac, the menu bar is at the top of the screen, and its first menu always has the app's name. To keep File as a menu of its own there, start with ",
					inlineCode("menu.AddRole(application.AppMenu)"), ". Wails leaves it out on other systems.",
				),
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "shipping"},
			l.T("h2", "Step 6: Make It an App"),
			l.T("p", inlineCode("go build"), " makes a program that you can run. For an app with an icon, get Wails' command:"),
			highlightBlock("shell", "go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0"),
			l.T("p", "It makes the icon and settings, in a folder called ", inlineCode("build"), ":"),
			highlightBlock("shell", "wails3 generate build-assets -name tips -dir build -productname Tips -productidentifier com.example.tips"),
			l.T("p",
				"The identifier has to be different from every other app's. Start it with a domain name that you own, backwards. The folder has files for other "+
					"systems too, which you can ignore.",
			),
			appGuideNoFrontEnd(p.iconTask),
			l.T("p", "Save this as ", inlineCode("Taskfile.yml"), ", next to ", inlineCode("main.go"), ":"),
			highlightBlock("yaml", `version: '3'

includes:
  common: ./build/Taskfile.yml
  `+p.taskfile+`

vars:
  APP_NAME: tips
  BIN_DIR: bin`),
			p.ship,
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "dialogs"},
			l.T("h2", "Opening Files and Other Dialogs"),
			l.T("p",
				"Dialogs are the system's own, and you make them with Wails. Add this to the File menu in ", inlineCode("newMenu"), ", before Quit. ",
				inlineCode("v.show"), " changes the page, and is in ", l.T("a", l.Attrs{"href": "/app-concepts#from-outside"}, "App Concepts"), ":",
			),
			highlightBlock("go", `file.Add("Open…").SetAccelerator("CmdOrCtrl+O").OnClick(func(*application.Context) {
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
			l.T("h2", "Testing"),
			l.T("p",
				"Your pages can be tested in a browser as they would be for a web app, and ", l.T("a", l.Attrs{"href": "/app-concepts"}, "App Concepts"),
				" says how to open your app in one. ", inlineCode("hlivewails/wailstest"), ", which drives an app's real window, is for macOS only.",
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
						"and saves files from native menus, and colours the code as you type. It was made on a Mac.",
				),
				l.T("li", "If you use git, leave out what the builds make: ", p.ignore, "."),
			),
		),
	)

	return page
}

// windowsBuild makes the Windows app, on any computer.
func windowsBuild(c *computerChoice) *l.Tag {
	return c.steps(
		onComputer("windows",
			highlightBlock("shell", `wails3 task windows:build
bin\tips.exe`),
			l.T("p",
				inlineCode("bin\\tips.exe"), " is the whole app, with its icon, and can be copied to another PC. For an installer, get ",
				externalLink("https://nsis.sourceforge.io/", "NSIS"), ", and run ", inlineCode("wails3 task windows:package"), ".",
			),
		),
		onComputer("mac linux",
			l.T("p",
				"This is for most PCs. For one with an ARM processor, use ", inlineCode("arm64"), " instead of ", inlineCode("amd64"), ":",
			),
			highlightBlock("shell", "wails3 task windows:build ARCH=amd64"),
			l.T("p", inlineCode("bin/tips.exe"), " is the whole app, with its icon. Copy it to a PC to run it."),
		),
	)
}

// linuxBuild makes the Linux app, on any computer.
func linuxBuild(c *computerChoice) *l.Tag {
	return c.steps(
		onComputer("linux",
			highlightBlock("shell", `wails3 task linux:build
./bin/tips`),
			l.T("p",
				"That's a program, and a ", inlineCode(".desktop"), " file that gives it a name and an icon in the desktop's menus. To give it to other people, make a package. ",
				"This makes one for Debian and Ubuntu, in ", inlineCode("bin"), ":",
			),
			highlightBlock("shell", "wails3 task linux:create:deb"),
			l.T("p",
				"The package is for a PC's processor unless it's told otherwise. On an ARM computer, put ", inlineCode("GOARCH=arm64"), " before the command.",
			),
			l.T("p",
				"There's also ", inlineCode("linux:create:rpm"), " and ", inlineCode("linux:create:appimage"), ", and ", inlineCode("linux:package"),
				" makes all of them. An AppImage needs the ", inlineCode("file"), " command.",
			),
		),
		onComputer("mac windows",
			l.T("p",
				"This is for most computers. For one with an ARM processor, use ", inlineCode("arm64"), " instead of ", inlineCode("amd64"), ":",
			),
			desktopGitBash(),
			highlightBlock("shell", "wails3 task linux:build ARCH=amd64 EXTRA_TAGS=purego"),
			desktopPurego("a Linux"),
			l.T("p", "Copy ", inlineCode("bin/tips"), " to a computer with Linux to run it. It needs GTK 4 and WebKitGTK 6 there."),
			onComputer("windows",
				l.T("p", "Windows doesn't mark files as programs, so do that once it's on Linux:"),
				highlightBlock("shell", "chmod +x tips"),
			),
			onComputer("mac",
				l.T("p", "To give it to other people, make a package. This makes one for Debian and Ubuntu, which also installs what the app needs:"),
				highlightBlock("shell", "wails3 task linux:create:deb ARCH=amd64 EXTRA_TAGS=purego"),
			),
		),
	)
}

// desktopTools is what to install to run a desktop app on the reader's computer.
func desktopTools(c *computerChoice) *l.Tag {
	return c.steps(
		onComputer("mac",
			l.T("ul",
				l.T("li", externalLink("https://go.dev/dl/", "Go"), "."),
				l.T("li", "Xcode's command line tools, as Wails uses cgo and the web view that's part of macOS:"),
			),
			highlightBlock("shell", "xcode-select --install"),
		),
		onComputer("windows",
			l.T("ul",
				l.T("li", "Windows 10 or 11, and ", externalLink("https://go.dev/dl/", "Go"), "."),
				l.T("li",
					"The WebView2 runtime, which the window shows your page with. It's part of Windows 11, and Windows 10 gets it with its updates. If it's missing, ",
					externalLink("https://developer.microsoft.com/microsoft-edge/webview2/", "Microsoft has it"), ".",
				),
			),
			l.T("p", "There's no C compiler to install, as Wails doesn't use cgo on Windows. The commands here are for PowerShell."),
		),
		onComputer("linux",
			l.T("ul",
				l.T("li", externalLink("https://go.dev/dl/", "Go"), "."),
				l.T("li", "A C compiler, GTK, and WebKitGTK, as Wails uses cgo and the system's web view. On Debian or Ubuntu:"),
			),
			highlightBlock("shell", "sudo apt install build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev"),
			l.T("p", "On Fedora:"),
			highlightBlock("shell", "sudo dnf install gcc pkg-config gtk4-devel webkitgtk6.0-devel"),
			l.T("p", "Once you have Wails' command, which is in the last step, ", inlineCode("wails3 doctor"), " says what's missing."),
		),
	)
}

const desktopAppMain = `package main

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
	app, bridge := hlivewails.New(application.Options{Name: "Tips"}, assets)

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

const desktopAppMenu = `package main

import (
	"fmt"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// choosePercent changes the page. The page sets it, so it's nil until the window has connected.
var choosePercent atomic.Pointer[func(percent int)]

func newMenu(app *application.App) *application.Menu {
	menu := app.Menu.New()

	file := menu.AddSubmenu("File")
	file.Add("Quit").SetAccelerator("CmdOrCtrl+Q").OnClick(func(*application.Context) {
		app.Quit()
	})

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

	return menu
}`

// desktopAppCSSRules is what the Windows and Linux stylesheets have in common.
const desktopAppCSSRules = `

* { box-sizing: border-box; }

body {
	margin: 0;
	padding: 20px;
	background: var(--window);
	font: var(--font);
	cursor: default;
	user-select: none;
}

/* The title bar has the app's name */
h1 { display: none; }

/* A row in a group */
.field, dl div {
	display: flex;
	align-items: center;
	justify-content: space-between;
	min-height: 40px;
	padding: 0 12px;
}

.field, dl { margin: 0 0 16px; background: var(--group); border: 1px solid var(--separator); border-radius: var(--radius); }

input {
	width: 110px;
	padding: 4px 8px;
	border: 1px solid var(--separator);
	border-radius: 4px;
	background: Field;
	color: FieldText;
	font: inherit;
	text-align: right;
	user-select: text;
}

/* In the accent color that the person has chosen */
input:focus { outline: 2px solid AccentColor; outline-offset: -1px; }

.choices { display: flex; gap: 4px; margin: 0 0 16px; }

button {
	flex: 1;
	height: 32px;
	border: 1px solid var(--separator);
	border-radius: 4px;
	background: var(--group);
	color: inherit;
	font: inherit;
}

button[aria-pressed="true"] { background: AccentColor; color: AccentColorText; }

dl { margin: 0; }
dl div + div { border-top: 1px solid var(--separator); }
dd { margin: 0; color: var(--secondary); font-variant-numeric: tabular-nums; }`

const windowsAppCSS = `:root {
	color-scheme: light dark;
	--font: 14px "Segoe UI Variable", "Segoe UI", system-ui;
	--radius: 8px;
	--window: #f3f3f3;
	--group: #fbfbfb;
	--separator: #0000001a;
	--secondary: #0000009e;
}

@media (prefers-color-scheme: dark) {
	:root {
		--window: #202020;
		--group: #2b2b2b;
		--separator: #ffffff1a;
		--secondary: #ffffffc9;
	}
}` + desktopAppCSSRules

const linuxAppCSS = `:root {
	color-scheme: light dark;
	--font: 1rem system-ui;
	--radius: 12px;
	--window: #fafafa;
	--group: #ffffff;
	--separator: #00000026;
	--secondary: #0000008c;
}

@media (prefers-color-scheme: dark) {
	:root {
		--window: #242424;
		--group: #303030;
		--separator: #ffffff26;
		--secondary: #ffffff8c;
	}
}` + desktopAppCSSRules
