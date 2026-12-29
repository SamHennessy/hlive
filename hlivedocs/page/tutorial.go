package page

import l "github.com/SamHennessy/hlive"

func Tutorial(c *computerChoice) *l.Page {
	page := l.NewPage()

	guidePage(c, page, "HLive - Web", "Web", "/tutorial",
		l.T("div", l.Class("page-header"),
			l.T("h1", l.Class("page-title"), "Web"),
			l.T("p", l.Class("page-subtitle"), "Make an interactive website, step by step."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "overview"},
			l.T("p",
				"You'll start with an empty folder, and end with a tip calculator that works on computers and phones, and that you can put online. "+
					"It's all Go, apart from the stylesheet.",
			),
			l.T("div", l.Class("note-box"),
				l.T("p",
					l.T("strong", "Using a coding agent? "), "The ", l.T("a", l.Attrs{"href": "/claude-code-plugin"}, "Claude Code plugin"),
					" teaches it how to use HLive. Its ", inlineCode("/hlive-new-project"), " command makes a new website that's ready to run.",
				),
			),
			windowPictures(picture{"web-app.png", "The finished tip calculator in a browser, with a bill of 80.50, a tip of 12.08, and a total of 92.58"}),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "install"},
			l.T("h2", "What You Need"),
			l.T("p", externalLink("https://go.dev/dl/", "Go"), ", and a web browser. There's no Node.js or npm to install."),
			l.T("p", "HLive is a Go module, and step 1 gets it for you. To add it to a project that you already have, run this in the project's folder:"),
			highlightBlock("shell", "go get github.com/SamHennessy/hlive@latest"),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "first-page"},
			l.T("h2", "Step 1: A Page"),
			l.T("p", "Make a new module, and a folder for the website's stylesheet:"),
			moduleStep(c),
			l.T("p", "Save this as ", inlineCode("main.go"), ":"),
			highlightBlock("go", tutorialMain),
			l.T("ul",
				l.T("li",
					inlineCode("home"), " makes the page. It's called each time that someone opens it, so every visitor has a page of their own.",
				),
				l.T("li",
					inlineCode("l.NewPageServer"), " turns it into a normal ", inlineCode("http.Handler"), ", so it works with Go's own router, or any other. "+
						"For more pages, add more handlers.",
				),
				l.T("li", inlineCode("l"), " is a short name for the ", inlineCode("hlive"), " package. It's optional, but all of our examples use it."),
				l.T("li",
					inlineCode("hhtml"), " has a function for every HTML tag and attribute, so your editor can complete them. The dot in front of the import "+
						"lets you write ", inlineCode("Link"), " and not ", inlineCode("hhtml.Link"), ".",
				),
			),
			l.T("p", "Save this as ", inlineCode("assets/app.css"), ":"),
			highlightBlock("css", `:root { color-scheme: light dark; }

body { font: 1.25rem system-ui; }

input, button { font: inherit; }`),
			l.T("p", "Then get the modules that it uses:"),
			highlightBlock("shell", "go mod tidy"),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "run"},
			l.T("h2", "Step 2: Run It"),
			highlightBlock("shell", "go run ."),
			l.T("p", "Go to ", externalLink("http://localhost:3000", "http://localhost:3000"), " in your browser, and you'll see:"),
			windowPictures(picture{"web-hello.png", "A web page with the words Hello from Go"}),
			l.T("p", "Press Ctrl+C to stop it. You'll need to do that, and run it again, after each change."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "interactive"},
			l.T("h2", "Step 3: Make It Interactive"),
			l.T("p", "Let's work out a tip while the bill is being typed. Save this as ", inlineCode("page.go"), ":"),
			highlightBlock("go", tutorialFirstCalculator),
			l.T("p", "In ", inlineCode("main.go"), ", show it instead of the greeting:"),
			highlightBlock("go", "page.DOM().Body().Add(calculator())"),
			l.T("p", "Run it again, and type a bill. The tip changes with each key that you press:"),
			windowPictures(picture{"web-first.png", "A web page with a bill of 80 typed into a field, and a tip of 12.00 below it"}),
			l.T("ul",
				l.T("li",
					inlineCode("l.On"), " calls your function when something happens in the browser. Here that's the ", inlineCode("input"), " event, and ",
					inlineCode("e.Value"), " is what's in the field. The function is Go, and runs on your server.",
				),
				l.T("li",
					"A tag that has an ", inlineCode("l.On"), " is called a component. Add it when you make the tag, as we did here, because that's how ",
					inlineCode("Input"), " knows to make a component and not a plain tag.",
				),
				l.T("li",
					inlineCode("l.Box"), " holds something that changes. We put ", inlineCode("tip"), " itself on the page, and not the text that's in it, so "+
						"HLive can look at it again after each event, and send the browser what's different.",
				),
			),
			l.T("p", "You didn't write any JavaScript for this. ", l.T("a", l.Attrs{"href": "/how-it-works"}, "How It Works"), " explains what HLive does for you."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "choices"},
			l.T("h2", "Step 4: Choose the Tip"),
			l.T("p", "Next, buttons for the size of the tip, and a total. Replace everything in ", inlineCode("page.go"), ":"),
			highlightBlock("go", tutorialCalculator),
			l.T("p", "Run it again, and try the buttons. It's plain, but it works:"),
			windowPictures(picture{"web-plain.png", "The calculator in a browser without any styling, with a bill typed in, three buttons, a tip, and a total"}),
			l.T("ul",
				l.T("li",
					inlineCode("bill"), " and ", inlineCode("percent"), " are normal variables, as only the event handlers use them. A visitor's handlers run "+
						"one at a time, so they don't need a lock.",
				),
				l.T("li", "You can change a tag after it's on the page. Here, ", inlineCode("Add"), " replaces the attribute that a button already has."),
				l.T("li",
					inlineCode("aria-pressed"), " tells screen readers which button is chosen, and the stylesheet too. ", inlineCode("l.Attrs"),
					" is for attributes that ", inlineCode("hhtml"), " doesn't have.",
				),
			),
			l.T("p", "There's more about all of this in ", l.T("a", l.Attrs{"href": "/concepts"}, "Concepts"), "."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "look"},
			l.T("h2", "Step 5: Make It Look Good"),
			l.T("p", "The page is right, so this only needs a stylesheet. Replace what's in ", inlineCode("assets/app.css"), ":"),
			highlightBlock("css", tutorialCSS),
			l.T("p", "Run it again:"),
			windowPictures(
				picture{"web-app.png", "The finished calculator in light mode, as a card in the middle of the page"},
				picture{"web-dark.png", "The same in dark mode"},
			),
			l.T("p", "On a phone, the card fills the width of the screen:"),
			phonePictures(picture{"web-phone.png", "The finished calculator on a screen that's as wide as a phone"}),
			l.T("ul",
				l.T("li", "Phones only show the page at the right size because of the ", inlineCode("viewport"), " tag that's in ", inlineCode("main.go"), "."),
				l.T("li", inlineCode("prefers-color-scheme"), " follows the visitor's own setting for dark mode."),
				l.T("li", "It's normal CSS, so you can use a CSS framework if you'd rather."),
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "online"},
			l.T("h2", "Step 6: Put It Online"),
			l.T("p", "Build it for your server. This is for Linux. If the server has an ARM processor, use ", inlineCode("arm64"), " instead of ", inlineCode("amd64"), ":"),
			webBuild(c, "."),
			l.T("p",
				"The result is one file with everything in it, even the stylesheet, because of the ", inlineCode("go:embed"), " line in ",
				inlineCode("main.go"), ". Copy it to your server and run it. There's nothing else to install.",
			),
			l.T("p",
				"Visitors should use HTTPS, and a proxy in front of your website can do that. ", externalLink("https://caddyserver.com/", "Caddy"),
				" gets the certificate for you, and this is all that goes in its ", inlineCode("Caddyfile"), ":",
			),
			highlightBlock("text", `tips.example.com {
	reverse_proxy localhost:3000
}`),
			l.T("ul",
				l.T("li",
					"HLive uses a WebSocket, so other proxies may need some settings. See ", l.T("a", l.Attrs{"href": "/security#proxies"}, "If You Use a Proxy"), ".",
				),
				l.T("li",
					"When you put a new version online, the pages that people have open reload by themselves. What they typed is put back in fields that have a ",
					inlineCode("name"), ", but what's only in your variables is lost. ", l.T("a", l.Attrs{"href": "/concepts#reconnecting"}, "Reconnecting"),
					" has more about that.",
				),
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "testing"},
			l.T("h2", "Testing It in a Real Browser"),
			l.T("p",
				inlineCode("hlivetest"), " opens your page in a browser that you can't see, and uses it like a visitor would. Save this as ",
				inlineCode("page_test.go"), ":",
			),
			highlightBlock("go", tutorialTest),
			l.T("p", "It uses ", externalLink("https://playwright.dev/", "Playwright"), ", which needs its own browsers. You only have to get them once:"),
			highlightBlock("shell", `go mod tidy
go run github.com/playwright-community/playwright-go/cmd/playwright install --with-deps`),
			l.T("p", "Then run the test:"),
			highlightBlock("shell", "go test ."),
			l.T("p",
				inlineCode("ClickAndWait"), " waits until your handler has run and the page has been updated, so there's no need to sleep.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "next"},
			l.T("h2", "What to Know Next"),
			l.T("ul",
				l.T("li",
					l.T("a", l.Attrs{"href": "/examples"}, "Examples"), " are small pages that you can try, with their code. They have lists, file uploads, updates "+
						"that every visitor sees, and more.",
				),
				l.T("li", l.T("a", l.Attrs{"href": "/hlivekit"}, "HLiveKit"), " has ready-made parts for what many websites need."),
				l.T("li", l.T("a", l.Attrs{"href": "/security"}, "Security"), " is worth reading before your website has logins, or anything private."),
				l.T("li",
					"The same calculator can be a ", l.T("a", l.Attrs{"href": "/macos-apps"}, "Mac app"), ", an ", l.T("a", l.Attrs{"href": "/ios-apps"}, "iPhone app"),
					", or an ", l.T("a", l.Attrs{"href": "/android-apps"}, "Android app"), ".",
				),
			),
		),

		l.T("div", l.Class("pagination"),
			l.T("a", l.Attrs{"href": "/#intro"}, "← Introduction"),
			l.T("a", l.Attrs{"href": "/examples"}, "Examples →"),
		),
	)

	return page
}

// webBuild makes the website's server, from the folder that has its main.go.
func webBuild(c *computerChoice, folder string) *l.Tag {
	return c.steps(
		onComputer("mac linux", highlightBlock("shell", "GOOS=linux GOARCH=amd64 go build -o tips-server "+folder)),
		onComputer("windows",
			l.T("p", "In PowerShell:"),
			highlightBlock("shell", `$env:GOOS="linux"; $env:GOARCH="amd64"
go build -o tips-server `+folder+`
Remove-Item Env:GOOS, Env:GOARCH`),
		),
	)
}

const tutorialMain = `package main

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
}`

const tutorialFirstCalculator = `package main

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
}`

const tutorialCalculator = `package main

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
}`

const tutorialCSS = `:root {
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
dd { margin: 0; font-variant-numeric: tabular-nums; }`

const tutorialTest = `package main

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
}`
