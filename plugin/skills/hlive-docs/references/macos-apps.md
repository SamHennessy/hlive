<!-- Generated from the hlivedocs pages by `make docs` in hlivedocs. Don't edit. -->

# macOS

Make an interactive Mac app, step by step.

You'll start with an empty folder, and end with a tip calculator that has its own window, menu, and icon. The app is made by [Wails](https://v3.wails.io/), and HLive works with it through a module called `hlivewails`.

> **Using a coding agent?** The [Claude Code plugin](claude-code-plugin.md) has a skill for this, `hlive-macos`. It covers the platform's conventions, and has the agent check its work with pictures of the running app.

## What You Need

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

**On Windows or Linux:**

While you make the app, you'll run it on the computer that you have. The last step builds it for macOS.

## Step 1: A Window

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
}
```

`home` makes the page, and the window shows the page that's at its `URL`. The `Mac` option quits the app when its window is closed. Leave it out if yours should stay open, as many Mac apps do.

Save this as `assets/app.css`:

```css
:root { color-scheme: light dark; background: Canvas; }

body { font: 1rem system-ui; }

input, button { font: inherit; }
```

Then get the modules that it uses:

```shell
go mod tidy
```

## Step 2: Run It

```shell
go run .
```

**On Windows:**

A console window opens with the app when it's run this way. A finished app doesn't have one.

The first build takes a minute or so. Then you'll see:

**On Windows or Linux:**

The pictures here are of a Mac. On your computer, the window has your own system's frame.

## Step 3: Make It Interactive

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

Run `go run .` again, and type a bill. It's plain, but it works:

- `l.C` makes a tag that can have event handlers, and `l.On` adds one. They're Go, and run on the computer.
- `l.Box` holds something that changes. After each handler, HLive updates the page with what's in it.
- `aria-pressed` tells screen readers which button is chosen, and the stylesheet too.

There's more about all of this in [Concepts](concepts.md).

## Step 4: Make It Look Like a Mac App

The page is right, so this only needs a stylesheet. Replace what's in `assets/app.css`:

```css
:root {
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
dd { margin: 0; color: var(--secondary); font-variant-numeric: tabular-nums; }
```

Run it again:

**On Windows or Linux:**

The font and the accent colour come from the system that the app is on, so it won't look quite right until it's on macOS.

- `-apple-system-body` is Apple's own font, at the size that Mac apps use. It's smaller than on a phone, and so are the rows, as a mouse is more exact than a finger.
- `AccentColor` is the colour that the person has chosen in System Settings.
- Text in an app's window can't usually be selected, and the pointer stays an arrow. `user-select` and `cursor` do that. Turn selecting back on for fields.

[Apple's Human Interface Guidelines](https://developer.apple.com/design/human-interface-guidelines) say what belongs where in a Mac app.

## Step 5: Add a Menu

People look in the menu bar for what an app can do, and for its keyboard shortcuts. Save this as `menu.go`:

```go
package main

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
}
```

Use it in `main.go`, after `bridge.AddPage`:

```go
app.Menu.SetApplicationMenu(newMenu(app))
```

**On Windows or Linux:**

A Mac has one menu bar, at the top of the screen. On your computer it belongs to a window, so have the window use it too:

```go
app.Window.NewWithOptions(application.WebviewWindowOptions{
	Title: "Tips", URL: "/", Width: 360, Height: 280,
	UseApplicationMenu: true,
})
```

A menu item's function isn't an HLive event handler, so HLive doesn't know to look for changes when it's done. `l.Do` makes the change on the page's behalf. In `page.go`, have `calculator` return a `*l.ComponentMountable`, which can do something once the window has connected:

```go
func calculator() *l.ComponentMountable {
```

Then replace its `return`, and everything after that, with:

```go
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
		choose := func(value int) {
			l.Do(ctx, func(context.Context) {
				percent = value
				update()
			})
		}
		choosePercent.Store(&choose)
	})

	return root
}
```

Run it, type a bill, and press ⌘3 on a Mac, or Ctrl+3 on Windows or Linux. The tip changes to 20%.

- Copy, paste, and undo don't work in your page's fields without `application.EditMenu`.
- `application.AppMenu` is the one with the app's name, which has Quit. It's only for a Mac, and Wails leaves it out on other systems.

## Step 6: Make It an App

`go build` makes a program that you can run. For an app with an icon, which people can put in their Applications folder, get Wails' command:

```shell
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0
```

It makes the icon and settings, in a folder called `build`:

```shell
wails3 generate build-assets -name tips -dir build -productname Tips -productidentifier com.example.tips
```

The identifier has to be different from every other app's. Start it with a domain name that you own, backwards. The folder has files for other systems too, which you can ignore.

Wails expects a front end that's built with npm, and yours is made in Go. So replace everything in `build/Taskfile.yml` with these tasks, which do nothing:

```yaml
version: '3'

tasks:
  go:mod:tidy:
    internal: true

  build:frontend:
    internal: true

  generate:icons:
    internal: true
```

Save this as `Taskfile.yml`, next to `main.go`:

```yaml
version: '3'

includes:
  common: ./build/Taskfile.yml
  darwin: ./build/darwin/Taskfile.yml

vars:
  APP_NAME: tips
  BIN_DIR: bin
```

And make the app:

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

To replace the icon, change `build/darwin/icons.icns`. Before you give the app to other people it has to be signed on a Mac, with an Apple developer account, or macOS warns them about it. [Wails' documentation](https://v3.wails.io/) covers that.

## Opening Files and Other Dialogs

Dialogs are the system's own, and you make them with Wails. This File menu goes in `newMenu`, before the Edit menu. `v.show` changes the page, and is in [App Concepts](app-concepts.md):

```go
file := menu.AddSubmenu("File")
file.Add("Open…").SetAccelerator("CmdOrCtrl+O").OnClick(func(*application.Context) {
	path, err := app.Dialog.OpenFile().CanChooseFiles(true).PromptForSingleSelection()
	if err != nil || path == "" {
		return
	}

	v.show(path)
})
```

- `app.Dialog` also has `SaveFile`, `Error`, and others. Use them rather than making a dialog out of HTML.
- `NewWithOptions` returns the window. Keep it to change the title with `SetTitle`, to the file's name for example.

## Testing the Real Window

Your pages can be tested in a browser as they would be for a web app. To test the app itself, `hlivewails/wailstest` drives its real window. It gives the window the same key and mouse events that the system does, runs JavaScript in the page, and saves pictures and video of it. Nothing is typed into your other apps, and it needs no permissions. It's for macOS only.

The app has to have the program's main thread, so it's run from `TestMain`. The tests open a window on your screen, so put them behind a build tag:

```go
//go:build uitest && darwin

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
		if err := ui.WaitFor(`typeof hlive !== "undefined" && hlive.ready`); err != nil {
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

	if err := ui.WaitFor(`document.querySelector("textarea").value === "hello"`); err != nil {
		t.Fatal(err)
	}

	if err := ui.Snapshot("typed.png"); err != nil {
		t.Error(err)
	}
}
```

```shell
go test -tags uitest -v .
```

- **Wait, don't sleep.** A key press returns before the app has answered. Use `WaitFor` with what the page should become.
- There's also `Key` for one key with modifiers, which works for menu shortcuts, `Click`, `Eval` to get a value from the page, `Title` for the window's title, and `Record` for a video of the run.
- The system's dialogs can't be driven. Put what a menu item does in a function, and call that from the test.

## What to Know Next

- [App Concepts](app-concepts.md) has what's the same on every platform: how long a page lasts, changing it from outside, and opening your app in a web browser to use its developer tools.
- There's a [code editor](https://github.com/SamHennessy/hlive/tree/main/hlivedocs/examples/editor) in this site's repository. It opens and saves files from native menus, colours the code as you type, and is tested in its real window.
- If you use git, leave out what the builds make: `bin/` and `.task/`.
