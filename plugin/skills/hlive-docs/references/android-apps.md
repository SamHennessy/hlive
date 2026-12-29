<!-- Generated from the hlivedocs pages by `make docs` in hlivedocs. Don't edit. -->

# Android

Make an interactive Android app, step by step.

You'll start with an empty folder, and end with a tip calculator that runs on an Android phone. The app is made by [Wails](https://v3.wails.io/), and HLive works with it through a module called `hlivewails`.

> **Using a coding agent?** The [Claude Code plugin](claude-code-plugin.md) has a skill for this, `hlive-android`. It covers the platform's conventions, and has the agent check its work with pictures of the running app.

This has been checked in the Android Emulator on a Mac, and not yet on a real phone. The steps for Windows have been checked on a Mac too, but not yet on Windows.

## What You Need

- [Go](https://go.dev/dl/).
- [Android Studio](https://developer.android.com/studio). In its SDK Manager, under SDK Tools, add "NDK (Side by side)". In its Device Manager, make a phone with Android 16, or API 36.
- Wails' command, `wails3`, which builds the app:

```shell
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0
```

The build has to know where Android's tools and Java are. Android Studio comes with both:

**On Mac:**

```shell
export ANDROID_HOME="$HOME/Library/Android/sdk"
export JAVA_HOME="/Applications/Android Studio.app/Contents/jbr/Contents/Home"
```

**On Linux:**

Change the second line to the folder that you put Android Studio in. These two lines haven't been tried on Linux yet.

```shell
export ANDROID_HOME="$HOME/Android/Sdk"
export JAVA_HOME="$HOME/android-studio/jbr"
```

**On Windows:**

```shell
$env:ANDROID_HOME="$env:LOCALAPPDATA\Android\Sdk"
$env:JAVA_HOME="C:\Program Files\Android\Android Studio\jbr"
$env:Path+=";$env:ANDROID_HOME\platform-tools;$env:ANDROID_HOME\emulator"
$env:WAILS_EXP_USE_WAKE="1"
```

The last line turns on Wake, a new way for Wails to build apps. Its usual way can't build for Android on Windows yet. Wails says that Wake is experimental, so it may change.

Put those in your shell's profile, or run them again in each new terminal.

## Step 1: A Page

Make a new module, and a folder for the app's stylesheet:

**On Mac or Linux:**

```shell
mkdir -p tips/assets
cd tips
go mod init example.com/tips
```

**On Windows:**

```shell
mkdir tips/assets
cd tips
go mod init example.com/tips
```

Save this as `main.go`:

```go
package main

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

	app.Window.NewWithOptions(application.WebviewWindowOptions{Title: "Tips", URL: "/"})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

func home(context.Context) *l.Page {
	page := l.NewPage()
	page.DOM().HTML().Add(l.Attrs{"lang": "en"})
	page.DOM().Title().Add("Tips")
	page.DOM().Head().Add(
		l.T("meta", l.Attrs{"name": "viewport", "content": "width=device-width, initial-scale=1, viewport-fit=cover"}),
		l.T("link", l.Attrs{"rel": "stylesheet", "href": "/assets/app.css"}),
	)
	page.DOM().Body().Add("Hello from Go")

	return page
}
```

`home` makes the page, and the app's one window shows it. `viewport-fit=cover` lets it use the whole screen.

Save this as `assets/app.css`. It gives the page a background, and keeps it clear of the clock:

```css
:root { color-scheme: light dark; background: Canvas; }

body { padding-top: env(safe-area-inset-top); font: 1.25rem system-ui; }

input, button { font: inherit; }
```

Then get the modules that it uses:

```shell
go mod tidy
```

## Step 2: The Android Project

An Android app needs an icon, settings, and a little Java. Wails makes all of that:

**On Mac or Linux:**

```shell
wails3 generate build-assets -name tips -dir build -productname Tips -productidentifier com.example.tips
```

They're in a folder called `build`. It has files for other systems too, which you can ignore.

Wails expects a front end that's built with npm, and yours is made in Go. So replace everything in `build/Taskfile.yml` with these tasks, which do nothing:

```yaml
version: '3'

tasks:
  go:mod:tidy:
    internal: true

  build:frontend:
    internal: true
```

Save this as `Taskfile.yml`, next to `main.go`. It's what `wails3` reads to build your app:

```yaml
version: '3'

includes:
  common: ./build/Taskfile.yml
  android:
    taskfile: ./build/android/Taskfile.yml
    vars:
      APP_ID: com.example.tips

vars:
  APP_NAME: tips
  BIN_DIR: bin
```

The app's ID has to be different from every other app's. Start it with a domain name that you own, backwards. Android's own build file needs the same one. In `build/android/app/build.gradle`, change this line:

```groovy
applicationId = "com.example.tips"
```

The name that's shown under the icon is in `build/android/app/src/main/res/values/strings.xml`:

```xml
<string name="app_name">Tips</string>
```

**On Windows:**

Wake makes them each time that it builds, so there's only one file to write. Save this as `wails.yaml`, next to `main.go`:

```yaml
version: 3

project:
  name: tips
  product_name: Tips
  identifier: com.example.tips
  version: 1.0.0

frontend:
  disabled: true
```

The identifier has to be different from every other app's. Start it with a domain name that you own, backwards. Wails expects a front end that's built with npm, and yours is made in Go, so `disabled` leaves that out.

## Step 3: Run It

Start the phone that you made in Android Studio's Device Manager, and wait for its home screen. Then:

**On Mac or Linux:**

```shell
wails3 task android:run
```

**On Windows:**

```shell
wails3 run --target android/amd64
```

On a PC with an ARM processor, use `arm64` instead of `amd64`. It shows the app's log until you press Ctrl+C.

The first build takes a few minutes. Then you'll see:

The clock is there, but it's white on white. Step 5 has more about that.

**On Mac or Linux:**

Each run installs the app again, which deletes anything that it had saved.

**On Windows:**

The name under the icon is Wails App. To change it, copy the manifest that Wake made:

```shell
copy .wails\build\default\android-amd64\assets\android\app\src\main\AndroidManifest.xml .
```

In your copy, change this line:

```xml
android:label="Tips"
```

And add this to the end of `wails.yaml`:

```yaml
android:
  manifest: AndroidManifest.xml
```

## Step 4: Make It Interactive

Now for the calculator. Save this as `page.go`:

```go
package main

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

	l "github.com/SamHennessy/hlive"
)

func calculator() *l.Tag {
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

	input := l.C("input", l.Attrs{"inputmode": "decimal", "placeholder": "0.00", "autocomplete": "off"},
		l.On("input", func(_ context.Context, e l.Event) {
			// Some keyboards have a comma for the decimal point. What isn't a number counts as 0.
			bill, _ = strconv.ParseFloat(strings.ReplaceAll(e.Value, ",", "."), 64)
			update()
		}),
	)

	update()

	return l.T("main",
		l.T("h1", "Tips"),
		l.T("label", l.Class("field"), l.T("span", "Bill"), input),
		choices,
		l.T("dl",
			l.T("div", l.T("dt", "Tip"), l.T("dd", tip)),
			l.T("div", l.T("dt", "Total"), l.T("dd", total)),
		),
	)
}
```

In `main.go`, show it instead of the greeting:

```go
page.DOM().Body().Add(calculator())
```

Run it again, and type a bill. It's plain, but it works:

- `l.C` makes a tag that can have event handlers, and `l.On` adds one. They're Go, and run on the phone.
- `l.Box` holds something that changes. After each handler, HLive updates the page with what's in it.
- `aria-pressed` tells screen readers which button is chosen, and the stylesheet too.
- `inputmode` brings up the number keys.

There's more about all of this in [Concepts](concepts.md).

## Step 5: Make It Look Like an Android App

Android's design system is called [Material 3](https://m3.material.io/). The page is right, so this only needs a stylesheet. Replace what's in `assets/app.css`:

```css
:root {
	color-scheme: light dark;
	/* The same as the window, which is behind the clock */
	--surface: #ffffff;
	--on-surface: #1d1b20;
	--on-surface-variant: #49454f;
	--outline: #79747e;
	--primary: #6750a4;
	--secondary-container: #e8def8;
	--on-secondary-container: #4a4458;
	--surface-container: #f3edf7;
}

@media (prefers-color-scheme: dark) {
	:root {
		--surface: #121212;
		--on-surface: #e6e0e9;
		--on-surface-variant: #cac4d0;
		--outline: #938f99;
		--primary: #d0bcff;
		--secondary-container: #4a4458;
		--on-secondary-container: #e8def8;
		--surface-container: #211f26;
	}
}

* { box-sizing: border-box; }

body {
	margin: 0;
	padding: env(safe-area-inset-top) 16px env(safe-area-inset-bottom);
	background: var(--surface);
	color: var(--on-surface);
	font: 400 1rem/1.5 Roboto, sans-serif;
	-webkit-tap-highlight-color: transparent;
}

/* The top app bar */
h1 { margin: 0 0 16px; font-size: 1.375rem; font-weight: 400; line-height: 64px; }

/* An outlined text field, with its label on the outline */
.field { position: relative; display: block; margin-bottom: 24px; }

.field span {
	position: absolute;
	top: -8px;
	left: 12px;
	padding: 0 4px;
	background: var(--surface);
	color: var(--on-surface-variant);
	font-size: 0.75rem;
	line-height: 16px;
}

input {
	width: 100%;
	height: 56px;
	padding: 0 16px;
	border: 1px solid var(--outline);
	border-radius: 4px;
	outline: 0;
	background: none;
	color: inherit;
	font: inherit;
}

input:focus { border: 2px solid var(--primary); padding: 0 15px; }
.field:focus-within span { color: var(--primary); }

/* Segmented buttons */
.choices { display: flex; margin-bottom: 24px; }

button {
	flex: 1;
	height: 48px;
	border: 1px solid var(--outline);
	border-left-width: 0;
	background: none;
	color: inherit;
	font: 500 0.875rem Roboto, sans-serif;
}

button:first-child { border-left-width: 1px; border-radius: 24px 0 0 24px; }
button:last-child { border-radius: 0 24px 24px 0; }
button:active { background: var(--surface-container); }
button[aria-pressed="true"] { background: var(--secondary-container); color: var(--on-secondary-container); }

/* A card */
dl { margin: 0; padding: 8px 16px; background: var(--surface-container); border-radius: 12px; }
dl div { display: flex; align-items: center; justify-content: space-between; min-height: 48px; }
dd { margin: 0; }
```

**On Mac or Linux:**

To have a dark clock on a light page, open `build/android/app/src/main/res/values/themes.xml`, and replace the line for `android:windowBackground` with these:

```xml
<item name="android:windowBackground">?android:attr/colorBackground</item>
<item name="android:windowLightStatusBar">?attr/isLightTheme</item>
```

Android sometimes tells the page that nothing is covering it, and then the title is under the clock. In `build/android/app/src/main/res/layout/activity_main.xml`, add this line to the `FrameLayout`, so that the page starts below the clock:

```xml
android:fitsSystemWindows="true"
```

**On Windows:**

The clock stays white, and the title is sometimes under it. Wake makes the files that would fix those, and doesn't have a setting for them yet.

Run it one more time:

- `--surface`, `--primary`, and the rest are Material's own names for its colours.
- `env(safe-area-inset-top)` is how much of the page is under the clock. It's 0 when the page starts below it.
- The buttons are 48 pixels high, the smallest that Material recommends for something to touch.
- If someone changes to dark mode while the app is open, the clock stays dark until it's opened again. The [to-do example](https://github.com/SamHennessy/hlive/tree/main/hlivedocs/examples/todo) has the Java that fixes this, in `EdgeToEdge.java`.

## What to Know Next

[App Concepts](app-concepts.md) has what's the same on every platform, such as how long a page lasts. On a phone, there's also:

**On Windows:**

Some of these change the app's Java. That's for the build on a Mac or Linux, as Wake makes its own each time.

- **Saving things.** Put files in the folder that `application.Mobile.StoragePath()` gives you. Save after each change, as Android can stop an app that's in the background without telling it.
- **Going back.** People expect it to close what's on top of the page, like a sheet. Add `hlivewails.Back()` to the button that closes it, and going back clicks that button. On Android 16 this also needs `handleBack` from the to-do example's `MainActivity.java`.
- **The keyboard.** The line that you added to `activity_main.xml` makes the page shorter while the keyboard is up, so it doesn't cover your fields. With Wake it can cover a field that's low on the page, so put fields near the top.
- **Using git.** Leave out what the builds make: `bin/`, `.task/`, and in `build/android/`, `.gradle/`, `build/`, `gen/`, `overlay.json`, `app/build/`, and `app/src/main/jniLibs/`. With Wake, it's `bin/` and `.wails/`.
- **Testing.** `hlivewails/mobiletest` uses the app in the emulator from a Go test, and takes pictures and video. The to-do example has tests that use it.
