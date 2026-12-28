---
name: hlive-ios
description: >-
  Build an iPhone or iPad app with HLive that looks and behaves like an iOS
  app, using the hlivewails module and Wails v3. Use when an HLive task
  mentions iOS, iPhone, iPad, Xcode, the iOS Simulator, SwiftUI-like UI, or
  Apple's Human Interface Guidelines, when adding an iOS app to an HLive
  project, or when testing one with mobiletest. For Android use hlive-android.
---

# HLive iOS apps

An HLive page can be an iPhone app. It's the same Go as on the web (see the
**hlive-core** skill), shown in a WKWebView that fills the screen, with no
JavaScript to write. [Wails v3](https://v3.wails.io/) makes the app, through
the `hlivewails` module.

People can tell at once when an app doesn't belong on their phone. So the
page has to follow Apple's conventions, and **you have to check that it does by
looking at pictures of it running**.

## Start from the example

Don't start from nothing: the build files are the hard part. Copy
[`hlivedocs/examples/todo`](https://github.com/SamHennessy/hlive/tree/main/hlivedocs/examples/todo)
from the HLive repository, delete `web/` and `android/` if they're not wanted,
and follow "Start your own app from this one" in its README, which lists every
file that has the app's name or ID in it.

```shell
git clone --depth 1 https://github.com/SamHennessy/hlive /tmp/hlive
cp -R /tmp/hlive/hlivedocs/examples/todo ./my-app
```

## What you need

- A Mac with Xcode, opened once, and an iOS simulator runtime. Check with
  `xcrun simctl list devices available`. If `xcodebuild -version` fails, the
  user has to open Xcode, accept its license, and choose it with
  `sudo xcode-select -s /Applications/Xcode.app`. Ask them, don't do it.
- The `wails3` command, the same version as in `go.mod`:
  `go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0`.
  `wails3 doctor` says what's missing.

```shell
wails3 task ios:run
```

Run it in the `ios` folder. It starts a simulator if none is running, and
builds, installs, and opens the app. The first build can take minutes, so run
it in the background. **It deletes what the app had saved on that simulator.**

## Add a feature to an app that's there

1. The core package first, and a test for it. If it's saved, test that it's
   still there after opening the file again.
2. The page: a handler that asks for the change, and `refresh` (or a row's
   `show`) to show it.
3. The CSS, following the table below.
4. A UI test that uses it and takes a picture in light and in dark mode. Use
   `ui.Restart()` to check that it was saved.
5. Look at the pictures, then put the normal build back. Both are explained
   below.

## Keep the logic out of the page

Put what the app does in a package that knows nothing about HLive or phones,
and that calls you back when something changes:

```go
type List struct{ /* … */ }

func Open(path string) (*List, error)
func (l *List) Add(title string) error
func (l *List) Items(filter Filter) []Item
func (l *List) OnChange(f func()) (cancel func())
```

Then a page has two halves. **Event handlers only ask for a change. `refresh`
only shows what's there now.** It runs after every change, wherever that came
from:

```go
v.clear = l.C("button", "Clear", l.On("click", func(context.Context, l.Event) {
	v.try(list.ClearDone())
}))

root.SetMount(func(ctx context.Context) {
	cancel := list.OnChange(func() {
		l.Do(ctx, func(context.Context) { v.refresh() })
	})
	root.SetUnmount(func(context.Context) { cancel() })

	v.refresh()
})
```

Keep a component for each row, in a map by ID, and show them with
`v.shown.Set(l.G(rows...))` where `v.shown` is `l.Box(l.G())`. HLive then
sends only what changed, and a row keeps its focus.

If the user also wants the other platform, write that page from its own
skill, on top of the same package. **Don't restyle this page into the other
platform's app.** What's in the right place on one is in the wrong place on
the other.

## main.go

```go
//go:embed assets/*
var assets embed.FS

func main() {
	app, bridge := hlivewails.New(application.Options{Name: "To-Do"}, assets)

	// The app's own folder on the phone
	list, err := todo.Open(filepath.Join(application.Mobile.StoragePath(), "todo.json"))
	if err != nil {
		log.Fatal(err)
	}

	bridge.AddPage("/", func(context.Context) *l.Page { return Page(list) })

	// The same colors as the page's background
	light, dark := application.NewRGB(242, 242, 247), application.NewRGB(0, 0, 0)

	window := app.Window.NewWithOptions(application.WebviewWindowOptions{Title: "To-Do", URL: "/", BackgroundColour: light})

	// It's seen before the page is there, and behind the clock. Without one it's black.
	setBackground := func(*application.ApplicationEvent) {
		if app.Env.IsDarkMode() {
			window.SetBackgroundColour(dark)
		} else {
			window.SetBackgroundColour(light)
		}
	}

	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, setBackground)
	app.Event.OnApplicationEvent(events.Common.ThemeChanged, setBackground)

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

- `hlivewails` carries HLive's messages inside the app. **Don't use
  `l.NewPageServer` or `http.Handle`.** No network port is opened.
- There's one window, and it's the whole screen.
- The page is made again when the app is opened again. The phone can stop the
  app at any time without asking, so **save after every change**, not on exit.
- Files under `/assets/` come from the embedded `assets` folder. Don't load
  fonts, scripts, or styles from the internet: a phone is often offline.

## Making it look like iOS

The page needs this, or the notch and the home indicator are left as bars:

```go
l.T("meta", l.Attrs{"name": "viewport", "content": "width=device-width, initial-scale=1, viewport-fit=cover"})
```

The example's [`ios.css`](https://github.com/SamHennessy/hlive/blob/main/hlivedocs/examples/todo/ios/assets/ios.css)
has all of these. Copy from it.

| Convention | How |
|---|---|
| **System font, at the user's text size** | `font: -apple-system-body`, and `-headline`, `-subheadline`, `-footnote`, `-large-title`. Never set a size in pixels for text without one of these after it |
| **System colors, light and dark** | `color-scheme: light dark` and `light-dark(#f2f2f7, #000)`. Background `#f2f2f7`/`#000`, cells `#fff`/`#1c1c1e`, blue `#007aff`/`#0a84ff`, red `#ff3b30`/`#ff453a`, orange `#ff9500`/`#ff9f0a`, green `#34c759`/`#30d158`, separator `rgb(60 60 67 / 29%)`/`rgb(84 84 88 / 60%)` |
| **Safe areas** | Pad with `env(safe-area-inset-top)` and the others. The background goes under the bars, content doesn't |
| **Large title** that becomes a small one | A sticky `header` whose title and blur fade in with `animation-timeline: scroll()` |
| **Inset grouped list** | 16px margins, 10px corners, rows at least 44px high, a 0.5px separator that starts where the text does |
| **Swipe to delete** | The row is a horizontal scroller with two `scroll-snap` stops, the content and a red Delete button. No JavaScript |
| **More swipe buttons**, such as Flag | Put them in one wrapper that has the `scroll-snap-align: end`, with Delete outermost. The row has to be closed afterwards, see below |
| **A mark on a row**, such as a flag | At the right-hand end of the row, in its system color |
| **Icons** | Draw an SVG in the style of SF Symbols, use it as a CSS `mask`, and give the element a system color as its background. Add `role="img"` and an `aria-label` if it says something that the text doesn't |
| **Segmented control** for 2–5 views | Buttons with `aria-pressed`, in a rounded track |
| **Touch targets** of 44×44 | If it's drawn smaller, make it bigger with `::after { inset: -8px 0 }` |
| **Feedback** | `button:active { opacity: 0.4 }`. No hover, no ripple |
| **Not a web page** | `-webkit-user-select: none` except in fields, and `-webkit-tap-highlight-color: transparent` |

And how it should behave:

- Write titles and buttons In Title Case.
- Add and edit in place where you can, as Reminders does. For more than one
  field, use a sheet with Cancel at the top left and Done at the top right.
- Actions for the whole screen go in the top right or a bottom toolbar. **No
  floating button, no snackbar, no hamburger menu.** Those are Android's.
- What's added while a filter is on should match the filter, or it disappears.
- Don't ask "are you sure?" about a swipe. Do ask, with an action sheet, about
  something big that can't be undone.
- There's no back button on the phone. If a screen opens another, put a
  back chevron with the last screen's title at the top left.

### Closing a row that's been swiped

Delete takes the row away, but after any other swipe button it's still open, and
only the web view knows how far it's been swiped. So make a new row for that ID,
which is closed. This is the one exception to keeping a row's component:

```go
row := v.newRow(id)
// Without this it's given the old row's element, which is still open
row.el.Add(l.Attrs{l.AttrOwnElement: ""}, l.Class("closing"))
v.rows[id] = row
```

Do that before the change to the list. To have it slide, start where the open
row was, using the width of the buttons:

```css
.closing > * { animation: closing 0.3s ease-out; }
@keyframes closing { from { transform: translateX(-160px); } }
```

## The keyboard

The keyboard covers the page, and iOS slides the page up to keep the field in
sight. That needs two rules:

```css
/* Room to scroll while the keyboard is up. It covers the page, and doesn't make it smaller. */
body:has(input:focus) { min-height: 160dvh; }

header {
	position: sticky;
	/* How far iOS has slid the page. hlivewails sets it. */
	top: var(--hlivewails-top, 0px);
}
```

- iOS only brings up the keyboard for a field that the user has touched.
  `hlivekit.Focus()` from the server gives the focus, but may not bring up the
  keyboard. So **have a real field to touch**, like a "New Item" row, not a
  button that opens one.
- `enterkeyhint` changes the return key: `done`, `next`, `search`, `send`.
- Fields need a text size of 16px or more, or iOS zooms in on them.
  `-apple-system-body` is 17px.

## Look at the real screen, every time

**A change to how the app looks isn't done until you've looked at pictures of
it on the iPhone simulator, in light and in dark mode.** You can't judge it
from the HTML, and passing tests don't prove it. The example's tests passed
while the title was sliding under the clock.

1. Build and install the app with its controls on:

   ```shell
   wails3 task ios:run UITEST=true
   ```

2. Run the UI tests, which use the app and take pictures:

   ```shell
   UITEST_SNAPSHOTS=/tmp/shots go test -count=1 -tags uitest -run UI -v .
   ```

   All of them can take minutes, so run them in the background. While you're working on one thing, run only its
   test, with `-run TestUIAdd`. Warnings from `ld` about a newer macOS version
   are harmless.
3. **Open the PNG files and look at them**, all of those that the tests named.
   `run-steps/` has one for each step of the video, `run.mp4`. There can be a
   hundred, so use them to find out what happened when a test fails.
4. Go through the list below, fix what's wrong, and start again from 1.
5. When it's right, put the normal build back, without `UITEST`:

   ```shell
   wails3 task ios:run
   ```

Write the tests with `hlivewails/mobiletest`, in a file with
`//go:build uitest`. Copy `TestMain` and the helpers from the example's
[`ios/ui_test.go`](https://github.com/SamHennessy/hlive/blob/main/hlivedocs/examples/todo/ios/ui_test.go).

```go
func TestUIAdd(t *testing.T) {
	// Starts the app again with nothing saved
	uiMust(t, ui.Reset(), ui.SetDark(false))
	uiMust(t, ui.Tap(".new input"), ui.Type("Milk"), ui.Enter(), ui.WaitFor(`document.querySelectorAll("li").length === 2`))
	uiSnapshot(t, "added.png")

	uiMust(t, ui.SetDark(true))
	uiSnapshot(t, "added-dark.png")
	uiMust(t, ui.SetDark(false))
}
```

| Call | What it does |
|---|---|
| `ui.Tap(selector)` | Clicks the first element that matches, once it's there, scrolling to it if needed. Be exact, so that it still finds the right one when a row gets another button |
| `ui.Swipe(selector, across, down)` | Moves in CSS pixels, left and up are negative. To open a row, go the full width of its buttons, or it can snap shut |
| `ui.Type(text)`, `ui.Clear()`, `ui.Enter()` | For the field that has the focus |
| `ui.WaitFor(expr)` | Waits until a JavaScript expression is true. **Wait, don't sleep** |
| `ui.Eval(js, &result)` | Runs JavaScript, `return` a value to get it back |
| `ui.SetDark(true)` | Dark mode, for the whole phone, while the app is open. Call `ui.Restart()` after it to see the app start in dark mode as well, which can look different. Turn it off again at the end |
| `ui.Reset()`, `ui.Restart()` | Stops the app and starts it again. `Reset` deletes what it saved, `Restart` doesn't, so that's how to test saving |
| `ui.Snapshot("a.png")` | The whole screen, with the status bar and keyboard |
| `ui.Record("run.mp4")` | A video, and a picture of each step, until `Stop()` |

`UITEST=true` makes the app take orders from any program on the computer.
Never give that build to anyone, and don't leave it installed.

For a picture with the keyboard up, tap a field and wait until it has the focus.
The keyboard takes about a second to slide in, and there's no way to wait for
it here (`ui.WaitForKeyboard` is only for Android), so check that it's in the
picture. If it never is, touch the field with a tool that can really touch the
simulator, wait two seconds, and take one with
`xcrun simctl io booted screenshot keyboard.png`.

The simulator has no command for touches, so here `Tap` is a click made by
JavaScript, and `Swipe` scrolls what's under it. That tests what the app does,
not how it feels. If you have a tool that can really touch the simulator, try
adding an item, typing, and swiping with that too, and leave a moment
between words: text that's sent in one go right after a return can be lost by iOS.

For a quick look at layout only, `WAILS_SERVER_PORT=3210 go run -tags server .`
serves the app to a web browser on your computer. Make the window as narrow as
a phone. It isn't the phone's web view, has no status bar or keyboard, and
**doesn't replace the pictures**.

### What to look for

- Nothing under the clock, the Dynamic Island, or the home indicator, and no
  empty bars there either.
- The font is San Francisco. Anything in Times or Helvetica has the wrong CSS.
- With the keyboard up: the field is in sight, and the title isn't under the
  clock. After it has gone, everything is back where it was.
- Dark mode has no white boxes, no pale band behind the clock, and grey text can still be read.
- A long title, an empty list, and more rows than fit.
- The moment the app opens: no black or white flash.

The simulator leaves the Dynamic Island out of many pictures. That isn't
the app's fault.

If the pictures miss something that the user can see, ask them for a screenshot
or a screen recording instead of guessing.

## What isn't there

Menus, more than one window, and most of Wails' desktop dialogs do nothing on
iOS. `application.Mobile` has what phones add, such as haptics, sharing, and
the storage path.

Running on a real iPhone, or putting the app in the App Store, needs the user's
Apple developer account. Tell them, and point them to Wails' documentation.

## Checklist

- What the app does is in its own package, without HLive in it.
- Handlers ask for changes, `refresh` shows them, and `l.Do` is used for
  changes from outside a handler.
- It's saved after each change, under `application.Mobile.StoragePath()`.
- `viewport-fit=cover`, safe areas, `-apple-system-*` fonts, `light-dark()`.
- Rows and buttons are at least 44px to touch.
- **You have looked at pictures from the simulator, light and dark, with the
  keyboard up**, and told the user where they are.
- The normal build is back on the simulator, and dark mode is off.
