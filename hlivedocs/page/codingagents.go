package page

import (
	"log"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivedocs/src/gild"
)

func CodingAgents() *l.Page {
	page := l.NewPage()

	DocPage(page, "HLive - Coding Agents", "Coding Agents", "/coding-agents",
		"Expert HLive guidance and project scaffolding for Claude Code, Codex, and Grok Build.",

		l.T("section", l.Class("content-section"), l.Attrs{"id": "overview"},
			l.T("p",
				"HLive ships a plugin from the same repository as the framework itself. It works in ",
				externalLink("https://code.claude.com", "Claude Code"), ", ",
				externalLink("https://github.com/openai/codex", "Codex"), ", and ",
				externalLink("https://x.ai/cli", "Grok Build"), ". It's a set of ten skills: eight that guide your agent "+
					"while it works on HLive code, and two that scaffold a component or an entire new project.",
			),
			l.T("p",
				"The goal is to keep your agent grounded in HLive's real, current API instead of guessing, and to get it there without "+
					"reading more than a task needs. The main skill is short, comes with a worked example that's built with the framework, "+
					"and leaves the detail in reference files that the agent only opens when a task calls for them.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "install"},
			l.T("h2", "Install"),
			l.T("p", "The plugin is published from a marketplace inside the HLive repo itself."),

			l.T("h3", l.Attrs{"id": "install-claude-code"}, "Claude Code"),
			l.T("p", "From a Claude Code session, run:"),
			highlightBlock("shell", "/plugin marketplace add SamHennessy/hlive\n/plugin install hlive@hlive"),

			l.T("h3", l.Attrs{"id": "install-codex"}, "Codex"),
			l.T("p", "From your terminal, run:"),
			highlightBlock("shell", "codex plugin marketplace add SamHennessy/hlive\ncodex plugin add hlive@hlive"),

			l.T("h3", l.Attrs{"id": "install-grok-build"}, "Grok Build"),
			l.T("p", "From your terminal, run:"),
			highlightBlock("shell", "grok plugin marketplace add SamHennessy/hlive\ngrok plugin install hlive --trust"),
			l.T("p",
				"Plugins can run code on your computer, so Grok Build won't install one until you say that you trust it, which is what ",
				l.T("code", l.Class("inline-code"), "--trust"), " does. This one only has skills.",
			),

			l.T("div", l.Class("note-box"),
				l.T("p",
					l.T("strong", "Tip: "),
					"If you're contributing to the plugin, use the path to your checkout of the HLive repo in place of ",
					l.T("code", l.Class("inline-code"), "SamHennessy/hlive"), ".",
				),
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "whats-included"},
			l.T("h2", "What's included"),
			l.T("p", "Eight skills guide your agent, each for a different part of building an HLive app:"),
			l.T("ul",
				l.T("li",
					l.T("code", l.Class("inline-code"), "hlive-core"), " — what most pages need: markup with the typed ",
					l.T("code", l.Class("inline-code"), "hhtml"), " builders (", l.T("code", l.Class("inline-code"), "Div"), ", ",
					l.T("code", l.Class("inline-code"), "Button"), ", ", l.T("code", l.Class("inline-code"), "Class"), ", …), ",
					l.T("code", l.Class("inline-code"), "l.On"),
					" event handling, ", l.T("code", l.Class("inline-code"), "l.Box"), " reactive state, slow work with ", l.T("code", l.Class("inline-code"), "l.Async"), " and ",
					l.T("code", l.Class("inline-code"), "l.Do"), ", page/server setup, and the "+
						"SSR-vs-WebSocket lifecycle and tree-diff gotchas covered on the ", l.T("a", l.Attrs{"href": "/concepts"}, "Concepts"), " page.",
				),
				l.T("li",
					l.T("code", l.Class("inline-code"), "hlive-docs"), " — a copy of this site's pages, for questions that the other skills don't answer.",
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
					l.T("code", l.Class("inline-code"), "hlive-macos"), " — building a ", l.T("a", l.Attrs{"href": "/macos-apps"}, "Mac app"),
					" that follows Apple's conventions, with menus and file dialogs, and checking it with pictures of its real window.",
				),
				l.T("li",
					l.T("code", l.Class("inline-code"), "hlive-ios"), " — building an ", l.T("a", l.Attrs{"href": "/ios-apps"}, "iPhone app"),
					" that follows Apple's conventions, and checking it with pictures from the iOS Simulator.",
				),
				l.T("li",
					l.T("code", l.Class("inline-code"), "hlive-android"), " — building an ", l.T("a", l.Attrs{"href": "/android-apps"}, "Android app"),
					" that follows Material 3, and checking it with pictures from the Android Emulator.",
				),
			),
			l.T("p",
				"Skills are a way for an agent to load extra, targeted knowledge only when it's relevant — they activate automatically "+
					"based on what you're doing (editing a file with the hhtml dot-import, asking about event handlers, mentioning "+
					"Playwright, and so on). You don't need to invoke them; you just work, and the right guidance is there.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "scaffolding"},
			l.T("h2", "Scaffolding"),
			l.T("p",
				"Two more skills write code for you. Ask for what you want in your own words, or run one by name: in Claude Code and "+
					"Grok Build type ", l.T("code", l.Class("inline-code"), "/"), " and the skill's name, and in Codex type ",
				l.T("code", l.Class("inline-code"), "$"), " and pick it from the list.",
			),

			l.T("h3", l.Attrs{"id": "hlive-component"}, "hlive-component"),
			l.T("p", "Scaffolds a single component or page, with events already wired up. Every argument is optional:"),
			highlightBlock("text", "/hlive-component [name] [tag] [click|keyup|...] [--mountable]"),
			l.T("ul",
				l.T("li", l.T("code", l.Class("inline-code"), "name"), " — the component or function name, e.g. ", l.T("code", l.Class("inline-code"), "counter"), " or ", l.T("code", l.Class("inline-code"), "searchBox"), "."),
				l.T("li", l.T("code", l.Class("inline-code"), "tag"), " — the base HTML tag, e.g. ", l.T("code", l.Class("inline-code"), "button"), " or ", l.T("code", l.Class("inline-code"), "input"), ". Defaults to ", l.T("code", l.Class("inline-code"), "div"), "."),
				l.T("li", "one or more DOM event names to bind, e.g. ", l.T("code", l.Class("inline-code"), "click"), " or ", l.T("code", l.Class("inline-code"), "keyup"), "."),
				l.T("li", l.T("code", l.Class("inline-code"), "--mountable"), " — generate an ", l.T("code", l.Class("inline-code"), "l.CM"), " component with a ", l.T("code", l.Class("inline-code"), "SetMount"), " hook for fetching data when the component first appears."),
			),
			l.T("p", "If you leave arguments out or they're ambiguous, your agent asks before generating anything. Two ways to use it:"),
			highlightBlock("text", "/hlive-component counter button click\n/hlive-component searchBox input keyup --mountable"),
			l.T("p",
				"The first scaffolds a plain button component with a click handler and an ", l.T("code", l.Class("inline-code"), "l.Box"),
				" counter. The second scaffolds a mountable input component that reacts to keystrokes and has a ",
				l.T("code", l.Class("inline-code"), "SetMount"), " hook ready for an initial data fetch. Either way, the agent also shows "+
					"you how to add the result to a page and offers to write a matching ", l.T("code", l.Class("inline-code"), "hlivetest"),
				" browser test.",
			),

			l.T("h3", l.Attrs{"id": "hlive-new-project"}, "hlive-new-project"),
			l.T("p", "Scaffolds a complete, runnable HLive project on disk — not just a snippet to copy in:"),
			highlightBlock("text", "/hlive-new-project [module-path] [dir]"),
			l.T("ul",
				l.T("li", l.T("code", l.Class("inline-code"), "module-path"), " — the Go module path, e.g. ", l.T("code", l.Class("inline-code"), "github.com/you/myapp"), ". Your agent asks for this if it's missing."),
				l.T("li", l.T("code", l.Class("inline-code"), "dir"), " — the target directory. Defaults to a new directory named after the last segment of the module path."),
			),
			l.T("p", "For example:"),
			highlightBlock("text", "/hlive-new-project github.com/you/myapp"),
			l.T("p",
				"This writes a ", l.T("code", l.Class("inline-code"), "go.mod"), ", ", l.T("code", l.Class("inline-code"), "main.go"),
				" with stdlib routing, a ", l.T("code", l.Class("inline-code"), "page/"), " package with a home page and a shared "+
					"header component, a small ", l.T("code", l.Class("inline-code"), "assets/"), " reset/layout stylesheet, and a ",
				l.T("code", l.Class("inline-code"), "justfile"), ", plus an ", l.T("code", l.Class("inline-code"), "AGENTS.md"),
				" and a ", l.T("code", l.Class("inline-code"), "CLAUDE.md"), " so that later sessions know how the project works. It then runs ", l.T("code", l.Class("inline-code"), "go mod init"),
				", ", l.T("code", l.Class("inline-code"), "go get github.com/SamHennessy/hlive@latest"), ", a real ",
				l.T("code", l.Class("inline-code"), "go build"), ", and ", l.T("code", l.Class("inline-code"), "gofmt -l ."),
				" — fixing anything that fails before reporting success — so you're handed a project that's already known to compile, "+
					"not just code that looks right.",
			),
			l.T("p",
				"If ", l.T("code", l.Class("inline-code"), "dir"), " already exists and isn't empty, your agent stops and confirms with you "+
					"first rather than writing over anything.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "how-to-use-it"},
			l.T("h2", "How to use it day to day"),
			l.T("p",
				"Most of the time you won't name a skill at all. Since they activate on their own, you can just describe "+
					"what you want in plain language and the relevant skill's guidance is pulled in automatically. For example, just asking:",
			),
			l.T("ul",
				l.T("li", l.T("em", "\"Add a button to this page that increments a counter\""), " pulls in ", l.T("code", l.Class("inline-code"), "hlive-core"), " so the result uses ", l.T("code", l.Class("inline-code"), "l.Box"), " and the hhtml builders correctly."),
				l.T("li", l.T("em", "\"Where should this new settings page live?\""), " pulls in ", l.T("code", l.Class("inline-code"), "hlive-project"), " for the recommended file layout."),
				l.T("li", l.T("em", "\"Show a live-updating list of connected users\""), " pulls in ", l.T("code", l.Class("inline-code"), "hlivekit"), " for ", l.T("code", l.Class("inline-code"), "ComponentList"), " and ", l.T("code", l.Class("inline-code"), "PubSub"), "."),
				l.T("li", l.T("em", "\"Write a test that checks the counter increments\""), " pulls in ", l.T("code", l.Class("inline-code"), "hlive-testing"), " for the Playwright/", l.T("code", l.Class("inline-code"), "hlivetest"), " pattern."),
				l.T("li", l.T("em", "\"Make this a Mac app with a File menu\""), " pulls in ", l.T("code", l.Class("inline-code"), "hlive-macos"), " for the windows, menus, and dialogs."),
				l.T("li", l.T("em", "\"Make an iPhone version of this page\""), " pulls in ", l.T("code", l.Class("inline-code"), "hlive-ios"), ", so it looks like an iPhone app and not like a website on a small screen."),
			),
			l.T("p", "Name one of the two scaffolding skills when you want a predictable, complete scaffold rather than an open-ended conversation:"),
			l.T("ul",
				l.T("li", l.T("code", l.Class("inline-code"), "hlive-component"), " when you know the shape of a single component or page you want up front — its name, tag, and events — and just want it generated and wired in."),
				l.T("li", l.T("code", l.Class("inline-code"), "hlive-new-project"), " when you're starting something new from nothing and want a verified, buildable skeleton rather than assembling one file at a time."),
			),
			l.T("p",
				"The example that comes with the plugin is a Go package in HLive's own module. It's built, vetted, and linted with the "+
					"framework, so it stays accurate as the framework changes. To check a name, the skills have your agent run ",
				l.T("code", l.Class("inline-code"), "go doc"), ", which always matches the version you have installed.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "other-agents"},
			l.T("h2", "Other coding agents"),
			l.T("p",
				"Any other coding agent can read these docs. ",
				l.T("a", l.Attrs{"href": "/llms.txt"}, "/llms.txt"),
				" lists every page of this site as Markdown, and ",
				l.T("a", l.Attrs{"href": "/llms-full.txt"}, "/llms-full.txt"),
				" has all of them in one file. Point your agent at either one.",
			),
		),

		l.T("div", l.Class("pagination"),
			l.T("a", l.Attrs{"href": "/"}, "← Introduction"),
			l.T("a", l.Attrs{"href": "/how-it-works"}, "How It Works →"),
		),
	)

	return page
}

// highlightBlock renders a code block with syntax highlighting using gild.
func highlightBlock(lang, source string) l.Adder {
	return l.T("div", l.Class("code-block"), l.Attrs{"data-lang": lang}, highlight(lang, source))
}

// highlight is the code element for a code block. Plain text has nothing to highlight.
func highlight(lang, source string) *l.Tag {
	if lang != "text" {
		code, err := gild.Highlight(source, lang)
		if err == nil {
			return code
		}

		log.Printf("gild: highlighting %s: %v", lang, err)
	}

	return l.T("code", source)
}
