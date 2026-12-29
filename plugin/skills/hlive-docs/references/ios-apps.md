<!-- Generated from the hlivedocs pages by `make docs` in hlivedocs. Don't edit. -->

# iOS

Make an interactive iPhone app, step by step.

You'll start with an empty folder, and end with a tip calculator that runs on an iPhone. The app is made by [Wails](https://v3.wails.io/), and HLive works with it through a module called `hlivewails`.

> **Using a coding agent?** The [Claude Code plugin](claude-code-plugin.md) has a skill for this, `hlive-ios`. It covers the platform's conventions, and has the agent check its work with pictures of the running app.

This has been checked in the iOS Simulator, and not yet on a real iPhone.

## What You Need

- A Mac, with [Go](https://go.dev/dl/).
- [Xcode](https://apps.apple.com/app/xcode/id497799835). Open it once to accept its licence, and choose iOS when it asks which platforms to install.
- Wails' command, `wails3`, which builds the app:

```shell
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0
```

## Step 1: A Page

Make a new module, and a folder for the app's stylesheet:

```shell
mkdir -p tips/assets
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

## Step 2: The iOS Project

An iPhone app needs an icon, settings, and a little code from Apple's side. Wails makes all of that, in a folder called `build`:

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
```

And save this as `Taskfile.yml`, next to `main.go`. It's what `wails3` reads to build your app:

```yaml
version: '3'

includes:
  common: ./build/Taskfile.yml
  ios: ./build/ios/Taskfile.yml

vars:
  APP_NAME: tips
  BIN_DIR: bin
```

## Step 3: Run It

Start an iPhone simulator first. In Xcode's menu, under Open Developer Tool, it's called Simulator, or Device Hub from Xcode 27. Choose an iPhone there, and wait for its home screen. Then:

```shell
wails3 task ios:run
```

The first build takes a few minutes. The screen can stay blank for a few seconds after that, then you'll see:

Each run installs the app again, which deletes anything that it had saved.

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

Run `wails3 task ios:run` again, and type a bill. It's plain, but it works:

- `l.C` makes a tag that can have event handlers, and `l.On` adds one. They're Go, and run on the phone.
- `l.Box` holds something that changes. After each handler, HLive updates the page with what's in it.
- `aria-pressed` tells screen readers which button is chosen, and the stylesheet too.
- `inputmode` brings up the number keys.

There's more about all of this in [Concepts](concepts.md).

## Step 5: Make It Look Like an iPhone App

The page is right, so this only needs a stylesheet. Replace what's in `assets/app.css`:

```css
:root {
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
dd { margin: 0; color: var(--secondary); font-variant-numeric: tabular-nums; }
```

Run it one more time:

- `-apple-system-body` and the others like it are Apple's own font, at the size that the person has chosen in Settings.
- `env(safe-area-inset-top)` is how much of the page is under the clock.
- Rows are 44 pixels high, the smallest that Apple recommends for something to touch.

[Apple's Human Interface Guidelines](https://developer.apple.com/design/human-interface-guidelines) say what belongs where in an iPhone app.

## What to Know Next

[App Concepts](app-concepts.md) has what's the same on every platform, such as how long a page lasts. On a phone, there's also:

- **Saving things.** Put files in the folder that `application.Mobile.StoragePath()` gives you. Save after each change, as iOS can stop an app that's in the background without telling it.
- **The keyboard covers the page.** When a field is low on the screen, iOS slides the whole page up to show it. A bar that stays at the top slides away too, unless it has `top: var(--hlivewails-top, 0px)`.
- **Fields that won't take text.** If you turn off text selection with `-webkit-user-select: none`, turn it back on for `input`. Otherwise iOS doesn't let people type in them.
- **Using git.** Leave out what the builds make: `bin/`, `.task/`, and `build/ios/xcode/`.
- **Testing.** `hlivewails/mobiletest` uses the app in the simulator from a Go test, and takes pictures and video. The [to-do example](https://github.com/SamHennessy/hlive/tree/main/hlivedocs/examples/todo) has tests that use it, in a bigger app.
