package page

import (
	"fmt"

	l "github.com/SamHennessy/hlive"
)

// What the macOS, iOS, and Android guides have in common. The web quick start makes the same app for the web. Each guide makes the same small app, and can be followed without
// having read the others.

const todoExample = "https://github.com/SamHennessy/hlive/tree/main/hlivedocs/examples/todo"

// appGuideAgentNote points to the plugin, skill is the one for this platform.
func appGuideAgentNote(skill string) *l.Tag {
	return l.T("div", l.Class("note-box"),
		l.T("p",
			l.T("strong", "Using a coding agent? "), "The ", l.T("a", l.Attrs{"href": "/claude-code-plugin"}, "Claude Code plugin"), " has a skill for this, ",
			inlineCode(skill), ". It covers the platform's conventions, and has the agent check its work with pictures of the running app.",
		),
	)
}

// phoneAppProject is the step that makes a page that only says hello. module has the commands that start the project.
func phoneAppProject(module any) *l.Tag {
	return l.T("section", l.Class("content-section"), l.Attrs{"id": "project"},
		l.T("h2", "Step 1: A Page"),
		l.T("p", "Make a new module, and a folder for the app's stylesheet:"),
		module,
		l.T("p", "Save this as ", inlineCode("main.go"), ":"),
		highlightBlock("go", phoneAppMain),
		l.T("p",
			inlineCode("home"), " makes the page, and the app's one window shows it. ", inlineCode("viewport-fit=cover"), " lets it use the whole screen.",
		),
		l.T("p", "Save this as ", inlineCode("assets/app.css"), ". It gives the page a background, and keeps it clear of the clock:"),
		highlightBlock("css", `:root { color-scheme: light dark; background: Canvas; }

body { padding-top: env(safe-area-inset-top); font: 1.25rem system-ui; }

input, button { font: inherit; }`),
		l.T("p", "Then get the modules that it uses:"),
		highlightBlock("shell", "go mod tidy"),
	)
}

// appGuideNoFrontEnd explains the Taskfile that's in place of Wails' own. moreTasks are what only one platform needs.
func appGuideNoFrontEnd(moreTasks string) *l.NodeGroup {
	return l.G(
		l.T("p",
			"Wails expects a front end that's built with npm, and yours is made in Go. So replace everything in ", inlineCode("build/Taskfile.yml"),
			" with these tasks, which do nothing:",
		),
		highlightBlock("yaml", appGuideNoFrontEndTasks+moreTasks),
	)
}

const appGuideNoFrontEndTasks = `version: '3'

tasks:
  go:mod:tidy:
    internal: true

  build:frontend:
    internal: true`

// picture is a screenshot of an app.
type picture struct {
	// file is in /assets/img/apps
	file string
	alt  string
}

// phonePictures shows screenshots next to each other. Phones are tall, so they aren't as wide as the text.
func phonePictures(pictures ...picture) *l.Tag {
	return appGuidePictures("260px", "20px", pictures)
}

// windowPictures is phonePictures for the windows of a desktop app.
func windowPictures(pictures ...picture) *l.Tag {
	return appGuidePictures("360px", "10px", pictures)
}

func appGuidePictures(width, corners string, pictures []picture) *l.Tag {
	row := l.T("div", l.Style{"display": "flex", "flex-wrap": "wrap", "justify-content": "center", "gap": "1.5rem", "margin": "1.5rem 0"})

	for _, p := range pictures {
		row.Add(l.T("img", l.Attrs{"src": "/assets/img/apps/" + p.file, "alt": p.alt},
			l.Style{"width": width, "max-width": "100%", "border": "1px solid #8884", "border-radius": corners},
		))
	}

	return row
}

// interactiveStep is what's different about appGuideInteractive on each platform.
type interactiveStep struct {
	number int
	// The command that runs the app. It's empty if that depends on the computer.
	run string
	// Where the handlers run
	device string
	result *l.Tag
	// More to say about the code
	notes []any
}

// appGuideInteractive is the step that makes the page do something.
func appGuideInteractive(step interactiveStep) *l.Tag {
	notes := l.T("ul",
		l.T("li",
			inlineCode("l.C"), " makes a tag that can have event handlers, and ", inlineCode("l.On"), " adds one. They're Go, and run on the "+step.device+".",
		),
		l.T("li",
			inlineCode("l.Box"), " holds something that changes. After each handler, HLive updates the page with what's in it.",
		),
		l.T("li",
			inlineCode("aria-pressed"), " tells screen readers which button is chosen, and the stylesheet too.",
		),
	)
	notes.Add(step.notes...)

	run := l.G("Run it again")
	if step.run != "" {
		run = l.G("Run ", inlineCode(step.run), " again")
	}

	return l.T("section", l.Class("content-section"), l.Attrs{"id": "interactive"},
		l.T("h2", fmt.Sprintf("Step %d: Make It Interactive", step.number)),
		l.T("p", "Now for the calculator. Save this as ", inlineCode("page.go"), ":"),
		highlightBlock("go", appGuidePage),
		l.T("p", "In ", inlineCode("main.go"), ", show it instead of the greeting:"),
		highlightBlock("go", "page.DOM().Body().Add(calculator())"),
		l.T("p", run, ", and type a bill. It's plain, but it works:"),
		step.result,
		notes,
		l.T("p", "There's more about all of this in ", l.T("a", l.Attrs{"href": "/concepts"}, "Concepts"), "."),
	)
}

const phoneAppMain = `package main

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
}`

const appGuidePage = `package main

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
}`
