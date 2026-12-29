<!-- Generated from the hlivedocs pages by `make docs` in hlivedocs. Don't edit. -->

# Web

Make an interactive website, step by step.

You'll start with an empty folder, and end with a tip calculator that works on computers and phones, and that you can put online. It's all Go, apart from the stylesheet.

> **Using a coding agent?** The [Claude Code plugin](claude-code-plugin.md) teaches it how to use HLive. Its `/hlive-new-project` command makes a new website that's ready to run.

## What You Need

[Go](https://go.dev/dl/), and a web browser. There's no Node.js or npm to install.

HLive is a Go module, and step 1 gets it for you. To add it to a project that you already have, run this in the project's folder:

```shell
go get github.com/SamHennessy/hlive@latest
```

## Step 1: A Page

Make a new module, and a folder for the website's stylesheet:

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
	"embed"
	"log"
	"net/http"

	l "github.com/SamHennessy/hlive"
	. "github.com/SamHennessy/hlive/hhtml"
)

//go:embed assets/*
var assets embed.FS

func main() {
	http.Handle("/", l.NewPageServer(home))
	http.Handle("/assets/", http.FileServerFS(assets))

	log.Println("Listening on http://localhost:3000")

	if err := http.ListenAndServe(":3000", nil); err != nil {
		log.Fatal(err)
	}
}

func home() *l.Page {
	page := l.NewPage()
	page.DOM().HTML().Add(Lang("en"))
	page.DOM().Title().Add("Tips")
	page.DOM().Head().Add(
		Meta(Name("viewport"), Content("width=device-width, initial-scale=1")),
		Link(Rel("stylesheet"), Href("/assets/app.css")),
	)
	page.DOM().Body().Add("Hello from Go")

	return page
}
```

- `home` makes the page. It's called each time that someone opens it, so every visitor has a page of their own.
- `l.NewPageServer` turns it into a normal `http.Handler`, so it works with Go's own router, or any other. For more pages, add more handlers.
- `l` is a short name for the `hlive` package. It's optional, but all of our examples use it.
- `hhtml` has a function for every HTML tag and attribute, so your editor can complete them. The dot in front of the import lets you write `Link` and not `hhtml.Link`.

Save this as `assets/app.css`:

```css
:root { color-scheme: light dark; }

body { font: 1.25rem system-ui; }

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

Go to [http://localhost:3000](http://localhost:3000) in your browser, and you'll see:

Press Ctrl+C to stop it. You'll need to do that, and run it again, after each change.

## Step 3: Make It Interactive

Let's work out a tip while the bill is being typed. Save this as `page.go`:

```go
package main

import (
	"context"
	"fmt"
	"strconv"

	l "github.com/SamHennessy/hlive"
	. "github.com/SamHennessy/hlive/hhtml"
)

func calculator() l.Adder {
	tip := l.Box("0.00")

	input := Input(Name("bill"), Inputmode("decimal"), Placeholder("0.00"),
		l.On("input", func(_ context.Context, e l.Event) {
			// What isn't a number counts as 0
			bill, _ := strconv.ParseFloat(e.Value, 64)
			tip.Set(fmt.Sprintf("%.2f", bill*0.15))
		}),
	)

	return Main(
		H1("Tips"),
		Label("Bill ", input),
		P("Tip: ", tip),
	)
}
```

In `main.go`, show it instead of the greeting:

```go
page.DOM().Body().Add(calculator())
```

Run it again, and type a bill. The tip changes with each key that you press:

- `l.On` calls your function when something happens in the browser. Here that's the `input` event, and `e.Value` is what's in the field. The function is Go, and runs on your server.
- A tag that has an `l.On` is called a component. Add it when you make the tag, as we did here, because that's how `Input` knows to make a component and not a plain tag.
- `l.Box` holds something that changes. We put `tip` itself on the page, and not the text that's in it, so HLive can look at it again after each event, and send the browser what's different.

You didn't write any JavaScript for this. [How It Works](how-it-works.md) explains what HLive does for you.

## Step 4: Choose the Tip

Next, buttons for the size of the tip, and a total. Replace everything in `page.go`:

```go
package main

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

	l "github.com/SamHennessy/hlive"
	. "github.com/SamHennessy/hlive/hhtml"
)

func calculator() l.Adder {
	var (
		bill    float64
		percent = 15

		tip     = l.Box("0.00")
		total   = l.Box("0.00")
		choices = Div(Class("choices"), l.Attrs{"role": "group", "aria-label": "Tip"})
		buttons = map[int]l.Adder{}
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
		buttons[value] = Button(fmt.Sprintf("%d%%", value),
			l.On("click", func(context.Context, l.Event) {
				percent = value
				update()
			}),
		)
		choices.Add(buttons[value])
	}

	input := Input(Name("bill"), Inputmode("decimal"), Placeholder("0.00"),
		l.On("input", func(_ context.Context, e l.Event) {
			// Some keyboards have a comma for the decimal point. What isn't a number counts as 0.
			bill, _ = strconv.ParseFloat(strings.ReplaceAll(e.Value, ",", "."), 64)
			update()
		}),
	)

	update()

	return Main(
		H1("Tips"),
		Label(Class("field"), Span("Bill"), input),
		choices,
		Dl(
			Div(Dt("Tip"), Dd(tip)),
			Div(Dt("Total"), Dd(total)),
		),
	)
}
```

Run it again, and try the buttons. It's plain, but it works:

- `bill` and `percent` are normal variables, as only the event handlers use them. A visitor's handlers run one at a time, so they don't need a lock.
- You can change a tag after it's on the page. Here, `Add` replaces the attribute that a button already has.
- `aria-pressed` tells screen readers which button is chosen, and the stylesheet too. `l.Attrs` is for attributes that `hhtml` doesn't have.

There's more about all of this in [Concepts](concepts.md).

## Step 5: Make It Look Good

The page is right, so this only needs a stylesheet. Replace what's in `assets/app.css`:

```css
:root {
	color-scheme: light dark;
	--page: #f1f5f9;
	--card: #ffffff;
	--border: #cbd5e1;
	--quiet: #475569;
	--accent: #1d4ed8;
	--on-accent: #ffffff;
}

@media (prefers-color-scheme: dark) {
	:root {
		--page: #0f172a;
		--card: #1e293b;
		--border: #475569;
		--quiet: #cbd5e1;
		--accent: #93c5fd;
		--on-accent: #0f172a;
	}
}

* { box-sizing: border-box; }

body { margin: 0; padding: 1rem; background: var(--page); font: 1rem/1.5 system-ui; }

/* A card that's in the middle, and never wider than the screen */
main {
	max-width: 24rem;
	margin: 0 auto;
	padding: 1.5rem;
	background: var(--card);
	border: 1px solid var(--border);
	border-radius: 1rem;
}

h1 { margin: 0 0 1rem; font-size: 1.5rem; line-height: 1.2; }

.field { display: grid; gap: 0.25rem; margin-bottom: 1rem; }

input, button {
	min-height: 2.75rem;
	border: 1px solid var(--border);
	border-radius: 0.5rem;
	background: none;
	color: inherit;
	font: inherit;
}

input { width: 100%; padding: 0 0.75rem; }

.choices { display: grid; grid-template-columns: repeat(3, 1fr); gap: 0.5rem; }

button { cursor: pointer; }
button:hover { border-color: var(--accent); }
button[aria-pressed="true"] { background: var(--accent); border-color: var(--accent); color: var(--on-accent); }

:focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; }

dl { margin: 1rem 0 0; }
dl div { display: flex; justify-content: space-between; padding: 0.5rem 0; }
dl div + div { border-top: 1px solid var(--border); font-weight: 600; }
dt { color: var(--quiet); }
dd { margin: 0; font-variant-numeric: tabular-nums; }
```

Run it again:

On a phone, the card fills the width of the screen:

- Phones only show the page at the right size because of the `viewport` tag that's in `main.go`.
- `prefers-color-scheme` follows the visitor's own setting for dark mode.
- It's normal CSS, so you can use a CSS framework if you'd rather.

## Step 6: Put It Online

Build it for your server. This is for Linux. If the server has an ARM processor, use `arm64` instead of `amd64`:

**On Mac or Linux:**

```shell
GOOS=linux GOARCH=amd64 go build -o tips-server .
```

**On Windows:**

In PowerShell:

```shell
$env:GOOS="linux"; $env:GOARCH="amd64"
go build -o tips-server .
Remove-Item Env:GOOS, Env:GOARCH
```

The result is one file with everything in it, even the stylesheet, because of the `go:embed` line in `main.go`. Copy it to your server and run it. There's nothing else to install.

Visitors should use HTTPS, and a proxy in front of your website can do that. [Caddy](https://caddyserver.com/) gets the certificate for you, and this is all that goes in its `Caddyfile`:

```text
tips.example.com {
	reverse_proxy localhost:3000
}
```

- HLive uses a WebSocket, so other proxies may need some settings. See [If You Use a Proxy](security.md).
- When you put a new version online, the pages that people have open reload by themselves. What they typed is put back in fields that have a `name`, but what's only in your variables is lost. [Reconnecting](concepts.md) has more about that.

## Testing It in a Real Browser

`hlivetest` opens your page in a browser that you can't see, and uses it like a visitor would. Save this as `page_test.go`:

```go
package main

import (
	"testing"

	"github.com/SamHennessy/hlive/hlivetest"
)

func TestTip(t *testing.T) {
	server := hlivetest.NewServer(home)
	defer server.HTTPServer.Close()

	browser := hlivetest.NewBrowserPage()
	if _, err := browser.Goto(server.HTTPServer.URL); err != nil {
		t.Fatal(err)
	}

	if err := browser.Locator("input").Fill("80.50"); err != nil {
		t.Fatal(err)
	}

	// 20%
	hlivetest.ClickAndWait(t, browser, "button:nth-child(3)")

	hlivetest.Diff(t, "16.10", hlivetest.TextContent(t, browser, "dd"))
}
```

It uses [Playwright](https://playwright.dev/), which needs its own browsers. You only have to get them once:

```shell
go mod tidy
go run github.com/playwright-community/playwright-go/cmd/playwright install --with-deps
```

Then run the test:

```shell
go test .
```

`ClickAndWait` waits until your handler has run and the page has been updated, so there's no need to sleep.

## What to Know Next

- [Examples](examples.md) are small pages that you can try, with their code. They have lists, file uploads, updates that every visitor sees, and more.
- [HLiveKit](hlivekit.md) has ready-made parts for what many websites need.
- [Security](security.md) is worth reading before your website has logins, or anything private.
- The same calculator can be a [Mac app](macos-apps.md), an [iPhone app](ios-apps.md), or an [Android app](android-apps.md).
