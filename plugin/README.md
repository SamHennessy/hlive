# HLive plugin for coding agents

Expert guidance and scaffolding for [HLive](https://github.com/SamHennessy/hlive),
the server-side virtual-DOM framework for Go, inside [Claude Code](https://code.claude.com), [Codex](https://github.com/openai/codex),
and [Grok Build](https://x.ai/cli).

## What you get

- **`hlive-core` skill** — what most pages need: markup with the typed `hhtml`
  builders, `l.On` events, `l.Box` state, pages, and a table of how to do common
  things. It comes with a worked example, and reference files that are only read
  when a task needs them (the lifecycle, rendering, requests, production,
  debugging, and your own JavaScript).
- **`hlive-docs` skill** — a copy of the [docs site](https://hlive.thefam.uk)'s
  pages, one file each, only read when a task needs them. It's generated from the
  site: run `make docs` in `hlivedocs`, and don't edit it by hand.
- **`hlive-project` skill** — structuring a real multi-page app: `main.go`
  routing, a `page/` package, reusable components, and static assets.
- **`hlivekit` skill** — the toolkit: `PubSub` for real-time updates,
  `ComponentList`, `OnDiffApply`, and visibility/scroll/redirect helpers.
- **`hlive-testing` skill** — writing Playwright browser tests with `hlivetest`.
- **`hlive-macos` skill** — building a Mac app that follows Apple's
  conventions, with menus and dialogs, packaging it, and checking it with
  pictures of its real window.
- **`hlive-ios` skill** — building an iPhone app that follows Apple's
  conventions, and checking it with pictures from the iOS Simulator.
- **`hlive-android` skill** — building an Android app that follows Material 3,
  and checking it with pictures from the Android Emulator.
- **`hlive-component` skill** — scaffold a component (plain or mountable) with
  events wired up.
- **`hlive-new-project` skill** — scaffold a complete, buildable new HLive
  project on disk (go.mod, main.go, a `page/` package, assets, justfile,
  AGENTS.md),
  verified with a real `go build`.

The skills activate automatically when you work on HLive code; you don't need to
invoke them. To run one by name, type `/` and its name in Claude Code or Grok
Build, or `$` in Codex.

## Install

This plugin is published from the HLive repo's marketplace.

Claude Code:

```
/plugin marketplace add SamHennessy/hlive
/plugin install hlive@hlive
```

Codex:

```
codex plugin marketplace add SamHennessy/hlive
codex plugin add hlive@hlive
```

Grok Build:

```
grok plugin marketplace add SamHennessy/hlive
grok plugin install hlive --trust
```

To develop against a local checkout, use its path in place of
`SamHennessy/hlive`.

## Layout

```
plugin/
├── .claude-plugin/plugin.json
├── skills/
│   ├── hlive-core/
│   │   ├── SKILL.md
│   │   ├── examples/todo/main.go
│   │   └── references/*.md
│   ├── hlive-docs/
│   │   ├── SKILL.md
│   │   └── references/*.md
│   ├── hlive-project/SKILL.md
│   ├── hlivekit/SKILL.md
│   ├── hlive-testing/SKILL.md
│   ├── hlive-macos/SKILL.md
│   ├── hlive-ios/SKILL.md
│   ├── hlive-android/SKILL.md
│   ├── hlive-component/SKILL.md
│   └── hlive-new-project/SKILL.md
```

The example in `skills/hlive-core/examples/` is a Go package in HLive's module, so it's
built, vetted, and linted with the rest of the code.
