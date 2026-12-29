<!-- Generated from the hlivedocs pages by `make docs` in hlivedocs. Don't edit. -->

# Windows

Make an interactive Windows app, step by step.

You'll start with an empty folder, and end with a tip calculator that has its own window, menu, and icon. The app is made by [Wails](https://v3.wails.io/), and HLive works with it through a module called `hlivewails`.

> **Not yet checked.** This guide is the [macOS guide](macos-apps.md), changed to what Wails says is different on Windows. The app has been built for Windows on a Mac and on Linux, but it hasn't been run on Windows yet, so a step may be wrong. If one is, please [say so](https://github.com/SamHennessy/hlive/issues).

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

**On Mac or Linux:**

While you make the app, you'll run it on the computer that you have. The last step builds it for Windows.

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
}
```

`home` makes the page, and the window shows the page that's at its `URL`. The app quits when its window is closed.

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

The first build takes a minute or so. Then you'll see a window with the title Tips, and the words Hello from Go.

**On Windows:**

A console window opens with the app when it's run this way. A finished app doesn't have one.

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

The bill has a field, the tip has three buttons, and the tip and total change as you type.

- `l.C` makes a tag that can have event handlers, and `l.On` adds one. They're Go, and run on the computer.
- `l.Box` holds something that changes. After each handler, HLive updates the page with what's in it.
- `aria-pressed` tells screen readers which button is chosen, and the stylesheet too.

There's more about all of this in [Concepts](concepts.md).

## Step 4: Make It Look Like a Windows App

The page is right, so this only needs a stylesheet. Replace what's in `assets/app.css`:

```css
:root {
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
}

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
dd { margin: 0; color: var(--secondary); font-variant-numeric: tabular-nums; }
```

Run it again. It follows the system's light or dark mode.

**On Mac or Linux:**

The font and the accent colour come from the system that the app is on, so it won't look quite right until it's on Windows.

- `Segoe UI Variable` is the font of Windows 11, and `Segoe UI` is for Windows 10.
- `AccentColor` is the colour that the person has chosen in Settings.
- Text in an app's window can't usually be selected, and the pointer stays an arrow. `user-select` and `cursor` do that. Turn selecting back on for fields.

[Microsoft's design guidance](https://learn.microsoft.com/windows/apps/design/) says what belongs where in a Windows app.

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
}
```

On Windows a menu bar belongs to a window. In `main.go`, set the menu after `bridge.AddPage`, and have the window use it:

```go
app.Menu.SetApplicationMenu(newMenu(app))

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

- `CmdOrCtrl` is the Control key on Windows, and Command on a Mac.
- On a Mac, the menu bar is at the top of the screen, and its first menu always has the app's name. To keep File as a menu of its own there, start with `menu.AddRole(application.AppMenu)`. Wails leaves it out on other systems.

## Step 6: Make It an App

`go build` makes a program that you can run. For an app with an icon, get Wails' command:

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
  windows: ./build/windows/Taskfile.yml

vars:
  APP_NAME: tips
  BIN_DIR: bin
```

And make the app:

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

To replace the icon, change `build/windows/icon.ico`. Before you give the app to other people it should be signed, or Windows warns them about it. [Wails' documentation](https://v3.wails.io/) covers that.

## Opening Files and Other Dialogs

Dialogs are the system's own, and you make them with Wails. Add this to the File menu in `newMenu`, before Quit. `v.show` changes the page, and is in [App Concepts](app-concepts.md):

```go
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

## Testing

Your pages can be tested in a browser as they would be for a web app, and [App Concepts](app-concepts.md) says how to open your app in one. `hlivewails/wailstest`, which drives an app's real window, is for macOS only.

## What to Know Next

- [App Concepts](app-concepts.md) has what's the same on every platform: how long a page lasts, changing it from outside, and opening your app in a web browser to use its developer tools.
- There's a [code editor](https://github.com/SamHennessy/hlive/tree/main/hlivedocs/examples/editor) in this site's repository. It opens and saves files from native menus, and colours the code as you type. It was made on a Mac.
- If you use git, leave out what the builds make: `bin/` and `.task/`.
