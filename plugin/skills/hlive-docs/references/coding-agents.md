<!-- Generated from the hlivedocs pages by `make docs` in hlivedocs. Don't edit. -->

# Coding Agents

Expert HLive guidance and project scaffolding for Claude Code, Codex, and Grok Build.

HLive ships a plugin from the same repository as the framework itself. It works in [Claude Code](https://code.claude.com), [Codex](https://github.com/openai/codex), and [Grok Build](https://x.ai/cli). It's a set of ten skills: eight that guide your agent while it works on HLive code, and two that scaffold a component or an entire new project.

The goal is to keep your agent grounded in HLive's real, current API instead of guessing, and to get it there without reading more than a task needs. The main skill is short, comes with a worked example that's built with the framework, and leaves the detail in reference files that the agent only opens when a task calls for them.

## Install

The plugin is published from a marketplace inside the HLive repo itself.

### Claude Code

From a Claude Code session, run:

```shell
/plugin marketplace add SamHennessy/hlive
/plugin install hlive@hlive
```

### Codex

From your terminal, run:

```shell
codex plugin marketplace add SamHennessy/hlive
codex plugin add hlive@hlive
```

### Grok Build

From your terminal, run:

```shell
grok plugin marketplace add SamHennessy/hlive
grok plugin install hlive --trust
```

Plugins can run code on your computer, so Grok Build won't install one until you say that you trust it, which is what `--trust` does. This one only has skills.

> **Tip:** If you're contributing to the plugin, use the path to your checkout of the HLive repo in place of `SamHennessy/hlive`.

## What's included

Eight skills guide your agent, each for a different part of building an HLive app:

- `hlive-core` — what most pages need: markup with the typed `hhtml` builders (`Div`, `Button`, `Class`, …), `l.On` event handling, `l.Box` reactive state, slow work with `l.Async` and `l.Do`, page/server setup, and the SSR-vs-WebSocket lifecycle and tree-diff gotchas covered on the [Concepts](concepts.md) page.
- `hlive-docs` — a copy of this site's pages, for questions that the other skills don't answer.
- `hlive-project` — structuring a real multi-page app: `main.go` routing, a `page/` package of page factories, reusable components, and static asset serving, once you've outgrown a single-file example.
- `hlivekit` — the companion toolkit: `ComponentList` for dynamic lists, giving an input focus, running logic after a diff applies with `OnDiffApply`, real-time updates with `PubSub`, visibility/scroll/redirect helpers, and preempt-disable-on-click.
- `hlive-testing` — writing browser tests with `hlivetest` and Playwright: booting a test server, driving a real browser, and asserting with `hlivetest.Diff`.
- `hlive-macos` — building a [Mac app](macos-apps.md) that follows Apple's conventions, with menus and file dialogs, and checking it with pictures of its real window.
- `hlive-ios` — building an [iPhone app](ios-apps.md) that follows Apple's conventions, and checking it with pictures from the iOS Simulator.
- `hlive-android` — building an [Android app](android-apps.md) that follows Material 3, and checking it with pictures from the Android Emulator.

Skills are a way for an agent to load extra, targeted knowledge only when it's relevant — they activate automatically based on what you're doing (editing a file with the hhtml dot-import, asking about event handlers, mentioning Playwright, and so on). You don't need to invoke them; you just work, and the right guidance is there.

## Scaffolding

Two more skills write code for you. Ask for what you want in your own words, or run one by name: in Claude Code and Grok Build type `/` and the skill's name, and in Codex type `$` and pick it from the list.

### hlive-component

Scaffolds a single component or page, with events already wired up. Every argument is optional:

```text
/hlive-component [name] [tag] [click|keyup|...] [--mountable]
```

- `name` — the component or function name, e.g. `counter` or `searchBox`.
- `tag` — the base HTML tag, e.g. `button` or `input`. Defaults to `div`.
- one or more DOM event names to bind, e.g. `click` or `keyup`.
- `--mountable` — generate an `l.CM` component with a `SetMount` hook for fetching data when the component first appears.

If you leave arguments out or they're ambiguous, your agent asks before generating anything. Two ways to use it:

```text
/hlive-component counter button click
/hlive-component searchBox input keyup --mountable
```

The first scaffolds a plain button component with a click handler and an `l.Box` counter. The second scaffolds a mountable input component that reacts to keystrokes and has a `SetMount` hook ready for an initial data fetch. Either way, the agent also shows you how to add the result to a page and offers to write a matching `hlivetest` browser test.

### hlive-new-project

Scaffolds a complete, runnable HLive project on disk — not just a snippet to copy in:

```text
/hlive-new-project [module-path] [dir]
```

- `module-path` — the Go module path, e.g. `github.com/you/myapp`. Your agent asks for this if it's missing.
- `dir` — the target directory. Defaults to a new directory named after the last segment of the module path.

For example:

```text
/hlive-new-project github.com/you/myapp
```

This writes a `go.mod`, `main.go` with stdlib routing, a `page/` package with a home page and a shared header component, a small `assets/` reset/layout stylesheet, and a `justfile`, plus an `AGENTS.md` and a `CLAUDE.md` so that later sessions know how the project works. It then runs `go mod init`, `go get github.com/SamHennessy/hlive@latest`, a real `go build`, and `gofmt -l .` — fixing anything that fails before reporting success — so you're handed a project that's already known to compile, not just code that looks right.

If `dir` already exists and isn't empty, your agent stops and confirms with you first rather than writing over anything.

## How to use it day to day

Most of the time you won't name a skill at all. Since they activate on their own, you can just describe what you want in plain language and the relevant skill's guidance is pulled in automatically. For example, just asking:

- *"Add a button to this page that increments a counter"* pulls in `hlive-core` so the result uses `l.Box` and the hhtml builders correctly.
- *"Where should this new settings page live?"* pulls in `hlive-project` for the recommended file layout.
- *"Show a live-updating list of connected users"* pulls in `hlivekit` for `ComponentList` and `PubSub`.
- *"Write a test that checks the counter increments"* pulls in `hlive-testing` for the Playwright/`hlivetest` pattern.
- *"Make this a Mac app with a File menu"* pulls in `hlive-macos` for the windows, menus, and dialogs.
- *"Make an iPhone version of this page"* pulls in `hlive-ios`, so it looks like an iPhone app and not like a website on a small screen.

Name one of the two scaffolding skills when you want a predictable, complete scaffold rather than an open-ended conversation:

- `hlive-component` when you know the shape of a single component or page you want up front — its name, tag, and events — and just want it generated and wired in.
- `hlive-new-project` when you're starting something new from nothing and want a verified, buildable skeleton rather than assembling one file at a time.

The example that comes with the plugin is a Go package in HLive's own module. It's built, vetted, and linted with the framework, so it stays accurate as the framework changes. To check a name, the skills have your agent run `go doc`, which always matches the version you have installed.

## Other coding agents

Any other coding agent can read these docs. [/llms.txt](https://hlive.thefam.uk/llms.txt) lists every page of this site as Markdown, and [/llms-full.txt](https://hlive.thefam.uk/llms-full.txt) has all of them in one file. Point your agent at either one.
