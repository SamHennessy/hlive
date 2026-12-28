package page

import (
	"log"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hhtml"
	"github.com/SamHennessy/hlive/hlivedocs/src/gild"
)

func ClaudeCodePlugin() *l.Page {
	page := l.NewPage()

	DocPage(page, "HLive - Claude Code Plugin", "Claude Code Plugin", "/claude-code-plugin",
		l.T("div", l.Class("page-header"),
			l.T("h1", l.Class("page-title"), "Claude Code Plugin"),
			l.T("p", l.Class("page-subtitle"), "Expert HLive guidance and project scaffolding, right inside your editor."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "overview"},
			l.T("p",
				"HLive ships a ", l.T("a", l.Attrs{"href": "https://code.claude.com", "target": "_blank", "rel": "noopener noreferrer"}, "Claude Code"),
				" plugin from the same repository as the framework itself. It bundles six skills that activate automatically whenever "+
					"you're working on HLive code, plus two slash commands for scaffolding a component or an entire new project.",
			),
			l.T("p",
				"The goal is to keep Claude grounded in HLive's real, current API instead of guessing: every skill is written against the "+
					"runnable code in ", l.T("code", l.Class("inline-code"), "_example/"), " and ", l.T("code", l.Class("inline-code"), "hlivetest/pages/"),
				" as the source of truth, so scaffolded code should compile and match how HLive actually works today.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "install"},
			l.T("h2", "Install"),
			l.T("p", "The plugin is published from a marketplace inside the HLive repo itself. From a Claude Code session, run:"),
			highlightBlock("shell", "/plugin marketplace add SamHennessy/hlive\n/plugin install hlive@hlive"),
			l.T("p",
				"If you're working from a local checkout of the HLive repo instead (for example, while contributing to the plugin itself), "+
					"point the marketplace at the path on disk rather than the GitHub repo:",
			),
			highlightBlock("shell", "/plugin marketplace add /path/to/hlive\n/plugin install hlive@hlive"),
			l.T("div", l.Class("note-box"),
				l.T("p",
					l.T("strong", "Tip: "),
					"A local-path install picks up edits to the plugin's skills and commands immediately, which is useful if you're editing "+
						"them alongside the framework.",
				),
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "whats-included"},
			l.T("h2", "What's included"),
			l.T("p", "Six skills, each scoped to a different layer of building an HLive app:"),
			l.T("ul",
				l.T("li",
					l.T("code", l.Class("inline-code"), "hlive-core"), " — the core API: the ",
					l.T("code", l.Class("inline-code"), "l.T"), "/", l.T("code", l.Class("inline-code"), "l.C"), "/",
					l.T("code", l.Class("inline-code"), "l.CM"), " builders, ", l.T("code", l.Class("inline-code"), "l.On"),
					" event handling, ", l.T("code", l.Class("inline-code"), "l.Box"), " reactive state, slow work with ", l.T("code", l.Class("inline-code"), "l.Async"), " and ",
					l.T("code", l.Class("inline-code"), "l.Do"), ", page/server setup, and the "+
						"SSR-vs-WebSocket lifecycle and tree-diff gotchas covered on the ", l.T("a", l.Attrs{"href": "/concepts"}, "Concepts"), " page.",
				),
				l.T("li",
					l.T("code", l.Class("inline-code"), "hlive-hhtml"), " — building markup with the typed, autocompleting ",
					l.T("code", l.Class("inline-code"), "hhtml"), " builders (", l.T("code", l.Class("inline-code"), "Div"), ", ",
					l.T("code", l.Class("inline-code"), "Button"), ", ", l.T("code", l.Class("inline-code"), "Class"), ", ",
					l.T("code", l.Class("inline-code"), "Href"), ", …) instead of raw tag-name strings.",
				),
				l.T("li",
					l.T("code", l.Class("inline-code"), "hlive-project"), " — structuring a real multi-page app: ",
					l.T("code", l.Class("inline-code"), "main.go"), " routing, a ", l.T("code", l.Class("inline-code"), "page/"),
					" package of page factories, reusable components, and static asset serving, once you've outgrown a single-file example.",
				),
				l.T("li",
					l.T("code", l.Class("inline-code"), "hlivekit"), " — the companion toolkit: ",
					l.T("code", l.Class("inline-code"), "ComponentList"), " for dynamic lists, giving an input focus, running logic "+
						"after a diff applies with ", l.T("code", l.Class("inline-code"), "OnDiffApply"), ", real-time updates with ",
					l.T("code", l.Class("inline-code"), "PubSub"), ", visibility/scroll/redirect helpers, and preempt-disable-on-click.",
				),
				l.T("li",
					l.T("code", l.Class("inline-code"), "hlive-testing"), " — writing browser tests with ",
					l.T("code", l.Class("inline-code"), "hlivetest"), " and Playwright: booting a test server, driving a real browser, "+
						"and asserting with ", l.T("code", l.Class("inline-code"), "hlivetest.Diff"), ".",
				),
				l.T("li",
					l.T("code", l.Class("inline-code"), "hlive-desktop"), " — building a ", l.T("a", l.Attrs{"href": "/desktop-apps"}, "desktop app"),
					": HLive pages in native windows with ", l.T("code", l.Class("inline-code"), "hlivewails"),
					", menus and file dialogs, and testing the app's real window.",
				),
				l.T("li",
					l.T("code", l.Class("inline-code"), "hlive-ios"), " — building an ", l.T("a", l.Attrs{"href": "/mobile-apps"}, "iPhone app"),
					" that follows Apple's conventions, and checking it with pictures from the iOS Simulator.",
				),
				l.T("li",
					l.T("code", l.Class("inline-code"), "hlive-android"), " — building an ", l.T("a", l.Attrs{"href": "/mobile-apps"}, "Android app"),
					" that follows Material 3, and checking it with pictures from the Android Emulator.",
				),
			),
			l.T("p",
				"Skills are Claude Code's way of loading extra, targeted knowledge only when it's relevant — they activate automatically "+
					"based on what you're doing (editing a file with the hhtml dot-import, asking about event handlers, mentioning "+
					"Playwright, and so on). You never invoke a skill directly; you just work, and the right guidance is there.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "commands"},
			l.T("h2", "Slash commands"),

			l.T("h3", l.Attrs{"id": "hlive-component"}, "/hlive-component"),
			l.T("p", "Scaffolds a single component or page, with events already wired up. Every argument is optional:"),
			highlightBlock("shell", "/hlive-component [name] [tag] [click|keyup|...] [--mountable]"),
			l.T("ul",
				l.T("li", l.T("code", l.Class("inline-code"), "name"), " — the component or function name, e.g. ", l.T("code", l.Class("inline-code"), "counter"), " or ", l.T("code", l.Class("inline-code"), "searchBox"), "."),
				l.T("li", l.T("code", l.Class("inline-code"), "tag"), " — the base HTML tag, e.g. ", l.T("code", l.Class("inline-code"), "button"), " or ", l.T("code", l.Class("inline-code"), "input"), ". Defaults to ", l.T("code", l.Class("inline-code"), "div"), "."),
				l.T("li", "one or more DOM event names to bind, e.g. ", l.T("code", l.Class("inline-code"), "click"), " or ", l.T("code", l.Class("inline-code"), "keyup"), "."),
				l.T("li", l.T("code", l.Class("inline-code"), "--mountable"), " — generate an ", l.T("code", l.Class("inline-code"), "l.CM"), " component with a ", l.T("code", l.Class("inline-code"), "SetMount"), " hook for fetching data when the component first appears."),
			),
			l.T("p", "If you leave arguments out or they're ambiguous, Claude asks before generating anything. Two ways to use it:"),
			highlightBlock("shell", "/hlive-component counter button click\n/hlive-component searchBox input keyup --mountable"),
			l.T("p",
				"The first scaffolds a plain button component with a click handler and an ", l.T("code", l.Class("inline-code"), "l.Box"),
				" counter. The second scaffolds a mountable input component that reacts to keystrokes and has a ",
				l.T("code", l.Class("inline-code"), "SetMount"), " hook ready for an initial data fetch. Either way, Claude also shows "+
					"you how to add the result to a page and offers to write a matching ", l.T("code", l.Class("inline-code"), "hlivetest"),
				" browser test.",
			),

			l.T("h3", l.Attrs{"id": "hlive-new-project"}, "/hlive-new-project"),
			l.T("p", "Scaffolds a complete, runnable HLive project on disk — not just a snippet to copy in:"),
			highlightBlock("shell", "/hlive-new-project [module-path] [dir]"),
			l.T("ul",
				l.T("li", l.T("code", l.Class("inline-code"), "module-path"), " — the Go module path, e.g. ", l.T("code", l.Class("inline-code"), "github.com/you/myapp"), ". Claude asks for this if it's missing."),
				l.T("li", l.T("code", l.Class("inline-code"), "dir"), " — the target directory. Defaults to a new directory named after the last segment of the module path."),
			),
			l.T("p", "For example:"),
			highlightBlock("shell", "/hlive-new-project github.com/you/myapp"),
			l.T("p",
				"This writes a ", l.T("code", l.Class("inline-code"), "go.mod"), ", ", l.T("code", l.Class("inline-code"), "main.go"),
				" with stdlib routing, a ", l.T("code", l.Class("inline-code"), "page/"), " package with a home page and a shared "+
					"header component, a small ", l.T("code", l.Class("inline-code"), "assets/"), " reset/layout stylesheet, and a ",
				l.T("code", l.Class("inline-code"), "justfile"), ". It then runs ", l.T("code", l.Class("inline-code"), "go mod init"),
				", ", l.T("code", l.Class("inline-code"), "go get github.com/SamHennessy/hlive@latest"), ", a real ",
				l.T("code", l.Class("inline-code"), "go build"), ", and ", l.T("code", l.Class("inline-code"), "gofmt -l ."),
				" — fixing anything that fails before reporting success — so you're handed a project that's already known to compile, "+
					"not just code that looks right.",
			),
			l.T("p",
				"If ", l.T("code", l.Class("inline-code"), "dir"), " already exists and isn't empty, Claude stops and confirms with you "+
					"first rather than writing over anything.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "how-to-use-it"},
			l.T("h2", "How to use it day to day"),
			l.T("p",
				"Most of the time you won't reach for a command at all. Since the six skills activate on their own, you can just describe "+
					"what you want in plain language and the relevant skill's guidance is pulled in automatically. For example, just asking:",
			),
			l.T("ul",
				l.T("li", l.T("em", "\"Add a button to this page that increments a counter\""), " pulls in ", l.T("code", l.Class("inline-code"), "hlive-core"), " and ", l.T("code", l.Class("inline-code"), "hlive-hhtml"), " so the result uses ", l.T("code", l.Class("inline-code"), "l.Box"), " and the hhtml builders correctly."),
				l.T("li", l.T("em", "\"Where should this new settings page live?\""), " pulls in ", l.T("code", l.Class("inline-code"), "hlive-project"), " for the recommended file layout."),
				l.T("li", l.T("em", "\"Show a live-updating list of connected users\""), " pulls in ", l.T("code", l.Class("inline-code"), "hlivekit"), " for ", l.T("code", l.Class("inline-code"), "ComponentList"), " and ", l.T("code", l.Class("inline-code"), "PubSub"), "."),
				l.T("li", l.T("em", "\"Write a test that checks the counter increments\""), " pulls in ", l.T("code", l.Class("inline-code"), "hlive-testing"), " for the Playwright/", l.T("code", l.Class("inline-code"), "hlivetest"), " pattern."),
				l.T("li", l.T("em", "\"Make this a desktop app with a File menu\""), " pulls in ", l.T("code", l.Class("inline-code"), "hlive-desktop"), " for the windows, menus, and dialogs."),
				l.T("li", l.T("em", "\"Make an iPhone version of this page\""), " pulls in ", l.T("code", l.Class("inline-code"), "hlive-ios"), ", so it looks like an iPhone app and not like a website on a small screen."),
			),
			l.T("p", "Reach for the two slash commands specifically when you want a predictable, complete scaffold rather than an open-ended conversation:"),
			l.T("ul",
				l.T("li", l.T("code", l.Class("inline-code"), "/hlive-component"), " when you know the shape of a single component or page you want up front — its name, tag, and events — and just want it generated and wired in."),
				l.T("li", l.T("code", l.Class("inline-code"), "/hlive-new-project"), " when you're starting something new from nothing and want a verified, buildable skeleton rather than assembling one file at a time."),
			),
			l.T("p",
				"Because every skill is written against HLive's real, runnable source rather than a hand-maintained description of the API, "+
					"the guidance you get stays accurate as the framework evolves — if something looks off, it's worth checking the "+
					"current source under ", l.T("code", l.Class("inline-code"), "_example/"), " or ", l.T("code", l.Class("inline-code"), "hlivetest/pages/"),
				" in the HLive repo, which is exactly what the skills themselves are written against.",
			),
		),

		l.T("div", l.Class("pagination"),
			l.T("a", l.Attrs{"href": "/#installation"}, "← Installation"),
			l.T("a", l.Attrs{"href": "/tutorial"}, "Quick Start Tutorial →"),
		),
	)

	return page
}

// highlightBlock renders a code block with syntax highlighting using gild.
func highlightBlock(lang, source string) l.Adder {
	code, err := gild.Highlight(source, lang)
	if err != nil {
		log.Printf("gild: highlighting %s: %v", lang, err)
		code = hhtml.Code(source).(*l.Tag)
	}

	return l.T("div", l.Class("code-block"), l.Attrs{"data-lang": lang}, code)
}
