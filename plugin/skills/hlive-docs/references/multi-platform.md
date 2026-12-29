<!-- Generated from the hlivedocs pages by `make docs` in hlivedocs. Don't edit. -->

# Multi Platform

Make one app for the web, macOS, Windows, Linux, iOS, and Android, step by step.

You'll start with an empty folder, and end with one project that makes a website and five apps. They share the page and what it does. Each has a small stylesheet of its own, so it looks at home where it's used.

The quick start guides make the same tip calculator for one platform at a time, and explain more of the code. The finished project is in [examples/tips](https://github.com/SamHennessy/hlive/tree/main/hlivedocs/examples/tips).

> **What's been checked.** Every version was built on a Mac. The website and the Mac app were used there, the Linux app in a container, and the phone apps in a simulator and an emulator. The Windows app hasn't been run yet, and neither have the steps for working on Windows. If one is wrong, please [say so](https://github.com/SamHennessy/hlive/issues).

## What You Need

Choose the computer that you're working on. The steps change to match, all the way down the page:

**On Mac:**

- [Go](https://go.dev/dl/).
- Xcode's command line tools, as Wails uses cgo and the web view that's part of macOS:

```shell
xcode-select --install
```

**On Windows:**

- Windows 10 or 11, and [Go](https://go.dev/dl/).
- The WebView2 runtime, which the window shows your page with. It's part of Windows 11, and Windows 10 gets it with its updates. If it's missing, [Microsoft has it](https://developer.microsoft.com/microsoft-edge/webview2/).

There's no C compiler to install, as Wails doesn't use cgo on Windows. The commands here are for PowerShell.

**On Linux:**

- [Go](https://go.dev/dl/).
- A C compiler, GTK, and WebKitGTK, as Wails uses cgo and the system's web view. On Debian or Ubuntu:

```shell
sudo apt install build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev
```

On Fedora:

```shell
sudo dnf install gcc pkg-config gtk4-devel webkitgtk6.0-devel
```

Once you have Wails' command, which is in the last step, `wails3 doctor` says what's missing.

Then get Wails' command, `wails3`, which builds the apps:

```shell
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0
```

The phones need more than that, which is in their own steps.

## Step 1: The Project

Make a new module, with a folder for the page, and one for the website:

**On Mac or Linux:**

```shell
mkdir -p tips/calculator/assets tips/web
cd tips
go mod init example.com/tips
```

**On Windows:**

```shell
mkdir tips/calculator/assets, tips/web
cd tips
go mod init example.com/tips
```

This is where everything will go:

```text
tips/
  calculator/   the page, and its stylesheets
  web/          the website
  main.go       the app, for all five systems
  menu.go       the app's menu, on a computer
  build/        icons and settings for each system
```

The page doesn't know what it's in. The website and the app are two small programs that show it.

## Step 2: The Page That They Share

Save this as `calculator/page.go`:

```go
// Package calculator is the page that every version of the app shows.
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
}
```

Each version gets two stylesheets: `app.css`, which they share, and one that's named after its platform.

Save this as `calculator/calculator.go`:

```go
package calculator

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
}
```

`ready` is for what's outside the page, like a menu. That isn't an HLive event handler, so HLive doesn't know to look for changes when it's done. `l.Do` makes the change on the page's behalf.

Save this as `calculator/assets/app.css`. It has the layout, and leaves the sizes and colours to the platform:

```css
:root { color-scheme: light dark; }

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
dd { margin: 0; font-variant-numeric: tabular-nums; }
```

## Step 3: The Website

Save this as `web/main.go`:

```go
package main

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
}
```

And this as `calculator/assets/web.css`:

```css
:root {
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
button:focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; }
```

`light-dark()` has the colour for light mode, then the one for dark mode. Browsers have had it since 2024.

Get the modules that it uses, and run it:

```shell
go mod tidy
go run ./web
```

Go to [http://localhost:3000](http://localhost:3000), and type a bill. Press Ctrl+C to stop it.

## Step 4: The App

The app is made by [Wails](https://v3.wails.io/), and HLive works with it through a module called `hlivewails`. One `main.go` is enough for every system:

```go
package main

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
}
```

Save this as `menu.go`. It uses the function that the page gives to `ready`:

```go
package main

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
}
```

`runtime.GOOS` is the system that the app was built for, so use it wherever they differ. The website doesn't have a menu. It has many visitors, and this menu is for the one person who's using the app.

Then add a stylesheet for each system. In `calculator/assets`, save this as `darwin.css`, which is Go's name for macOS:

```css
:root {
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
input { -webkit-user-select: text; }
```

This as `windows.css`:

```css
:root {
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
input { user-select: text; }
```

And this as `linux.css`:

```css
:root {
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
input { -webkit-user-select: text; user-select: text; }
```

Get the new modules, and run it. The first build takes a minute or so:

```shell
go mod tidy
go run .
```

**On Windows:**

A console window opens with the app when it's run this way. A finished app doesn't have one.

A window opens with the same calculator. Type a bill, and press ⌘3 on a Mac, or Ctrl+3 on Windows or Linux. The tip changes to 20%.

## Step 5: The Build Files

An app needs an icon, a name, and settings, and they're different on each system. Wails makes them all, in a folder called `build`:

```shell
wails3 generate build-assets -name tips -dir build -productname Tips -productidentifier com.example.tips
```

The identifier has to be different from every other app's. Start it with a domain name that you own, backwards.

Wails expects a front end that's built with npm, and yours is made in Go. So replace everything in `build/Taskfile.yml` with these tasks. The first two do nothing, and the last makes the icons for Linux:

```yaml
version: '3'

tasks:
  go:mod:tidy:
    internal: true

  build:frontend:
    internal: true

  generate:icons:
    internal: true
    dir: build
    cmds:
      - wails3 generate icons -input appicon.png -macfilename "" -windowsfilename "" -linuxoutputdir linux/icons -linuxsizes 16,32,48,64,128,256,512
```

Save this as `Taskfile.yml`, next to `main.go`. It's what `wails3` reads to build your apps:

```yaml
version: '3'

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
  BIN_DIR: bin
```

## Step 6: Build for macOS, Windows, and Linux

You can build all three on the computer that you have. The programs for macOS and Linux are both called `bin/tips`, so copy one somewhere else before you build the other.

### macOS

**On Mac:**

```shell
wails3 task darwin:package
open bin/tips.app
```

**On Windows or Linux:**

This is for a Mac with Apple silicon. For one with an Intel processor, use `amd64` instead of `arm64`:

**On Windows:**

Run this one in Git Bash, which comes with [Git for Windows](https://git-scm.com/download/win), as the build uses commands that PowerShell doesn't have. It hasn't been tried on Windows yet.

```shell
wails3 task darwin:package ARCH=arm64 EXTRA_TAGS=purego
```

`purego` builds the app without Apple's C compiler, so it works from any system. Wails says that it's experimental, so try the app well before you give it to people.

Copy `bin/tips.app` to a Mac to run it.

**On Windows:**

Windows doesn't mark files as programs, so do that once it's on the Mac:

```shell
chmod +x tips.app/Contents/MacOS/tips
```

### Windows

**On Windows:**

```shell
wails3 task windows:build
bin\tips.exe
```

`bin\tips.exe` is the whole app, with its icon, and can be copied to another PC. For an installer, get [NSIS](https://nsis.sourceforge.io/), and run `wails3 task windows:package`.

**On Mac or Linux:**

This is for most PCs. For one with an ARM processor, use `arm64` instead of `amd64`:

```shell
wails3 task windows:build ARCH=amd64
```

`bin/tips.exe` is the whole app, with its icon. Copy it to a PC to run it.

### Linux

**On Linux:**

```shell
wails3 task linux:build
./bin/tips
```

That's a program, and a `.desktop` file that gives it a name and an icon in the desktop's menus. To give it to other people, make a package. This makes one for Debian and Ubuntu, in `bin`:

```shell
wails3 task linux:create:deb
```

The package is for a PC's processor unless it's told otherwise. On an ARM computer, put `GOARCH=arm64` before the command.

There's also `linux:create:rpm` and `linux:create:appimage`, and `linux:package` makes all of them. An AppImage needs the `file` command.

**On Mac or Windows:**

This is for most computers. For one with an ARM processor, use `arm64` instead of `amd64`:

**On Windows:**

Run this one in Git Bash, which comes with [Git for Windows](https://git-scm.com/download/win), as the build uses commands that PowerShell doesn't have. It hasn't been tried on Windows yet.

```shell
wails3 task linux:build ARCH=amd64 EXTRA_TAGS=purego
```

`purego` builds the app without a Linux C compiler, so it works from any system. Wails says that it's experimental, so try the app well before you give it to people.

Copy `bin/tips` to a computer with Linux to run it. It needs GTK 4 and WebKitGTK 6 there.

**On Windows:**

Windows doesn't mark files as programs, so do that once it's on Linux:

```shell
chmod +x tips
```

**On Mac:**

To give it to other people, make a package. This makes one for Debian and Ubuntu, which also installs what the app needs:

```shell
wails3 task linux:create:deb ARCH=amd64 EXTRA_TAGS=purego
```

## Step 7: The iPhone App

Save this as `calculator/assets/ios.css`:

```css
:root {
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

h1 { font: -apple-system-large-title; font-weight: 700; }
```

**On Mac:**

Get [Xcode](https://apps.apple.com/app/xcode/id497799835), and open it once to accept its licence. Choose iOS when it asks which platforms to install. Then start an iPhone simulator. In Xcode's menu, under Open Developer Tool, it's called Simulator, or Device Hub from Xcode 27. When you see its home screen:

```shell
wails3 task ios:run
```

The first build takes a few minutes, and the screen can stay blank for a few seconds after that.

**On Windows or Linux:**

Apple's tools for this only run on a Mac, so build the iPhone app when you have one to use. The project is ready for it, and the other versions don't need this step.

The colours need iOS 17.5 or later. The [iOS guide](ios-apps.md) has more about saving things, the keyboard, and testing.

## Step 8: The Android App

Save this as `calculator/assets/android.css`:

```css
:root {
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
button { font-weight: 500; }
```

Get [Android Studio](https://developer.android.com/studio). In its SDK Manager, under SDK Tools, add "NDK (Side by side)". In its Device Manager, make a phone with Android 16, or API 36. Then say where Android's tools and Java are:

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

Next, the app's own settings:

**On Mac or Linux:**

In `build/android/app/build.gradle`, change the app's ID. It's the same as in `Taskfile.yml`:

```groovy
applicationId = "com.example.tips"
```

The other files are in `build/android/app/src/main/res`. In `values/strings.xml`, change the name that's under the icon:

```xml
<string name="app_name">Tips</string>
```

In `values/themes.xml`, replace the line for `android:windowBackground`, so that the clock can be seen in light and dark mode:

```xml
<item name="android:windowBackground">?android:attr/colorBackground</item>
<item name="android:windowLightStatusBar">?attr/isLightTheme</item>
```

And in `layout/activity_main.xml`, add this line to the `FrameLayout`, to keep the page clear of the clock and the keyboard:

```xml
android:fitsSystemWindows="true"
```

**On Windows:**

Save this as `wails.yaml`, next to `main.go`. Only Wake reads it, and it doesn't use the `build` folder:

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

Wake can't change everything yet. The clock is white, the title is sometimes under it, and the name under the icon is Wails App. The [Android guide](android-apps.md) says how to change the name.

Start the phone from the Device Manager. When you see its home screen:

**On Mac or Linux:**

```shell
wails3 task android:run
```

**On Windows:**

```shell
wails3 run --target android/amd64
```

On a PC with an ARM processor, use `arm64` instead of `amd64`. It shows the app's log until you press Ctrl+C.

The first build takes a few minutes.

## Step 9: Put the Website Online

This builds it for a server with Linux. If the server has an ARM processor, use `arm64` instead of `amd64`:

**On Mac or Linux:**

```shell
GOOS=linux GOARCH=amd64 go build -o tips-server ./web
```

**On Windows:**

In PowerShell:

```shell
$env:GOOS="linux"; $env:GOARCH="amd64"
go build -o tips-server ./web
Remove-Item Env:GOOS, Env:GOARCH
```

The result is one file with everything in it. Copy it to your server and run it. The [web guide](tutorial.md) says how to add HTTPS.

## What to Know Next

- **Adding to the page.** A change in `calculator` is in every version the next time that you build it. Try it with `go run ./web` first, as that's the quickest.
- **When a stylesheet isn't enough.** A phone app may need another layout, and not only other colours. The [to-do example](https://github.com/SamHennessy/hlive/tree/main/hlivedocs/examples/todo) has a page for each platform, and shares only what the list does.
- **The icon.** Change `build/appicon.png` for Linux, `build/darwin/icons.icns` for macOS, `build/windows/icon.ico` for Windows, and the `mipmap` folders in `build/android/app/src/main/res` for Android.
- **Using git.** Leave out what the builds make. The example's [.gitignore](https://github.com/SamHennessy/hlive/tree/main/hlivedocs/examples/tips/.gitignore) has the list.
- [App Concepts](app-concepts.md) has what's the same in every app, such as how long a page lasts.
