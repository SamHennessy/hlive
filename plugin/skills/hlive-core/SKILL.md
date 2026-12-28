---
name: hlive-core
description: >-
  Build UIs with HLive, the server-side virtual-DOM framework for Go
  (github.com/SamHennessy/hlive). Use when working with HLive code — the
  `l "github.com/SamHennessy/hlive"` import, builders like l.T / l.C / l.CM,
  NewPage / NewPageServer, On(...) event bindings, l.Box reactive values, or
  questions about HLive components, rendering, the SSR-vs-WebSocket lifecycle,
  and tree-diff gotchas.
---

# HLive Core

HLive is a server-side virtual-DOM framework for Go — think Phoenix LiveView for
Go. You build the UI as a tree of Go values; HLive renders the initial HTML, then
keeps a WebSocket open and pushes DOM diffs whenever your state changes. All logic
(DB, business rules, API calls) stays in Go — you write no JavaScript.

The conventional import alias is `l`:

```go
import l "github.com/SamHennessy/hlive"
```

## Builders

For everyday page markup, prefer the **hhtml** builders (`Div(...)`,
`Button(...)`, `Class("...")`) — they're typed and autocompleting. See the
**hlive-hhtml** skill. The functions below are the underlying primitives that
hhtml wraps; use them directly for dynamic tag names, or when you haven't
imported hhtml.

| Func | Returns | Use for |
| --- | --- | --- |
| `l.T(name, ...elements)` | `*Tag` | A **static** HTML tag (no events). e.g. `l.T("div", ...)`. Void tags like `hr`/`img` have no children. |
| `l.C(name, ...elements)` | `*Component` | An **event-aware** tag — anything the user interacts with (button, input). |
| `l.W(tag, ...elements)` | `*Component` | Wrap an existing `*Tag` as a Component to attach events. |
| `l.CM(name, ...elements)` | `*ComponentMountable` | A Component with **lifecycle hooks** (Mount/Unmount). Use when the component needs to fetch data when it appears. |
| `l.G(...nodes)` | `*NodeGroup` | Group sibling nodes without a wrapper element. Nodes added to it later are rendered too. |
| `l.E(...elements)` | `*ElementGroup` | Group a mix of nodes + attributes + bindings, or other groups. Useful to return from a helper. |

With hhtml you rarely choose `T` vs `C` by hand — a builder like `Button(...)`
becomes a Component automatically when it contains an event binding. With the raw
primitives, pick `T` until the element needs to respond to a browser event, then
`C`; reach for `CM` only when you need Mount/Unmount.

## Events

There are exactly two event-binding constructors: **`l.On`** and **`l.OnOnce`**.
There are no per-event helpers like `OnClick`/`OnKeyUp` — pass the DOM event name
as a string.

```go
Button(
    l.On("click", func(ctx context.Context, e l.Event) {
        // handlers ARE where you fetch from a DB / API — they run on the server
    }),
    "Save",
)

Input(
    Type("text"),
    l.On("keyup", func(ctx context.Context, e l.Event) {
        message = e.Value
    }),
)
```

(`Button`/`Input`/`Type` are hhtml builders; the binding makes them Components
automatically. The equivalent with raw primitives is `l.C("button", l.On(...))`.)

`l.OnOnce("focus", ...)` binds a handler that fires once then removes itself.

The `l.Event` struct carries (only the fields relevant to the event type are set):

- `Value string` / `Values []string` — input value(s)
- `Selected bool` — checkbox/radio checked, or select option selected
- `Key`, `Code`, `Repeat`, `CharCode`, `KeyCode` — keyboard events. `Key` is what was
  typed (`"a"`), `Code` is the physical key (`"KeyA"`)
- `ShiftKey`, `AltKey`, `CtrlKey`, `MetaKey` — keyboard and mouse events. `MetaKey` is
  Command on a Mac
- `Mouse *l.Mouse` — click, pointer, wheel, and drag events, `nil` for the rest. Has
  `Button` (compare with `l.MouseButtonRight` etc.), `Buttons`, `ClientX`/`ClientY` (in the
  window), `OffsetX`/`OffsetY` (in the element with the binding), and `PointerType`
- `File *l.File` — file inputs/uploads
- `IsInitial bool` — true when a browser re-sent pre-filled field data after a
  page reload (see *Initial sync* below)

Every event is a message to the server, and normally a render. Avoid `pointermove`,
`mousemove`, `wheel`, and `scroll`, they can happen many times a second. Use CSS, or your
own JavaScript, for things like dragging.

**Events bubble**, as they do in any page: a click on a button is also a click on
everything it's inside of. If a parent has a click binding too, both handlers run,
innermost first.

- `l.StopPropagation()` stops an event from reaching the parents.
- `l.PreventDefault()` stops what the browser does by itself, like submitting a form.

Put them on the component that **has the binding**, they do nothing without one. They
apply to all of its bindings, so `PreventDefault` on an input with a `keydown` binding
stops the user from typing.

```go
l.C("form", l.PreventDefault(), l.On("submit", save), /* fields */)
```

## Reactive state with Box

`l.Box(v)` wraps a value in a thread-safe container that is also a renderable
node — drop it into the tree and it renders its current value. Read/write it
safely with `Get`, `Set`, and `Lock`:

```go
count := l.Box(0)

Button(
    l.On("click", func(_ context.Context, _ l.Event) {
        count.Lock(func(v int) int { return v + 1 }) // read+write under one lock
    }),
    count, // renders the current value
)
```

Use a Box for any value that changes: `P("Hello, ", message)` where `message` is
`l.Box("")`. A plain variable is copied when you add it, so later changes to it
aren't rendered. A pointer to one, like `&message`, isn't a valid node: it's left out
of the page and an error is logged.

## Attributes and styling

```go
l.Attrs{"type": "text", "placeholder": "name"}          // plain attributes
l.Class("btn btn-primary")                              // ordered class list
l.ClassBool{"active": isActive, "disabled": !ok}        // toggle classes on/off
l.ClassList{"a", "b", "c"}                              // add a slice of classes
l.Style{"color": "red"}                                 // add or change rules
l.StyleOff{"display"}                                   // remove rules
```

Ordering note: within a single `ClassBool`/`Style` the order is **not** preserved;
add separate elements when order matters. Re-adding the same class key updates the
existing one.

With hhtml, set plain attributes with the typed funcs (`Type("text")`,
`Placeholder("name")`, `Class("btn")`) instead of `l.Attrs`; keep the core
`l.ClassBool`/`l.ClassList`/`l.ClassOff`/`l.Style` types for **toggling** classes
and styles on/off.

## Page and server

```go
import (
    l "github.com/SamHennessy/hlive"
    . "github.com/SamHennessy/hlive/hhtml"
)

func home() *l.Page {
    page := l.NewPage()
    page.DOM().Title().Add("My App")
    page.DOM().Head().Add(Link(Rel("stylesheet"), Href("/assets/main.css")))
    page.DOM().Body().Add( /* your tree, built with hhtml */ )
    return page
}

func main() {
    http.Handle("/", l.NewPageServer(home)) // PageServer is an http.Handler
    http.ListenAndServe(":3000", nil)
}
```

`page.DOM()` is a **method** that returns the document; `.Title()`, `.Head()`,
`.Body()`, and `.HTML()` are methods on it.

## Rendering model

- **AutoRender** is on by default: every triggered event binding re-renders and
  diffs the page automatically.
- To render manually, set a component's AutoRender off and call
  `hlive.Render(ctx)` (re-renders the whole page).
- To re-render just one component and its children, call
  `hlive.RenderComponent(ctx, comp)`. This is powerful but easy to get subtly
  wrong — only reach for it when whole-page renders are a measured problem.

The `ctx` passed to your handler is what `Render`/`RenderComponent` need.

When the render happens depends on where you call it from:

- **In an event handler**: straight away, so you can show a loading state part way
  through.
- **Anywhere else** (a goroutine, a ticker, `Mount`, another user's session): soon
  after. The call doesn't wait, and several requests may be done by one render.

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

## Plugins — using JavaScript from Go

Check `hlivekit` first. To make your own, implement `l.AttributePluginer`: an attribute
that adds its script to the page the first time it's used.

```go
type busyAttribute struct {
    *l.Attribute
    added bool
}

func Busy() l.Attributer { return &busyAttribute{Attribute: l.NewAttribute("data-busy", "")} }

// Called when making the HTML
func (a *busyAttribute) InitializeSSR(page *l.Page) {
    a.added = true
    page.DOM().Head().Add(l.T("script", l.HTML(busyJS)))
}

// Called for a connected browser, the script could already be in the HTML
func (a *busyAttribute) Initialize(page *l.Page) {
    if !a.added {
        page.DOM().Head().Add(l.T("script", l.HTML(busyJS)))
    }
}
```

The script registers functions in HLive's hooks, which are JavaScript `Map`s:
`hlive.beforeSendEvent.set("busy", (e, msg) => { ...; return msg })`,
`beforeProcessMessage` (each line from the server, return it), and `afterMessage`. Set
`msg.e` to an object of strings to get it in `Event.Extra`.

**Preempt pattern:** use `beforeSendEvent` to change the browser before the event is
sent, so the user doesn't wait for the server. HLive doesn't know about that change, so
**make the same one in the handler**, or undoing it later sends nothing. See
`hlivekit/preemptDisableOnClick.go`.

## Debugging

- **Read the server's log first.** `l.LoggerDev` (text, stderr) reports mistakes such as
  invalid nodes, slow handlers, and shared components. `l.Logger` (JSON, stderr) has
  panics, and WebSocket connections that were refused.
- **A page's own log is off by default.** Use `page.SetLogger(logger)`. With a handler at
  `l.LevelTrace` it has every message sent to the browser, so not in production.
- **In the browser**, look at the messages of the WebSocket request (`hlive=1`).
  `d|u|5|>0|t|Clicks: 1` is: diff, update (or `c`reate, `d`elete, `m`ove), component `hid`,
  path of child positions, text (or `h`tml, `a`ttribute), and the content. In the content
  a line break is `\n` and a backslash is `\\`. `hlive.debug = true` shows HLive's own
  messages there.
- **"Reconnecting…" soon after the page loads** means the browser can't connect. Look for
  "websocket refused" in the log. "request origin not allowed": the page is on a different
  host than the `Host` header says, most likely because of a proxy. Have it pass on the
  original `Host`, or list the real address in `PageServer.Upgrader.CheckOrigin`. Never
  return `true` for everything, this check is what stops other sites from opening the page
  as the user (CSRF). "'upgrade' token not found": the proxy doesn't pass on WebSockets.
- **`sess` in the logs** is the first 8 characters of the session's ID. All of the ID is a
  secret, it's what the browser uses to resume the session. Don't log or show
  `page.GetSessionID()`.
- **"child not found"** means the browser's DOM isn't what HLive expects: invalid HTML, or
  something else changed it.

## Gotchas (read before debugging weird diffs)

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
- **Dropped connections are resumed.** The browser reconnects to the same session and
  nothing sent by either side is lost. It has `PageSessionStore.DisconnectTimeout`
  (5 seconds by default) to do that. After that, or if the server was restarted, the
  page is reloaded with a **new** `Page`: what the user typed into fields with an `id`
  or `name` is kept (not passwords), but your Go state isn't. Save anything that
  matters. After a panic the user gets a reload button instead. Style the message with
  `#hlive-disconnected` and its `data-state` (`reconnecting` or `failed`).
- **Render the same HTML each time.** The page is built once for the HTTP request and
  again for the WebSocket. If the HTML is different (the current time, a random value)
  all of it is sent again when the browser connects, and "the page has changed" is
  logged. Set values like that in `Mount`.
- **More than one server works without sticky sessions.** The page and its WebSocket
  can be served by different servers. Sticky sessions only help a dropped connection to
  resume; if it reaches a different server the page is reloaded, as above. They don't
  help when a server is replaced, so don't rely on them to keep state. `PubSub` is in
  memory, so it only reaches users on the same server.
- **Messages from the browser have a size limit.** It's 32 MB by default, and a
  browser that sends more is disconnected. A file upload is one message, so set
  `MaxMessageSize` on the `PageServer` to allow larger files (or fewer). Check
  `e.File.Size` in a `change` handler first, to show a message instead.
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
- **Make list rows components, and keep them.** Siblings that are components (`l.C`,
  `l.CM`) are matched by their ID, so adding, removing, or sorting rows only sends what
  changed, and each row keeps its focus and typed text. Plain tags (`l.T`) are matched
  by position: insert one at the top and every row below it is updated. Keep the
  component values between renders, as a new `l.C` gets a new ID each time.
- **A new component can be given the old one's element.** When a component is swapped for
  a new one in the same place, the browser's element is kept and changed to match, so the
  user keeps their focus. It also keeps what they typed and its undo history. To start
  clean, as when a textarea is given a different file to edit, add
  `l.Attrs{l.AttrOwnElement: ""}` to the new component.
- **Reuse components when showing different data in the same place.** Paging a table by
  making new `l.C` cells gives each one a new ID and event binding, and those are sent
  as well as the text. Make the cells once, with an `l.NewLockBox` for the content, and
  `Set` it for each page. That's about a third of the changes, and less than half the server time.
  Plain `l.T` cells don't have this problem.
- **Every event checks the whole page**, even if nothing changed. Only what's different is
  copied, so that's well under a millisecond for a thousand components. A pipeline
  processor with an `AfterTagger` or `AfterAttribute` makes it copy everything, which is
  several times slower. If that's a measured problem, turn off
  `AutoRender` for the component and call `RenderComponent` on the part that changed.
- **Turn on compression for remote users.** Set `Compress` on the `PageServer`, and pages
  and large messages are often a sixth of the size. It's off by default. Don't use it on
  pages that have a secret (such as a CSRF token) along with text that someone else can
  choose, as the size can be used to guess the secret. If a proxy already compresses
  pages, set `Upgrader.EnableCompression` instead, for just the messages.
- **HLive is blind to the real browser DOM.** It assumes the DOM matches what it
  last set. If your own JavaScript mutates the DOM, diffing can break.
- **Invalid HTML / browser quirks break path-finding.** Browsers silently drop
  invalid HTML and "fix" some structures (e.g. injecting `<tbody>`, merging
  adjacent text nodes). HLive locates elements by path, so these surprises can
  make updates land in the wrong place. Keep markup valid and well-formed.
- **Setting a field to the value it already has does nothing.** What the user typed or
  picked isn't in the server's copy of the page, so there's no change to send. Use
  `hlivekit.ResetField()` to clear or reset a field.
- **POST data isn't there when the browser connects.** The response to a POST is replaced
  by the page made for the WebSocket, which is a GET, so an error shown using the form
  data disappears. Handle forms with an event handler. If you need a POST, to set a
  cookie for example, redirect afterwards and put an error code in the URL.
- **To use the request, make the `PageServer` in your handler.** The page function runs for
  both requests, and the URL, headers, and cookies can be read in both. Share one
  `PageSessionStore`, or a dropped connection can't be resumed:

  ```go
  sessions := l.NewPageSessionStore() // outside the handler

  http.HandleFunc("/products/{id}", func(w http.ResponseWriter, r *http.Request) {
      id := r.PathValue("id")
      l.NewPageServerWithSessionStore(func() *l.Page { return product(id) }, sessions).ServeHTTP(w, r)
  })
  ```

  Copy what you need out of the request, don't use it in event handlers. It isn't updated:
  a resumed session keeps the values it started with.
- **The response can only be changed on the first request.** Set cookies, headers, and the
  status in your handler, before `ServeHTTP`. On the WebSocket request (`hlive` is in the
  query) cookies and headers are dropped, and calling `WriteHeader` stops the browser from
  connecting. Don't use `Compress` for a response you've called `WriteHeader` on, the
  browser won't know it's compressed. An event handler has no response: to set a cookie,
  redirect to a normal handler that does it.
- **Initial sync.** Some browsers (e.g. Firefox) keep form field values across a
  reload, or the user types before the browser has connected. HLive sends that data once
  it's connected. An input needs a binding for `input`, `change`, or a key event to
  receive it, and you can detect it with `e.IsInitial`. A `select`, a range with no
  value set, and a `textarea` with text are always sent, even if they haven't changed.

## Worked example (interactive counter)

```go
import (
    "context"

    l "github.com/SamHennessy/hlive"
    . "github.com/SamHennessy/hlive/hhtml"
)

func home() *l.Page {
    count := l.Box(0)

    page := l.NewPage()
    page.DOM().Title().Add("Click")
    page.DOM().Body().Add(
        P("Clicks: ",
            Button(
                l.On("click", func(_ context.Context, _ l.Event) {
                    count.Lock(func(v int) int { return v + 1 })
                }),
                count,
            ),
        ),
    )
    return page
}
```

## Reference

Source of truth for current API is the runnable examples and core source, not
prose docs:

- `_example/click/click.go`, `_example/todo/todo.go`, `_example/url_params/url_params.go`
- `component.go`, `componentMountable.go`, `tag.go`, `page.go`, `dom.go`, `event.go`, `hlive.go`

For building markup with the typed hhtml builders, see the **hlive-hhtml** skill.
For laying out a multi-page app, see the **hlive-project** skill. For dynamic
lists, focus, real-time updates, and diff-apply callbacks, see the **hlivekit**
skill. For browser tests, see the **hlive-testing** skill.
