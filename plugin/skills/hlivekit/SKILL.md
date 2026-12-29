---
name: hlivekit
description: >-
  The hlivekit package for HLive: PubSub between users, ComponentList,
  OnDiffApply, element-visible events, scrolling, redirects, and disabling a
  button on click. Use when an HLive task needs one of these.
---

# HLiveKit

`github.com/SamHennessy/hlive/hlivekit` has helpers for common needs. It's used with the
core package, see the **hlive-core** skill. Pick the helper that matches the need:

## Dynamic lists — `ComponentList`

For lists whose items are added/removed at runtime (search results, todo items,
table rows). It calls `Teardown` on items when they're removed, which PubSub needs to
unsubscribe them. `Unmount` and event bindings don't depend on it: the page takes care
of those for any component that's no longer on it.

```go
list := hlivekit.List("tbody")           // shortcut for NewComponentList
// ...add it to the tree like any node...

list.AddItem(l.CM("tr",                  // items are Teardowner (CM components)
    l.T("td", key),
    l.T("td", value),
))
list.RemoveItems(item)                   // remove specific items
list.RemoveAllItems()                    // clear
```

Items are matched by their component ID, so adding or removing one doesn't re-send the
others. Keep the item values and change them, rather than making them all again.

Constructors: `hlivekit.List(name, ...)` / `hlivekit.NewComponentList(name, ...)`.
Methods: `Add`, `AddItem(items ...l.Teardowner)`, `RemoveItems`, `RemoveAllItems`.

`hlivekit.NewComponentListSimple(...)` is a lighter variant that doesn't call
`Teardown` — don't use it for items that subscribe to PubSub.

It's idiomatic to populate the list inside a `CM` component's `SetMount` (see the
hlive-core skill) so it fills when the component appears:

```go
cm := l.CM("table", list)
cm.SetMount(func(ctx context.Context) {
    list.RemoveAllItems() // Mount runs again if the table is removed and added back
    for _, row := range fetchRows(ctx) {
        list.AddItem(l.CM("tr", l.T("td", row.Name)))
    }
})
```

## Focus and resetting a field — `Focus`, `ResetField`

Both are in the **hlive-core** skill's "How to" table, and used in its example.
`ResetField` works for `input`, `textarea`, and `select` (which goes back to the options
with `selected`). It happens once each time it's added, so there's nothing to remove. Add
it in an event handler, not when building the page.

## Run server logic after a diff applies — `OnDiffApply`

Fires a handler once HLive's diff has been applied in the browser. Useful for
chaining updates (animation frames) or reacting to a render completing.

```go
comp.Add(hlivekit.OnDiffApply(func(ctx context.Context, e l.Event) { /* ... */ }))
```

Also `hlivekit.OnDiffApplyOnce(...)`.

## Real-time updates — `PubSub`

Server-side publish/subscribe to fan out changes to many connected sessions (or
between components in one session). One `PubSub` is shared across the app.

```go
pubSub := hlivekit.NewPubSub()
page.DOM().HTML().Add(hlivekit.InstallPubSub(pubSub)) // install once per page

// subscribe a handler to topics
pubSub.Subscribe(hlivekit.NewSub(func(m hlivekit.QueueMessage) {
    // This runs in the publisher's goroutine, so use Do to change this page.
    // ctx is this page's, from Mount or SetMountPubSub. It renders afterwards.
    l.Do(ctx, func(context.Context) { latest.Set(m.Value.(string)) })
}), "my-topic")

// publish from anywhere
pubSub.Publish("my-topic", payload)
```

Key API: `NewPubSub()`, `InstallPubSub(ps)`, `ps.Subscribe(sub, topics...)`,
`ps.Unsubscribe(...)`, `ps.Publish(topic, value)`, `NewSub(onMessageFn)`. For
components that subscribe on mount there's `ComponentPubSub` (`hlivekit.CPS` /
`NewComponentPubSub` / `WrapComponentPubSub`) with `SetMountPubSub`.

To show the same value to everyone, share the value and make the component for each page:

```go
var count = l.Box(0) // shared by every page

func counter() *hlivekit.ComponentPubSub { // called by the page function
    c := hlivekit.CPS("div", count)

    c.SetMountPubSub(func(ctx context.Context, ps *hlivekit.PubSub) {
        sub := ps.SubscribeFunc(func(hlivekit.QueueMessage) { l.Render(ctx) }, "count")
        c.SetUnmount(func(context.Context) { ps.Unsubscribe(sub, "count") })
    })

    return c
}

// in an event handler, on any page
count.Lock(func(n int) int { return n + 1 })
pubSub.Publish("count", nil)
```

## Other helpers

- **`OnElementVisible(handler)`** / `OnElementVisibleOnce` — fire when an element
  scrolls into view (lazy-load, infinite scroll).
- **`ScrollIntoView(alignToTop)`** / `ScrollIntoViewRemove`,
  **`ScrollTop(val)`** / `ScrollTopRemove` — control scrolling from the server.
- **`Redirect(url)`** — issue a client-side redirect as an attribute.
- **`PreemptDisableOn(eventBinding)`** — disable a control in the browser
  *immediately* on click (before the round-trip) to prevent double-submits.

## Reference

For a signature, run `go doc github.com/SamHennessy/hlive/hlivekit <Name>` in the project.
