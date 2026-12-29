package page

import l "github.com/SamHennessy/hlive"

// The finished app is in examples/tips. A test checks that the code here is the same.

const tipsExample = "https://github.com/SamHennessy/hlive/tree/main/hlivedocs/examples/tips"

// MultiPlatform is the guide that makes one project into a website, and an app for every platform.
func MultiPlatform(c *computerChoice) *l.Page {
	page := l.NewPage()

	guidePage(c, page, "HLive - Multi Platform", "Multi Platform", "/multi-platform",
		l.T("div", l.Class("page-header"),
			l.T("h1", l.Class("page-title"), "Multi Platform"),
			l.T("p", l.Class("page-subtitle"), "Make one app for the web, macOS, Windows, Linux, iOS, and Android, step by step."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "overview"},
			l.T("p",
				"You'll start with an empty folder, and end with one project that makes a website and five apps. They share the page and what it does. "+
					"Each has a small stylesheet of its own, so it looks at home where it's used.",
			),
			l.T("p",
				"The quick start guides make the same tip calculator for one platform at a time, and explain more of the code. The finished project is in ",
				externalLink(tipsExample, "examples/tips"), ".",
			),
			phonePictures(
				picture{"multi-ios.png", "The tip calculator on an iPhone, with a large title and a blue button"},
				picture{"multi-android.png", "The tip calculator on an Android phone, with rounded purple buttons"},
			),
			windowPictures(
				picture{"multi-web.png", "The tip calculator in a browser"},
				picture{"multi-macos.png", "The page in the Mac app's window"},
				picture{"multi-linux.png", "The tip calculator in a Linux window, with a menu bar"},
			),
			l.T("div", l.Class("note-box"),
				l.T("p",
					l.T("strong", "What's been checked. "), "Every version was built on a Mac. The website and the Mac app were used there, the Linux app in a container, and the phone apps in "+
						"a simulator and an emulator. The Windows app hasn't been run yet, and neither have the steps for working on Windows. If one is wrong, please ",
					externalLink("https://github.com/SamHennessy/hlive/issues", "say so"), ".",
				),
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "install"},
			l.T("h2", "What You Need"),
			l.T("p", "Choose the computer that you're working on. The steps change to match, all the way down the page:"),
			desktopTools(c),
			l.T("p", "Then get Wails' command, ", inlineCode("wails3"), ", which builds the apps:"),
			highlightBlock("shell", "go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0"),
			l.T("p", "The phones need more than that, which is in their own steps."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "project"},
			l.T("h2", "Step 1: The Project"),
			l.T("p", "Make a new module, with a folder for the page, and one for the website:"),
			projectStep(c, "tips/calculator/assets", "tips/web"),
			l.T("p", "This is where everything will go:"),
			highlightBlock("text", `tips/
  calculator/   the page, and its stylesheets
  web/          the website
  main.go       the app, for all five systems
  menu.go       the app's menu, on a computer
  build/        icons and settings for each system`),
			l.T("p", "The page doesn't know what it's in. The website and the app are two small programs that show it."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "page"},
			l.T("h2", "Step 2: The Page That They Share"),
			l.T("p", "Save this as ", inlineCode("calculator/page.go"), ":"),
			highlightBlock("go", multiPage),
			l.T("p", "Each version gets two stylesheets: ", inlineCode("app.css"), ", which they share, and one that's named after its platform."),
			l.T("p", "Save this as ", inlineCode("calculator/calculator.go"), ":"),
			highlightBlock("go", multiCalculator),
			l.T("p",
				inlineCode("ready"), " is for what's outside the page, like a menu. That isn't an HLive event handler, so HLive doesn't know to look for changes when it's done. ",
				inlineCode("l.Do"), " makes the change on the page's behalf.",
			),
			l.T("p", "Save this as ", inlineCode("calculator/assets/app.css"), ". It has the layout, and leaves the sizes and colours to the platform:"),
			highlightBlock("css", multiCSS),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "website"},
			l.T("h2", "Step 3: The Website"),
			l.T("p", "Save this as ", inlineCode("web/main.go"), ":"),
			highlightBlock("go", multiWebMain),
			l.T("p", "And this as ", inlineCode("calculator/assets/web.css"), ":"),
			highlightBlock("css", multiWebCSS),
			l.T("p", inlineCode("light-dark()"), " has the colour for light mode, then the one for dark mode. Browsers have had it since 2024."),
			l.T("p", "Get the modules that it uses, and run it:"),
			highlightBlock("shell", `go mod tidy
go run ./web`),
			l.T("p", "Go to ", externalLink("http://localhost:3000", "http://localhost:3000"), ", and type a bill. Press Ctrl+C to stop it."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "app"},
			l.T("h2", "Step 4: The App"),
			l.T("p",
				"The app is made by ", externalLink("https://v3.wails.io/", "Wails"), ", and HLive works with it through a module called ", inlineCode("hlivewails"),
				". One ", inlineCode("main.go"), " is enough for every system:",
			),
			highlightBlock("go", multiMain),
			l.T("p", "Save this as ", inlineCode("menu.go"), ". It uses the function that the page gives to ", inlineCode("ready"), ":"),
			highlightBlock("go", multiMenu),
			l.T("p",
				inlineCode("runtime.GOOS"), " is the system that the app was built for, so use it wherever they differ. The website doesn't have a menu. It has many visitors, and this menu "+
					"is for the one person who's using the app.",
			),
			l.T("p", "Then add a stylesheet for each system. In ", inlineCode("calculator/assets"), ", save this as ", inlineCode("darwin.css"), ", which is Go's name for macOS:"),
			highlightBlock("css", multiDarwinCSS),
			l.T("p", "This as ", inlineCode("windows.css"), ":"),
			highlightBlock("css", multiWindowsCSS),
			l.T("p", "And this as ", inlineCode("linux.css"), ":"),
			highlightBlock("css", multiLinuxCSS),
			l.T("p", "Get the new modules, and run it. The first build takes a minute or so:"),
			highlightBlock("shell", `go mod tidy
go run .`),
			desktopRunNotes(),
			l.T("p", "A window opens with the same calculator. Type a bill, and press ⌘3 on a Mac, or Ctrl+3 on Windows or Linux. The tip changes to 20%."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "build-files"},
			l.T("h2", "Step 5: The Build Files"),
			l.T("p", "An app needs an icon, a name, and settings, and they're different on each system. Wails makes them all, in a folder called ", inlineCode("build"), ":"),
			highlightBlock("shell", "wails3 generate build-assets -name tips -dir build -productname Tips -productidentifier com.example.tips"),
			l.T("p", "The identifier has to be different from every other app's. Start it with a domain name that you own, backwards."),
			l.T("p",
				"Wails expects a front end that's built with npm, and yours is made in Go. So replace everything in ", inlineCode("build/Taskfile.yml"),
				" with these tasks. The first two do nothing, and the last makes the icons for Linux:",
			),
			highlightBlock("yaml", multiBuildTaskfile),
			l.T("p", "Save this as ", inlineCode("Taskfile.yml"), ", next to ", inlineCode("main.go"), ". It's what ", inlineCode("wails3"), " reads to build your apps:"),
			highlightBlock("yaml", multiTaskfile),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "desktop"},
			l.T("h2", "Step 6: Build for macOS, Windows, and Linux"),
			l.T("p",
				"You can build all three on the computer that you have. The programs for macOS and Linux are both called ", inlineCode("bin/tips"),
				", so copy one somewhere else before you build the other.",
			),
			l.T("h3", "macOS"),
			macOSBuild(c),
			l.T("h3", "Windows"),
			windowsBuild(c),
			l.T("h3", "Linux"),
			linuxBuild(c),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "ios"},
			l.T("h2", "Step 7: The iPhone App"),
			l.T("p", "Save this as ", inlineCode("calculator/assets/ios.css"), ":"),
			highlightBlock("css", multiIOSCSS),
			c.steps(
				onComputer("mac",
					l.T("p",
						"Get ", externalLink("https://apps.apple.com/app/xcode/id497799835", "Xcode"), ", and open it once to accept its licence. Choose iOS when it asks which platforms to install. "+
							"Then start an iPhone simulator. In Xcode's menu, under Open Developer Tool, it's called Simulator, or Device Hub from Xcode 27. When you see its home screen:",
					),
					highlightBlock("shell", "wails3 task ios:run"),
					l.T("p", "The first build takes a few minutes, and the screen can stay blank for a few seconds after that."),
				),
				onComputer("windows linux",
					l.T("p", "Apple's tools for this only run on a Mac, so build the iPhone app when you have one to use. The project is ready for it, and the other versions don't need this step."),
				),
			),
			l.T("p", "The colours need iOS 17.5 or later. The ", l.T("a", l.Attrs{"href": "/ios-apps"}, "iOS guide"), " has more about saving things, the keyboard, and testing."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "android"},
			l.T("h2", "Step 8: The Android App"),
			l.T("p", "Save this as ", inlineCode("calculator/assets/android.css"), ":"),
			highlightBlock("css", multiAndroidCSS),
			l.T("p",
				"Get ", externalLink("https://developer.android.com/studio", "Android Studio"), ". In its SDK Manager, under SDK Tools, add \"NDK (Side by side)\". "+
					"In its Device Manager, make a phone with Android 16, or API 36. Then say where Android's tools and Java are:",
			),
			androidTools(c),
			l.T("p", "Next, the app's own settings:"),
			c.steps(
				onComputer("mac linux",
					l.T("p", "In ", inlineCode("build/android/app/build.gradle"), ", change the app's ID. It's the same as in ", inlineCode("Taskfile.yml"), ":"),
					highlightBlock("groovy", `applicationId = "com.example.tips"`),
					l.T("p", "The other files are in ", inlineCode("build/android/app/src/main/res"), ". In ", inlineCode("values/strings.xml"), ", change the name that's under the icon:"),
					highlightBlock("xml", `<string name="app_name">Tips</string>`),
					l.T("p", "In ", inlineCode("values/themes.xml"), ", replace the line for ", inlineCode("android:windowBackground"), ", so that the clock can be seen in light and dark mode:"),
					highlightBlock("xml", multiAndroidTheme),
					l.T("p", "And in ", inlineCode("layout/activity_main.xml"), ", add this line to the ", inlineCode("FrameLayout"), ", to keep the page clear of the clock and the keyboard:"),
					highlightBlock("xml", multiAndroidLayout),
				),
				onComputer("windows",
					l.T("p", "Save this as ", inlineCode("wails.yaml"), ", next to ", inlineCode("main.go"), ". Only Wake reads it, and it doesn't use the ", inlineCode("build"), " folder:"),
					highlightBlock("yaml", multiWailsYAML),
					l.T("p",
						"Wake can't change everything yet. The clock is white, the title is sometimes under it, and the name under the icon is Wails App. The ",
						l.T("a", l.Attrs{"href": "/android-apps#run"}, "Android guide"), " says how to change the name.",
					),
				),
			),
			l.T("p", "Start the phone from the Device Manager. When you see its home screen:"),
			androidRun(c),
			l.T("p", "The first build takes a few minutes."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "online"},
			l.T("h2", "Step 9: Put the Website Online"),
			l.T("p", "This builds it for a server with Linux. If the server has an ARM processor, use ", inlineCode("arm64"), " instead of ", inlineCode("amd64"), ":"),
			webBuild(c, "./web"),
			l.T("p",
				"The result is one file with everything in it. Copy it to your server and run it. The ", l.T("a", l.Attrs{"href": "/tutorial#online"}, "web guide"),
				" says how to add HTTPS.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "next"},
			l.T("h2", "What to Know Next"),
			l.T("ul",
				l.T("li",
					l.T("strong", "Adding to the page. "), "A change in ", inlineCode("calculator"), " is in every version the next time that you build it. Try it with ",
					inlineCode("go run ./web"), " first, as that's the quickest.",
				),
				l.T("li",
					l.T("strong", "When a stylesheet isn't enough. "), "A phone app may need another layout, and not only other colours. The ", externalLink(todoExample, "to-do example"),
					" has a page for each platform, and shares only what the list does.",
				),
				l.T("li",
					l.T("strong", "The icon. "), "Change ", inlineCode("build/appicon.png"), " for Linux, ", inlineCode("build/darwin/icons.icns"), " for macOS, ",
					inlineCode("build/windows/icon.ico"), " for Windows, and the ", inlineCode("mipmap"), " folders in ", inlineCode("build/android/app/src/main/res"), " for Android.",
				),
				l.T("li",
					l.T("strong", "Using git. "), "Leave out what the builds make. The example's ", externalLink(tipsExample+"/.gitignore", ".gitignore"), " has the list.",
				),
				l.T("li",
					l.T("a", l.Attrs{"href": "/app-concepts"}, "App Concepts"), " has what's the same in every app, such as how long a page lasts.",
				),
			),
		),
	)

	return page
}

const multiAndroidTheme = `<item name="android:windowBackground">?android:attr/colorBackground</item>
<item name="android:windowLightStatusBar">?attr/isLightTheme</item>`

const multiAndroidLayout = `android:fitsSystemWindows="true"`

const multiPage = `// Package calculator is the page that every version of the app shows.
package calculator

import (
	"embed"

	l "github.com/SamHennessy/hlive"
)

//go:embed assets/*
var Assets embed.FS

// Page makes the page. The platform is the name of its stylesheet. If ready isn't nil, it's called when the page has
// connected, with a function that changes the tip from outside the page.
func Page(platform string, ready func(choose func(percent int))) *l.Page {
	page := l.NewPage()
	page.DOM().HTML().Add(l.Attrs{"lang": "en"})
	page.DOM().Title().Add("Tips")
	page.DOM().Head().Add(
		l.T("meta", l.Attrs{"name": "viewport", "content": "width=device-width, initial-scale=1, viewport-fit=cover"}),
		l.T("link", l.Attrs{"rel": "stylesheet", "href": "/assets/app.css"}),
		l.T("link", l.Attrs{"rel": "stylesheet", "href": "/assets/" + platform + ".css"}),
	)
	page.DOM().Body().Add(calculator(ready))

	return page
}`

const multiCalculator = `package calculator

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

	l "github.com/SamHennessy/hlive"
)

func calculator(ready func(choose func(percent int))) *l.ComponentMountable {
	var (
		bill    float64
		percent = 15

		tip     = l.Box("0.00")
		total   = l.Box("0.00")
		choices = l.T("div", l.Class("choices"), l.Attrs{"role": "group", "aria-label": "Tip"})
		buttons = map[int]*l.Component{}
	)

	// update shows the tip for the bill and the percentage
	update := func() {
		// To the nearest cent
		amount := math.Round(bill*float64(percent)) / 100
		tip.Set(fmt.Sprintf("%.2f", amount))
		total.Set(fmt.Sprintf("%.2f", bill+amount))

		for value, button := range buttons {
			button.Add(l.Attrs{"aria-pressed": strconv.FormatBool(value == percent)})
		}
	}

	for _, value := range []int{10, 15, 20} {
		buttons[value] = l.C("button", fmt.Sprintf("%d%%", value),
			l.On("click", func(context.Context, l.Event) {
				percent = value
				update()
			}),
		)
		choices.Add(buttons[value])
	}

	input := l.C("input", l.Attrs{"name": "bill", "inputmode": "decimal", "placeholder": "0.00", "autocomplete": "off"},
		l.On("input", func(_ context.Context, e l.Event) {
			// Some keyboards have a comma for the decimal point. What isn't a number counts as 0.
			bill, _ = strconv.ParseFloat(strings.ReplaceAll(e.Value, ",", "."), 64)
			update()
		}),
	)

	update()

	root := l.CM("main",
		l.T("h1", "Tips"),
		l.T("label", l.Class("field"), l.T("span", "Bill"), input),
		choices,
		l.T("dl",
			l.T("div", l.T("dt", "Tip"), l.T("dd", tip)),
			l.T("div", l.T("dt", "Total"), l.T("dd", total)),
		),
	)

	root.SetMount(func(ctx context.Context) {
		if ready == nil {
			return
		}

		ready(func(value int) {
			l.Do(ctx, func(context.Context) {
				percent = value
				update()
			})
		})
	})

	return root
}`

const multiCSS = `:root { color-scheme: light dark; }

* { box-sizing: border-box; }

body {
	margin: 0;
	padding: var(--padding);
	background: var(--page);
	color: var(--text, CanvasText);
	font: var(--font);
	-webkit-tap-highlight-color: transparent;
}

h1 { margin: 0 0 1rem; }

/* A row in a group */
.field, dl div {
	display: flex;
	align-items: center;
	justify-content: space-between;
	min-height: var(--row);
	padding: 0 0.75rem;
}

.field, dl { background: var(--group); border: 1px solid var(--line); border-radius: var(--radius); }
.field, .choices { margin: 0 0 1rem; }
.field:focus-within { outline: 2px solid var(--accent); outline-offset: -1px; }

input {
	width: 60%;
	padding: 0.25rem 0;
	border: 0;
	outline: 0;
	background: none;
	color: inherit;
	font: inherit;
	text-align: right;
}

.choices { display: flex; gap: 0.5rem; }

button {
	flex: 1;
	min-height: var(--button);
	border: 1px solid var(--line);
	border-radius: var(--button-radius);
	background: var(--group);
	color: inherit;
	font: inherit;
}

button[aria-pressed="true"] { background: var(--accent); border-color: var(--accent); color: var(--on-accent); }

dl { margin: 0; }
dl div + div { border-top: 1px solid var(--line); }
dd { margin: 0; font-variant-numeric: tabular-nums; }`

const multiWebMain = `package main

import (
	"log"
	"net/http"

	l "github.com/SamHennessy/hlive"

	"example.com/tips/calculator"
)

func main() {
	http.Handle("/", l.NewPageServer(func() *l.Page { return calculator.Page("web", nil) }))
	http.Handle("/assets/", http.FileServerFS(calculator.Assets))

	log.Println("Listening on http://localhost:3000")

	if err := http.ListenAndServe(":3000", nil); err != nil {
		log.Fatal(err)
	}
}`

const multiWebCSS = `:root {
	--padding: 1rem;
	--font: 1rem/1.5 system-ui;
	--row: 2.75rem;
	--button: 2.75rem;
	--radius: 0.5rem;
	--button-radius: 0.5rem;
	--page: light-dark(#f1f5f9, #0f172a);
	--group: light-dark(#ffffff, #1e293b);
	--line: light-dark(#cbd5e1, #475569);
	--accent: light-dark(#1d4ed8, #93c5fd);
	--on-accent: light-dark(#ffffff, #0f172a);
}

h1 { font-size: 1.5rem; line-height: 1.2; }

/* In the middle, and never wider than the screen */
main { max-width: 24rem; margin: 0 auto; }

button { cursor: pointer; }
button:focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; }`

const multiMain = `package main

import (
	"context"
	"log"
	"runtime"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivewails"
	"github.com/wailsapp/wails/v3/pkg/application"

	"example.com/tips/calculator"
)

func main() {
	app, bridge := hlivewails.New(application.Options{
		Name: "Tips",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	}, calculator.Assets)

	// GOOS is darwin, windows, linux, ios, or android, and each has a stylesheet
	bridge.AddPage("/", func(context.Context) *l.Page {
		return calculator.Page(runtime.GOOS, connectMenu)
	})

	window := application.WebviewWindowOptions{Title: "Tips", URL: "/", Width: 360, Height: 300}

	// Phones don't have a menu bar
	if runtime.GOOS != "ios" && runtime.GOOS != "android" {
		app.Menu.SetApplicationMenu(newMenu(app))

		window.UseApplicationMenu = true
	}

	app.Window.NewWithOptions(window)

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}`

const multiMenu = `package main

import (
	"fmt"
	"runtime"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// choosePercent changes the page. It's nil until the page has connected.
var choosePercent atomic.Pointer[func(percent int)]

func connectMenu(choose func(percent int)) {
	choosePercent.Store(&choose)
}

func newMenu(app *application.App) *application.Menu {
	menu := app.Menu.New()

	if runtime.GOOS == "darwin" {
		// The one with the app's name, which has Quit
		menu.AddRole(application.AppMenu)
	} else {
		menu.AddSubmenu("File").Add("Quit").SetAccelerator("CmdOrCtrl+Q").OnClick(func(*application.Context) {
			app.Quit()
		})
	}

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

const multiDarwinCSS = `:root {
	--padding: 20px;
	--font: -apple-system-body;
	--row: 36px;
	--button: 24px;
	--radius: 8px;
	--button-radius: 6px;
	--page: light-dark(#ececec, #1e1e1e);
	--group: light-dark(#f7f7f7, #2c2c2c);
	--line: light-dark(#0000001a, #ffffff1a);
	--accent: AccentColor;
	--on-accent: AccentColorText;
}

/* The title bar has the app's name */
h1 { display: none; }

/* Text in an app's window can't usually be selected, except in fields */
body { cursor: default; -webkit-user-select: none; }
input { -webkit-user-select: text; }`

const multiWindowsCSS = `:root {
	--padding: 20px;
	--font: 14px "Segoe UI Variable", "Segoe UI", system-ui;
	--row: 40px;
	--button: 32px;
	--radius: 8px;
	--button-radius: 4px;
	--page: light-dark(#f3f3f3, #202020);
	--group: light-dark(#fbfbfb, #2b2b2b);
	--line: light-dark(#0000001a, #ffffff1a);
	--accent: AccentColor;
	--on-accent: AccentColorText;
}

/* The title bar has the app's name */
h1 { display: none; }

/* Text in an app's window can't usually be selected, except in fields */
body { cursor: default; user-select: none; }
input { user-select: text; }`

const multiLinuxCSS = `:root {
	--padding: 20px;
	--font: 1rem system-ui;
	--row: 40px;
	--button: 34px;
	--radius: 12px;
	--button-radius: 9px;
	--page: light-dark(#fafafa, #242424);
	--group: light-dark(#ffffff, #303030);
	--line: light-dark(#00000026, #ffffff26);
	--accent: AccentColor;
	--on-accent: AccentColorText;
}

/* The title bar has the app's name */
h1 { display: none; }

/* Text in an app's window can't usually be selected, except in fields */
body { cursor: default; -webkit-user-select: none; user-select: none; }
input { -webkit-user-select: text; user-select: text; }`

const multiIOSCSS = `:root {
	/* Clear of the clock */
	--padding: calc(env(safe-area-inset-top) + 44px) 16px env(safe-area-inset-bottom);
	--font: -apple-system-body;
	--row: 44px;
	--button: 44px;
	--radius: 10px;
	--button-radius: 10px;
	--page: light-dark(#f2f2f7, #000000);
	--group: light-dark(#ffffff, #1c1c1e);
	--line: light-dark(#3c3c434a, #54545899);
	--accent: light-dark(#007aff, #0a84ff);
	--on-accent: #ffffff;
}

h1 { font: -apple-system-large-title; font-weight: 700; }`

const multiAndroidCSS = `:root {
	/* Clear of the clock */
	--padding: env(safe-area-inset-top) 16px env(safe-area-inset-bottom);
	--font: 400 1rem/1.5 Roboto, sans-serif;
	--row: 56px;
	--button: 48px;
	--radius: 12px;
	--button-radius: 24px;
	/* The same as the window, which is behind the clock */
	--page: light-dark(#ffffff, #121212);
	--text: light-dark(#1d1b20, #e6e0e9);
	--group: light-dark(#f3edf7, #211f26);
	--line: light-dark(#cac4d0, #49454f);
	--accent: light-dark(#6750a4, #d0bcff);
	--on-accent: light-dark(#ffffff, #381e72);
}

h1 { margin: 0; font-size: 1.375rem; font-weight: 400; line-height: 64px; }
button { font-weight: 500; }`

const multiBuildTaskfile = `version: '3'

tasks:
  go:mod:tidy:
    internal: true

  build:frontend:
    internal: true

  generate:icons:
    internal: true
    dir: build
    cmds:
      - wails3 generate icons -input appicon.png -macfilename "" -windowsfilename "" -linuxoutputdir linux/icons -linuxsizes 16,32,48,64,128,256,512`

const multiTaskfile = `version: '3'

includes:
  common: ./build/Taskfile.yml
  darwin: ./build/darwin/Taskfile.yml
  windows: ./build/windows/Taskfile.yml
  linux: ./build/linux/Taskfile.yml
  ios: ./build/ios/Taskfile.yml
  android:
    taskfile: ./build/android/Taskfile.yml
    vars:
      APP_ID: com.example.tips

vars:
  APP_NAME: tips
  BIN_DIR: bin`

const multiWailsYAML = `version: 3

project:
  name: tips
  product_name: Tips
  identifier: com.example.tips
  version: 1.0.0

frontend:
  disabled: true`
