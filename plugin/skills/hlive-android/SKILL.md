---
name: hlive-android
description: >-
  Build an Android app with HLive that looks and behaves like an Android app,
  using the hlivewails module and Wails v3. Use when an HLive task mentions
  Android, an APK, Gradle, the Android Emulator, adb, Material Design, or
  Material 3, when adding an Android app to an HLive project, or when testing
  one with mobiletest. For iPhone and iPad use hlive-ios.
---

# HLive Android apps

An HLive page can be an Android app. It's the same Go as on the web (see the
**hlive-core** skill), shown in a WebView that fills the screen, with no
JavaScript to write. [Wails v3](https://v3.wails.io/) makes the app, through
the `hlivewails` module.

People can tell at once when an app doesn't belong on their phone. So the page
has to follow Material 3, and **you have to check that it does by looking at
pictures of it running**.

## Start from the example

Don't start from nothing: the build files are the hard part. Copy
[`hlivedocs/examples/todo`](https://github.com/SamHennessy/hlive/tree/main/hlivedocs/examples/todo)
from the HLive repository, delete `web/` and `ios/` if they're not wanted,
and follow "Start your own app from this one" in its README, which lists every
file that has the app's name or ID in it.

```shell
git clone --depth 1 https://github.com/SamHennessy/hlive /tmp/hlive
cp -R /tmp/hlive/hlivedocs/examples/todo ./my-app
```

Don't use the Android project from `wails3 init` instead. The example's has fixes that
Wails' doesn't: `EdgeToEdge.java`, and the parts of `MainActivity.java` marked
"Not from Wails". `android/build/README.md` says why each is there, and when it can go.
Without them the keyboard covers the page, the back button
closes the app, and the clock can't be seen in dark mode.

## What you need

- A JDK, 17 or 21. The example's build finds one in `JAVA_HOME`, the PATH,
  Homebrew, or Android Studio. If yours is somewhere else, set `JAVA_HOME`.
- The Android SDK, with `platform-tools`, `emulator`, `platforms;android-36`,
  `build-tools;36.0.0`, `ndk;29.0.14206865`, and a system image. It's looked for in
  `ANDROID_HOME`, then where Android Studio puts it. Installing it means
  accepting Google's terms and downloading several gigabytes, so **ask first**.
- An emulator that's running. `emulator -list-avds` lists them,
  `emulator -avd NAME` starts one, and `adb devices` shows when it's there.
- The `wails3` command, the same version as in `go.mod`:
  `go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0`.
  `wails3 doctor` says what's missing.

The example's README has the commands to install all of it.

```shell
wails3 task android:run
```

Run it in the `android` folder. It builds, installs, and opens the app. The
first build can take minutes, so run it in the background. **It deletes what the
app had saved on that emulator.**

If the app shows an empty page, read what it says in the log, with the
`APP_ID` from `android/Taskfile.yml`:
`adb logcat --pid=$(adb shell pidof com.example.my.app)`. If there's no `adb`
in the PATH, it's in `platform-tools` in the SDK, which is
`~/Library/Android/sdk` on a Mac.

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
}
```

- `hlivewails` carries HLive's messages inside the app. **Don't use
  `l.NewPageServer` or `http.Handle`.** No network port is opened.
- There's one window, and it's the whole screen.
- The page is made again when the app is opened again. The phone can stop the
  app at any time without asking, so **save after every change**, not on exit.
- Files under `/assets/` come from the embedded `assets` folder. Don't load
  fonts, scripts, or styles from the internet: a phone is often offline.

The color before the page is there is `surface` in
`build/android/app/src/main/res/values/colors.xml`, and in `values-night` for
dark mode. Keep them the same as the page's background.

## Making it look like Android

The example's [`android.css`](https://github.com/SamHennessy/hlive/blob/main/hlivedocs/examples/todo/android/assets/android.css)
has all of these. Copy from it.

| Convention | How |
|---|---|
| **Roboto** | `font-family: Roboto, system-ui, sans-serif`. It's on the phone. Body 16px/24px, titles 22px/28px, labels 14px/20px at weight 500 |
| **Material 3 color roles, light and dark** | Name the variables after the roles: `--surface`, `--on-surface`, `--primary`, `--primary-container`, `--outline`. `color-scheme: light dark` and `light-dark(#fef7ff, #141218)` |
| **System bars** | The app is drawn under them. `EdgeToEdge.java` sets `--inset-top`, `--inset-right`, `--inset-bottom`, and `--inset-left`. Pad with those, **not with `env(safe-area-inset-*)`**, which leaves the bars out on many phones |
| **Top app bar** | 64px plus `--inset-top`, title on the left, icon buttons on the right. It changes color when the page scrolls under it, with `animation-timeline: scroll()` |
| **Floating action button** for the main action | 56×56, 16px corners, 16px from the edges, with an `aria-label`. Leave room to scroll the last row out from under it |
| **Bottom sheet**, or a full-screen dialog | 28px top corners, a drag handle, and a scrim that closes it |
| **Outlined text field** | The label moves up into the outline. What's wrong is said in red under the field, not in a snackbar |
| **Snackbar with Undo** after a delete | Instead of "are you sure?". It goes away by itself, and moves the floating button up |
| **Filter chips** | A check mark and a filled background when it's on, `aria-pressed`. If they might not fit a phone 360px wide, let the row scroll sideways |
| **Something that's on or off for a row**, such as a favorite | An icon button at the end of the row, outlined when it's off, filled and in `--primary` when it's on. `aria-pressed`, and a label that says what it's for. A row with more than two icons is too busy: put the others in the sheet that opens when the row is touched |
| **Icons** | [Material Icons](https://fonts.google.com/icons), as an SVG path in the page. Copy the path, don't draw it from memory. For on and off, put both in the button and show one with CSS |
| **Touch targets** of 48×48 | Icons are 24px in a 48px button |
| **Feedback** | A state layer on `:active`: the text's color at 10% |
| **Not a web page** | `user-select: none` except in fields, and `-webkit-tap-highlight-color: transparent` |

And how it should behave:

- Write titles and buttons in sentence case.
- What's added while a filter is on should match the filter, or it disappears.
- **No large iOS title, no segmented pill, no chevrons on rows, no swipe that
  uncovers a button.** Those are an iPhone's.
- `hlivekit.Focus()` brings up the keyboard, so a sheet can open with its field
  ready. Take it off again when the field gets the focus, with
  `hlivekit.FocusRemove`.
- `enterkeyhint` changes the enter key: `done`, `next`, `search`, `send`.

## The back button

Going back closes the top thing: the keyboard, then a sheet or a dialog, then
the app. The phone does the first and last. For the rest, add
`hlivewails.Back()` to the button that closes it, and going back clicks it:

```go
l.C("button", hlivewails.Back(), l.On("click", closeSheet), "Cancel")
```

It applies while the button is on the page. With more than one, it's the last.

## Look at the real screen, every time

**A change to how the app looks isn't done until you've looked at pictures of
it on the Android emulator, in light and in dark mode.** You can't judge it
from the HTML, and passing tests don't prove it. The example's tests passed
while the keyboard was covering the whole sheet.

1. Build and install the app with its controls on:

   ```shell
   wails3 task android:run UITEST=true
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
   wails3 task android:run
   ```

**The keyboard can show what the user last copied on their computer**, because
the emulator shares the clipboard. Look for it above the keys before you share a
picture or the video, and if it's there, don't share them. Sharing is turned off
in the emulator's own settings, which is for the user to do.

Write the tests with `hlivewails/mobiletest`, in a file with
`//go:build uitest`. Copy `TestMain` and the helpers from the example's
[`android/ui_test.go`](https://github.com/SamHennessy/hlive/blob/main/hlivedocs/examples/todo/android/ui_test.go).

```go
func TestUIAdd(t *testing.T) {
	// Starts the app again with nothing saved
	uiMust(t, ui.Reset(), ui.SetDark(false))
	uiMust(t, ui.Tap(".fab"), ui.WaitForKeyboard(true), ui.Type("Milk"), ui.Enter(), ui.WaitFor(`document.querySelectorAll("li").length === 1`))
	uiSnapshot(t, "added.png")

	uiMust(t, ui.SetDark(true))
	uiSnapshot(t, "added-dark.png")
	uiMust(t, ui.SetDark(false))
}
```

| Call | What it does |
|---|---|
| `ui.Tap(selector)` | Touches the middle of the first element that matches, once it's there, scrolling to it if needed. Be exact: `[aria-label="Delete"]` still works when a row gets another button, `li .icon-button` might not |
| `ui.Swipe(selector, across, down)` | Moves in CSS pixels, left and up are negative |
| `ui.Type(text)`, `ui.Clear()`, `ui.Enter()` | For the field that has the focus |
| `ui.WaitForKeyboard(true)` | The keyboard has come up, or gone |
| `ui.Back()` | The back button |
| `ui.WaitFor(expr)` | Waits until a JavaScript expression is true. **Wait, don't sleep** |
| `ui.Eval(js, &result)` | Runs JavaScript, `return` a value to get it back |
| `ui.SetDark(true)` | Dark mode, for the whole phone, while the app is open. Call `ui.Restart()` after it to see the app start in dark mode as well, which can look different. Turn it off again at the end |
| `ui.Reset()`, `ui.Restart()` | Stops the app and starts it again. `Reset` deletes what it saved, `Restart` doesn't, so that's how to test saving |
| `ui.Snapshot("a.png")` | The whole screen, with the status bar and keyboard |
| `ui.Record("run.mp4")` | A video, and a picture of each step, until `Stop()`. Android ends the video after 3 minutes, but not the pictures |

`UITEST=true` makes the app take orders from any program on the computer.
Never give that build to anyone, and don't leave it installed.

These are real touches and key presses, so a tap on something that's covered
hits what's covering it, as it would for a person. If a `WaitFor` after a
`Tap` gives up, look at the last picture in `run-steps/` first.

For a quick look at layout only, `WAILS_SERVER_PORT=3210 go run -tags server .`
serves the app to a web browser on your computer. Make the window as narrow as
a phone. It isn't the phone's web view, has no status bar or keyboard, and
**doesn't replace the pictures**.

### What to look for

- Nothing under the clock, the camera, or the bar at the bottom.
- **With the keyboard up, the field and its buttons are above it.**
- The clock and battery can be seen, in light and in dark mode.
- The floating button doesn't stay on top of the last row, or the snackbar.
- Dark mode has no white boxes, and grey text can still be read. Look at the
  steps where the keyboard opens too, for a white flash behind it.
- A long title, an empty list, and more rows than fit.
- Back closes the sheet, not the app.

If the pictures miss something that the user can see, ask them for a screenshot
or a screen recording instead of guessing.

## What isn't there

Menus, more than one window, and most of Wails' desktop dialogs do nothing on
Android. `application.Mobile` has what phones add, such as haptics, sharing, and the
storage path. Each one can need a permission in `AndroidManifest.xml`. The
example only asks for the network ones.

Putting the app in the Play Store needs signing with the user's own key. Tell
them, and point them to Wails' documentation.

## Checklist

- What the app does is in its own package, without HLive in it.
- Handlers ask for changes, `refresh` shows them, and `l.Do` is used for
  changes from outside a handler.
- It's saved after each change, under `application.Mobile.StoragePath()`.
- The insets come from `--inset-*`, the font is Roboto, colors use `light-dark()`.
- Buttons are at least 48px to touch.
- Everything that opens on top of the page has `hlivewails.Back()` on its close button.
- **You have looked at pictures from the emulator, light and dark, with the
  keyboard up**, checked that they don't show the user's clipboard, and told
  the user where they are.
- The normal build is back on the emulator, and dark mode is off.
