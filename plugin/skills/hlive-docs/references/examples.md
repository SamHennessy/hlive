<!-- Generated from the hlivedocs pages by `make docs` in hlivedocs. Don't edit. -->

# Examples

Runnable programs demonstrating HLive features, from a single button to file uploads.

Each example below is a small, runnable Go program that lives in the [HLive repository](https://github.com/SamHennessy/hlive). Every example also has its own page here with its real source code embedded, so you can read it without cloning anything.

## Simple

- [Click](examples-click.md) — Click a button and watch a counter update in place.
- [Hover](examples-hover.md) — Hover over an element and see another element change.
- [Diff Apply](examples-diff-apply.md) — Trigger server-side logic when a DOM change finishes applying in the browser.

## Advanced

- [Animation](examples-animation.md) — Chain Diff Apply callbacks into a continuously running animation.
- [Clock](examples-clock.md) — Push DOM changes from the server without any user interaction.
- [Background Work](examples-background-work.md) — Do something slow, and show its progress, while the page keeps working.
- [Sortable List](examples-sortable-list.md) — Add, remove, and reorder rows without losing what's been typed into them.
- [File Upload](examples-file-upload.md) — Inspect a file before uploading it, then trigger the upload from the server.
- [Initial Sync](examples-initial-sync.md) — Recover form field values a browser refuses to clear on page reload.
- [Local Render](examples-local-render.md) — Render a single component instead of the whole page after an event.
- [Session](examples-session.md) — Implement a user session with middleware and cookies.
- [To Do List](examples-to-do-list.md) — A simple to-do list app.
- [URL Parameters](examples-url-parameters.md) — Pass URL query parameters through to a Component.
- [Preempt](examples-preempt.md) — Update the browser optimistically before the server responds.
- [PubSub](examples-pubsub.md) — Decouple form components from each other with a shared publish/subscribe bus.
