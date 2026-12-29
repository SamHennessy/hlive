# Sessions, slow work, and Mount

## How a page is served

- **SSR vs WebSocket.** Each page load is two requests: an initial HTML render
  (SSR — `Mount` is **not** called) and then a WebSocket connection (where
  `Mount` runs and live diffing begins). The WS connects to the same URL with
  `?hlive=1`. One `Page` instance = one connected user.
  The HTML already has component IDs (`hid`) and event bindings (`hon`), numbered in page
  order. The browser sends nothing until the first WebSocket render is done, so it can't
  send a field's value before `Mount` has set it. In a browser test, wait for
  `hlive.ready` before clicking on anything.
- **Handlers run one at a time.** Each session runs its event handlers in the order
  the browser sent them. A slow handler holds up that user's other events and
  renders (not other users), so do slow work with `l.Async`. A handler that takes
  more than a second logs a "slow handler" warning with its name and source line.
- **A panic ends the session.** A panic in a handler, or while rendering, is logged
  and disconnects that user only. A panic in a goroutine you start yourself still
  stops the whole program, as with any Go code.
- **Render the same HTML each time.** The page is built once for the HTTP request and
  again for the WebSocket. If the HTML is different (the current time, a random value)
  all of it is sent again when the browser connects, and "the page has changed" is
  logged. Set values like that in `Mount`.
- **`GetNodes` must be deterministic.** A `Tag`'s children are read many times,
  not only at render. Do **no** I/O and make no state changes when building
  children — fetch data in event handlers or `Mount`, not while constructing the
  tree.
- **Share data between pages, not components.** Make new components each time the page
  function is called. A component in a package variable, or a closure outside the page
  function, is on every user's page. It's easy to do by accident, with a header for
  example, and logs a "component is on more than one page" warning. Everyone sees what's
  put in it, an event only renders the page it came from, handlers for different users can
  run at the same time, and an `l.OnOnce` fires once in total. To show the same thing to
  everyone, put the value in a shared `l.Box`, add that to a component made for each page,
  and use `PubSub` to tell the other pages to render (see the **hlivekit** skill).

## Slow work and goroutines — `Async` and `Do`

A session runs one thing at a time, so a slow handler freezes that user's page.
Use `l.Async` for anything slow (database, HTTP, files):

```go
l.On("click", func(ctx context.Context, _ l.Event) {
    status.Set("Loading...") // rendered when the handler returns

    l.Async(ctx,
        // Runs in its own goroutine. Don't change the page here.
        func(ctx context.Context) ([]Story, error) { return db.Stories(ctx) },
        // Runs on the session, then the page renders. Change the page here.
        func(_ context.Context, stories []Story, err error) {
            if err != nil {
                status.Set("Could not load stories")
                return
            }
            status.Set(fmt.Sprintf("%d stories", len(stories)))
        },
    )
})
```

- Pass a context with a timeout to limit `work`; `done` still runs and gets the
  error. Call the timeout's `cancel` inside `work` or `done`, not with `defer` in
  the handler, as the handler returns straight away.
- A panic in `work` is logged and passed to `done` as `l.ErrAsyncPanic`.
- If the user leaves first, `work`'s context is cancelled and `done` never runs.
- The user can click again while `work` is running. Disable the button, or ignore
  the click, if that matters.

Use `l.Do(ctx, fn)` to change a page from your own goroutine, a ticker, or another
user's session. `fn` never overlaps that session's handlers, and the page renders
afterwards. `Do` doesn't wait for `fn` to run, and it renders the **whole page**; on
a very large page that updates often, `RenderComponent` can be cheaper.

`ctx` decides which session is used. To reach another user's page, keep the `ctx`
from that page's `Mount`.

## Lifecycle (CM components)

```go
cm := l.CM("table", /* children */)
cm.SetMount(func(ctx context.Context) {
    // runs after the component mounts (WebSocket phase) — fetch data here
})
cm.SetUnmount(func(ctx context.Context) { /* it's no longer on the page */ })
```

`Unmount` runs once for each `Mount`:

- **When the component leaves the page**, straight after the render that removed it.
  Moving it to another part of the page in one render doesn't count.
- **When the user has gone**, for everything that's still on the page. By default
  that's about 5 seconds after they disconnect
  (`PageSessionStore.DisconnectTimeout`), once their last event handler has finished.

Children are unmounted before their parents. A panic in `Unmount` is logged and the
other components are still unmounted.

The `ctx` passed to `Mount` is cancelled when the component is unmounted, so a
goroutine started there only needs to watch `ctx.Done()`. The one passed to `Unmount`
isn't cancelled, so use that to save something.

A component that's removed and later added back is **mounted again**. Have `Mount`
replace its content (`box.Set(...)`, `list.RemoveAllItems()`) instead of only adding
to it, or it will be there twice. To hide something without unmounting it, use CSS.

Event bindings are dropped when their component leaves the page, so an event that was
already on its way from the browser is ignored.

**`Mount` runs in the middle of a render.** Changes to the component's own content, or to
anything after it on the page, are shown. Something *before* it, like a total above a
table, has already been rendered, so it stays out of date until the next render. Call
`l.Render(ctx)` at the end of `Mount` if you change something like that.

`Mount` is the place to load per-session data — including values stashed in
`ctx` by middleware.

**Page hooks** are for the whole page, and only called for a connected browser:
`HookBeforeMountAdd` (connected, nothing mounted), `HookMountAdd` (first render sent),
`HookBeforeEventAdd` (can change the context and event for every handler),
`HookAfterRenderAdd`, `HookCloseAdd` (components have been unmounted, the context isn't
cancelled so save things here), and `HookUnmountAdd` (last, the context is cancelled).
