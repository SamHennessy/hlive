package page

import l "github.com/SamHennessy/hlive"

func IOSApps() *l.Page {
	page := l.NewPage()

	DocPage(page, "HLive - iOS", "iOS", "/ios-apps",
		l.T("div", l.Class("page-header"),
			l.T("h1", l.Class("page-title"), "iOS"),
			l.T("p", l.Class("page-subtitle"), "Make an interactive iPhone app, step by step."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "overview"},
			l.T("p",
				"You'll start with an empty folder, and end with a tip calculator that runs on an iPhone. The app is made by ",
				externalLink("https://v3.wails.io/", "Wails"), ", and HLive works with it through a module called ", inlineCode("hlivewails"), ".",
			),
			appGuideAgentNote("hlive-ios"),
			phonePictures(picture{"ios-app.png", "The finished tip calculator on an iPhone, with a bill of 80.50, a tip of 12.08, and a total of 92.58"}),
			l.T("p", "This has been checked in the iOS Simulator, and not yet on a real iPhone."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "install"},
			l.T("h2", "What You Need"),
			l.T("ul",
				l.T("li", "A Mac, with ", externalLink("https://go.dev/dl/", "Go"), "."),
				l.T("li",
					externalLink("https://apps.apple.com/app/xcode/id497799835", "Xcode"), ". Open it once to accept its licence, and choose iOS when it asks which "+
						"platforms to install.",
				),
				l.T("li", "Wails' command, ", inlineCode("wails3"), ", which builds the app:"),
			),
			highlightBlock("shell", "go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0"),
		),

		phoneAppProject(highlightBlock("shell", `mkdir -p tips/assets
cd tips
go mod init example.com/tips`)),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "build-files"},
			l.T("h2", "Step 2: The iOS Project"),
			l.T("p", "An iPhone app needs an icon, settings, and a little code from Apple's side. Wails makes all of that, in a folder called ", inlineCode("build"), ":"),
			highlightBlock("shell", "wails3 generate build-assets -name tips -dir build -productname Tips -productidentifier com.example.tips"),
			l.T("p",
				"The identifier has to be different from every other app's. Start it with a domain name that you own, backwards. The folder has files for other "+
					"systems too, which you can ignore.",
			),
			appGuideNoFrontEnd(""),
			l.T("p", "And save this as ", inlineCode("Taskfile.yml"), ", next to ", inlineCode("main.go"), ". It's what ", inlineCode("wails3"), " reads to build your app:"),
			highlightBlock("yaml", `version: '3'

includes:
  common: ./build/Taskfile.yml
  ios: ./build/ios/Taskfile.yml

vars:
  APP_NAME: tips
  BIN_DIR: bin`),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "run"},
			l.T("h2", "Step 3: Run It"),
			l.T("p",
				"Start an iPhone simulator first. In Xcode's menu, under Open Developer Tool, it's called Simulator, or Device Hub from Xcode 27. "+
					"Choose an iPhone there, and wait for its home screen. Then:",
			),
			highlightBlock("shell", "wails3 task ios:run"),
			l.T("p", "The first build takes a few minutes. The screen can stay blank for a few seconds after that, then you'll see:"),
			phonePictures(picture{"ios-hello.png", "The top of an iPhone's screen, with the words Hello from Go under the clock"}),
			l.T("p", "Each run installs the app again, which deletes anything that it had saved."),
		),

		appGuideInteractive(interactiveStep{
			number: 4, run: "wails3 task ios:run", device: "phone",
			result: phonePictures(picture{"ios-plain.png", "The calculator on an iPhone without any styling, with a bill typed in and the number keys"}),
			notes:  []any{l.T("li", inlineCode("inputmode"), " brings up the number keys.")},
		}),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "look"},
			l.T("h2", "Step 5: Make It Look Like an iPhone App"),
			l.T("p", "The page is right, so this only needs a stylesheet. Replace what's in ", inlineCode("assets/app.css"), ":"),
			highlightBlock("css", iosAppCSS),
			l.T("p", "Run it one more time:"),
			phonePictures(
				picture{"ios-app.png", "The finished calculator in light mode, with a large title, rounded groups, and a segmented control"},
				picture{"ios-dark.png", "The same in dark mode"},
			),
			l.T("ul",
				l.T("li", inlineCode("-apple-system-body"), " and the others like it are Apple's own font, at the size that the person has chosen in Settings."),
				l.T("li", inlineCode("env(safe-area-inset-top)"), " is how much of the page is under the clock."),
				l.T("li", "Rows are 44 pixels high, the smallest that Apple recommends for something to touch."),
			),
			l.T("p",
				externalLink("https://developer.apple.com/design/human-interface-guidelines", "Apple's Human Interface Guidelines"),
				" say what belongs where in an iPhone app.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "next"},
			l.T("h2", "What to Know Next"),
			l.T("p", l.T("a", l.Attrs{"href": "/app-concepts"}, "App Concepts"), " has what's the same on every platform, such as how long a page lasts. On a phone, there's also:"),
			l.T("ul",
				l.T("li",
					l.T("strong", "Saving things. "), "Put files in the folder that ", inlineCode("application.Mobile.StoragePath()"),
					" gives you. Save after each change, as iOS can stop an app that's in the background without telling it.",
				),
				l.T("li",
					l.T("strong", "The keyboard covers the page. "), "When a field is low on the screen, iOS slides the whole page up to show it. A bar that stays at the "+
						"top slides away too, unless it has ", inlineCode("top: var(--hlivewails-top, 0px)"), ".",
				),
				l.T("li",
					l.T("strong", "Fields that won't take text. "), "If you turn off text selection with ", inlineCode("-webkit-user-select: none"),
					", turn it back on for ", inlineCode("input"), ". Otherwise iOS doesn't let people type in them.",
				),
				l.T("li",
					l.T("strong", "Using git. "), "Leave out what the builds make: ", inlineCode("bin/"), ", ", inlineCode(".task/"), ", and ", inlineCode("build/ios/xcode/"), ".",
				),
				l.T("li",
					l.T("strong", "Testing. "), inlineCode("hlivewails/mobiletest"), " uses the app in the simulator from a Go test, and takes pictures and video. "+
						"The ", externalLink(todoExample, "to-do example"), " has tests that use it, in a bigger app.",
				),
			),
		),
	)

	return page
}

const iosAppCSS = `:root {
	color-scheme: light dark;
	--background: #f2f2f7;
	--group: #ffffff;
	--label: #000000;
	--secondary: #3c3c4399;
	--separator: #3c3c434a;
	--track: #7676801f;
	--thumb: #ffffff;
}

@media (prefers-color-scheme: dark) {
	:root {
		--background: #000000;
		--group: #1c1c1e;
		--label: #ffffff;
		--secondary: #ebebf599;
		--separator: #54545899;
		--track: #7676803d;
		--thumb: #636366;
	}
}

* { box-sizing: border-box; }

body {
	margin: 0;
	padding: calc(env(safe-area-inset-top) + 44px) 16px env(safe-area-inset-bottom);
	background: var(--background);
	color: var(--label);
	font: -apple-system-body;
}

h1 { margin: 0 0 12px; font: -apple-system-large-title; font-weight: 700; }

/* A row in a group */
.field, dl div {
	display: flex;
	align-items: center;
	justify-content: space-between;
	min-height: 44px;
	padding: 0 16px;
}

.field, dl { margin: 0 0 20px; background: var(--group); border-radius: 10px; }

input {
	width: 60%;
	min-height: 44px;
	padding: 0;
	border: 0;
	outline: 0;
	background: none;
	color: inherit;
	font: inherit;
	text-align: right;
}

/* A segmented control */
.choices { display: flex; margin: 0 0 20px; padding: 2px; background: var(--track); border-radius: 9px; }

button {
	flex: 1;
	min-height: 32px;
	border: 0;
	border-radius: 7px;
	background: none;
	color: inherit;
	font: -apple-system-subheadline;
}

button[aria-pressed="true"] { background: var(--thumb); font-weight: 600; box-shadow: 0 1px 4px #0000001f; }

dl div + div { border-top: 0.5px solid var(--separator); }
dd { margin: 0; color: var(--secondary); font-variant-numeric: tabular-nums; }`
