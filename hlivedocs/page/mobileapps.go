package page

import l "github.com/SamHennessy/hlive"

const todoExample = "https://github.com/SamHennessy/hlive/tree/main/hlivedocs/examples/todo"

func MobileApps() *l.Page {
	page := l.NewPage()

	external := func(href, text string) *l.Tag {
		return l.T("a", l.Attrs{"href": href, "target": "_blank", "rel": "noopener noreferrer"}, text)
	}

	DocPage(page, "HLive - iOS and Android Apps", "iOS and Android Apps", "/mobile-apps",
		l.T("div", l.Class("page-header"),
			l.T("h1", l.Class("page-title"), "iOS and Android Apps"),
			l.T("p", l.Class("page-subtitle"), "Write what your app does once, in Go, and give each phone an app that looks like it belongs there."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "overview"},
			l.T("p",
				"An HLive page can be the whole screen of a phone app. It's one program in Go, as it is on the web, and it runs on the phone, "+
					"so it works without a connection. There's still no JavaScript to write.",
			),
			l.T("p",
				"The apps are made by ", external("https://v3.wails.io/", "Wails"), ", as ", l.T("a", l.Attrs{"href": "/desktop-apps"}, "desktop apps"),
				" are, through the ", inlineCode("hlivewails"), " module. This page is about what's different on a phone.",
			),
			l.T("div", l.Class("note-box"),
				l.T("p",
					l.T("strong", "Note: "), "so far this has been checked in the iOS Simulator and the Android Emulator, on a Mac, and not on real phones.",
				),
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "example"},
			l.T("h2", "Start from the Example"),
			l.T("p",
				"The ", external(todoExample, "to-do example"), " is a website, an iPhone app, and an Android app. It's meant to be copied, "+
					"and has the build files that Xcode and Android need. Its README lists what to install, and what to change to make it yours.",
			),
			highlightBlock("shell", `cd hlivedocs/examples/todo
go run ./web

# Wails' command, the same version as in go.mod
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0

(cd ios && wails3 task ios:run)

(cd android && wails3 task android:run)`),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "shared-logic"},
			l.T("h2", "Share the Logic, Not the Look"),
			l.T("p",
				"The three apps share a package that is the to-do list: adding, renaming, filtering, and saving. It doesn't know about HLive, or "+
					"about phones, so it's easy to test, and there's one place to fix a bug.",
			),
			highlightBlock("go", `func Open(path string) (*List, error)

func (l *List) Add(title string) error
func (l *List) Toggle(id int) error
func (l *List) Items(filter Filter) []Item

// OnChange has f called after each change
func (l *List) OnChange(f func()) (cancel func())`),
			l.T("p",
				"Each app has its own page and its own stylesheet. You could use one page for all of them, but people notice when an app doesn't "+
					"work like the others on their phone. The same thing has a different place on each:",
			),
			l.T("ul",
				l.T("li", l.T("strong", "Adding an item. "), "A field at the top of the website, a row at the end of the list on an iPhone, and a floating button that opens a sheet on Android."),
				l.T("li", l.T("strong", "Deleting one. "), "A button on the website, a swipe on an iPhone, and a button with an Undo message on Android."),
				l.T("li", l.T("strong", "Choosing what to see. "), "Links on the website, a segmented control on an iPhone, and filter chips on Android."),
			),
			l.T("p", "All three pages have the same two halves. Event handlers only ask the list for a change:"),
			highlightBlock("go", `v.clear = l.C("button", "Clear", l.On("click", func(context.Context, l.Event) {
	v.try(list.ClearDone())
}))`),
			l.T("p",
				"And one function shows what's in the list. It's called after every change, wherever that came from. That's outside of an event "+
					"handler, so it's done inside ", l.T("a", l.Attrs{"href": "/concepts#do"}, inlineCode("hlive.Do")), ":",
			),
			highlightBlock("go", `root.SetMount(func(ctx context.Context) {
	cancel := list.OnChange(func() {
		l.Do(ctx, func(context.Context) { v.refresh() })
	})
	root.SetUnmount(func(context.Context) { cancel() })

	v.refresh()
})`),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "main"},
			l.T("h2", "The Program"),
			l.T("p", "A phone app starts like a desktop app. Its one window is the whole screen:"),
			highlightBlock("go", `//go:embed assets/*
var assets embed.FS

func main() {
	app, bridge := hlivewails.New(application.Options{Name: "To-do"}, assets)

	// The app's own folder on the phone
	list, err := todo.Open(filepath.Join(application.Mobile.StoragePath(), "todo.json"))
	if err != nil {
		log.Fatal(err)
	}

	bridge.AddPage("/", func(context.Context) *l.Page { return Page(list) })

	app.Window.NewWithOptions(application.WebviewWindowOptions{Title: "To-do", URL: "/"})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}`),
			l.T("ul",
				l.T("li", "A phone can stop an app that isn't being looked at, without telling it. Save after each change, not when the app closes."),
				l.T("li", "Put fonts, styles, and pictures in ", inlineCode("assets"), ", not on another server. The phone may be offline."),
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "ios"},
			l.T("h2", "On an iPhone"),
			l.T("ul",
				l.T("li",
					l.T("strong", "Use the phone's fonts. "), inlineCode("font: -apple-system-body"), " and the others like it are the system font, at the text "+
						"size that the person has chosen in Settings.",
				),
				l.T("li",
					l.T("strong", "Stay out of the corners. "), "Add ", inlineCode("viewport-fit=cover"), " to the viewport's meta tag, and pad the page with ",
					inlineCode("env(safe-area-inset-top)"), " and the rest.",
				),
				l.T("li",
					l.T("strong", "Give people a field to touch. "), "iOS may not bring up the keyboard for a field that your code has given the focus.",
				),
				l.T("li",
					l.T("strong", "Leave room for the keyboard. "), "It covers the page, and iOS slides the page up to show the field. ",
					inlineCode("hlivewails"), " sets ", inlineCode("--hlivewails-top"), " to how far, so that a bar at the top can stay there:",
				),
			),
			highlightBlock("css", `body:has(input:focus) { min-height: 160dvh; }

header { position: sticky; top: var(--hlivewails-top, 0px); }`),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "android"},
			l.T("h2", "On Android"),
			l.T("ul",
				l.T("li",
					l.T("strong", "Follow Material 3. "), "Its colours have names for what they do, like ", inlineCode("surface"), " and ", inlineCode("primary"),
					". Use those names for your CSS variables, and dark mode is a second set of values.",
				),
				l.T("li",
					l.T("strong", "Stay out from under the bars. "), "The example's Android project sets ", inlineCode("--inset-top"), ", ", inlineCode("--inset-bottom"),
					", and the sides, to what the phone's own bars cover.",
				),
				l.T("li",
					l.T("strong", "Handle going back. "), "People expect it to close what's on top of the page. Add ", inlineCode("hlivewails.Back()"),
					" to the button that closes it, and going back clicks that button:",
				),
			),
			highlightBlock("go", `l.C("button", hlivewails.Back(), l.On("click", closeSheet), "Cancel")`),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "testing"},
			l.T("h2", "Testing on the Real Screen"),
			l.T("p",
				"Your pages can be tested in a browser, and you can open the app in one with the ", l.T("a", l.Attrs{"href": "/desktop-apps#in-a-browser"}, inlineCode("server"), " tag"),
				". But a browser on your computer has no status bar and no keyboard on the screen, and those are what go wrong. ",
				inlineCode("hlivewails/mobiletest"), " uses the app in the simulator or the emulator, and takes pictures and video of the whole screen:",
			),
			highlightBlock("go", `//go:build uitest

package main

func TestAdd(t *testing.T) {
	phone, err := mobiletest.Attach(mobiletest.Android, "com.example.hlive.todo")
	if err != nil {
		t.Fatal(err)
	}

	for _, err := range []error{
		phone.Tap(".fab"),
		phone.WaitForKeyboard(true),
		phone.Type("Milk"),
		phone.Snapshot("sheet.png"),
		phone.Enter(),
		phone.WaitFor(`+"`"+`document.querySelector("li")`+"`"+`),
		phone.SetDark(true),
		phone.Snapshot("dark.png"),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
}`),
			highlightBlock("shell", `wails3 task android:run UITEST=true
go test -tags uitest -v .`),
			l.T("ul",
				l.T("li",
					l.T("strong", "Look at the pictures. "), "A test can pass on a screen that's wrong. While making the example, the tests were happy with a "+
						"keyboard that covered the whole sheet.",
				),
				l.T("li",
					inlineCode("Record"), " makes a video, and saves a picture after each step beside it. That's for coding agents, which can look at pictures but often "+
						"can't play a video.",
				),
				l.T("li",
					"On Android these are real touches. The iOS Simulator has no command for that, so there they're made by JavaScript in the page. "+
						"Try the swipes on an iPhone by hand.",
				),
				l.T("li",
					"An app built with ", inlineCode("UITEST=true"), " can be controlled by any program on your computer. Don't give it to anyone.",
				),
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "agents"},
			l.T("h2", "With a Coding Agent"),
			l.T("p",
				"The ", l.T("a", l.Attrs{"href": "/claude-code-plugin"}, "Claude Code plugin"), " has a skill for each phone. They cover that platform's conventions, and "+
					"have the agent look at pictures of the running app before it says that it's done.",
			),
		),
	)

	return page
}
