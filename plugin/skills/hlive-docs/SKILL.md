---
name: hlive-docs
description: >-
  The full HLive documentation: concepts, quick starts for web and apps, guides,
  every HLiveKit feature, and examples with source. Use when another HLive skill
  doesn't answer a question about how HLive works or how to do something with it.
---

<!-- Generated from the hlivedocs pages by `make docs` in hlivedocs. Don't edit. -->

# HLive documentation

A copy of the pages at https://hlive.thefam.uk. Read only the pages that the task needs.
To find which page mentions something, search the `references` folder next to
this file.

## Guides

- [Your whole app in Go](references/introduction.md): For people who like Go and want to stay in it. Your pages are Go code, every page is live, and one codebase is your website, your desktop app, and your phone app. No JavaScript, no build step.
- [Coding Agents](references/coding-agents.md): Expert HLive guidance and project scaffolding for Claude Code, Codex, and Grok Build.
- [Web](references/tutorial.md): Make an interactive website, step by step.
- [Concepts](references/concepts.md): The vocabulary and mental model behind HLive's server-side virtual DOM.
- [How It Works](references/how-it-works.md): What happens between a click in the browser and your Go code. You only need to know some Go, and what HTML is.
- [Plugins](references/plugins.md): Add your own JavaScript to HLive, and use it from Go as an attribute.
- [App Concepts](references/app-concepts.md): How an HLive page works when it's in an app. It's the same on every platform.
- [macOS](references/macos-apps.md): Make an interactive Mac app, step by step.
- [iOS](references/ios-apps.md): Make an interactive iPhone app, step by step.
- [Android](references/android-apps.md): Make an interactive Android app, step by step.
- [Windows](references/windows-apps.md): Make an interactive Windows app, step by step.
- [Linux](references/linux-apps.md): Make an interactive Linux app, step by step.
- [Multi Platform](references/multi-platform.md): Make one app for the web, macOS, Windows, Linux, iOS, and Android, step by step.
- [Debugging](references/debugging.md): How to see what HLive is doing, in the server's logs and in the browser.
- [Observer](references/observer.md): A dashboard that shows what a running HLive app is doing: its sessions, the Go runtime, goroutines, logs, and traffic.
- [Security](references/security.md): How HLive stops other sites from acting as your users, and what's left for you to do.
- [Known Issues](references/known-issues.md): A couple of sharp edges to be aware of while building with HLive.
- [Inspiration](references/inspiration.md): Projects and ideas that shaped HLive's design.
- [Similar Projects](references/similar-projects.md): Other Go libraries exploring live, server-rendered views.
- [Demos](references/demos.md): Larger things built with HLive, to see how it holds up.
- [Code Editor](references/demos-editor.md): A desktop code editor with syntax colours, made in Go. It's an app, so you run it on your own computer.
- [To-Do Apps](references/demos-todo.md): One to-do list as a website, an iPhone app, and an Android app. You run them on your own computer.
- [Data Table Source](references/demos-data-table-source.md): The code for the Data Table demo.

## HLiveKit

- [HLiveKit](references/hlivekit.md): A companion toolkit of small, focused helpers for the things HLive's core doesn't cover on its own.
- [Component List](references/hlivekit-component-list.md): Manage a dynamic collection of components, like the rows of a table.
- [Component Get Nodes](references/hlivekit-component-get-nodes.md): Swap in a custom GetNodes function when a component's children can't be fixed at construction time.
- [Focus](references/hlivekit-focus.md): Give an input browser focus from the server, with no JavaScript of your own.
- [Reset Field](references/hlivekit-reset-field.md): Clear or reset an input, textarea, or select after the user has changed it.
- [Diff Apply](references/hlivekit-diff-apply.md): Run server-side logic the instant a DOM change actually lands in the browser.
- [Element Visibility](references/hlivekit-element-visibility.md): Fire a server handler when an element scrolls into or out of the viewport.
- [Scroll](references/hlivekit-scroll.md): Move the browser's scroll position from the server, either to an element or to a pixel offset.
- [Redirect](references/hlivekit-redirect.md): Send the browser to a new URL from a server-side event handler.
- [Preempt Disable](references/hlivekit-preempt-disable.md): Disable a control in the browser the instant it's clicked, before the round trip to the server even starts.
- [PubSub](references/hlivekit-pubsub.md): A shared publish/subscribe bus for pushing real-time updates to components, sessions, or both.
- [Cache](references/hlivekit-cache.md): Cache a page's SSR output so repeat requests skip rendering entirely.

## Examples

- [Examples](references/examples.md): Runnable programs demonstrating HLive features, from a single button to file uploads.
- [Click](references/examples-click.md): Click a button and watch a counter update in place.
- [Hover](references/examples-hover.md): Hover over an element and see another element change.
- [Diff Apply](references/examples-diff-apply.md): Trigger server-side logic when a DOM change finishes applying in the browser.
- [Animation](references/examples-animation.md): Chain Diff Apply callbacks into a continuously running animation.
- [Clock](references/examples-clock.md): Push DOM changes from the server without any user interaction.
- [Background Work](references/examples-background-work.md): Do something slow, and show its progress, while the page keeps working.
- [Sortable List](references/examples-sortable-list.md): Add, remove, and reorder rows without losing what's been typed into them.
- [File Upload](references/examples-file-upload.md): Inspect a file before uploading it, then trigger the upload from the server.
- [Initial Sync](references/examples-initial-sync.md): Recover form field values a browser refuses to clear on page reload.
- [Local Render](references/examples-local-render.md): Render a single component instead of the whole page after an event.
- [Session](references/examples-session.md): Implement a user session with middleware and cookies.
- [To Do List](references/examples-to-do-list.md): A simple to-do list app.
- [URL Parameters](references/examples-url-parameters.md): Pass URL query parameters through to a Component.
- [Preempt](references/examples-preempt.md): Update the browser optimistically before the server responds.
- [PubSub](references/examples-pubsub.md): Decouple form components from each other with a shared publish/subscribe bus.
