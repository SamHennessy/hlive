---
name: hlive-core
description: >-
  Build web UIs in Go with HLive (github.com/SamHennessy/hlive): markup with
  the hhtml builders, l.On events, l.Box state, pages, and Mount. Use for any
  code that imports hlive or hlive/hhtml.
---

# HLive

HLive is a server-side virtual DOM for Go, like Phoenix LiveView. You build the page as a
tree of Go values. HLive sends it as HTML, then keeps a WebSocket open and sends only what
changed after each event. Event handlers run on the server, so you write no JavaScript.

```go
import (
    l "github.com/SamHennessy/hlive"
    . "github.com/SamHennessy/hlive/hhtml" // markup, made for a dot import
    "github.com/SamHennessy/hlive/hlivekit" // helpers: focus, reset a field, lists, PubSub
)
```

**Start from `examples/todo/main.go`**, next to this file. It's a whole app in one file, and
has every pattern in the table below. Read it before writing a page with a list or a form.

**To check a name or signature**, run `go doc` in the project. It's quick, and always matches
the version installed. Don't search the module cache or the web.

```
go doc github.com/SamHennessy/hlive Box
go doc github.com/SamHennessy/hlive/hhtml | grep -i check
go doc github.com/SamHennessy/hlive/hlivekit
```

## Markup

Every HTML tag has a builder, and every attribute has a function that takes a string:

```go
Div(Class("card"),
    H1("Hello"),
    P("Welcome to ", A(Href("/docs"), "the docs"), "."),
    Input(Type("text"), Name("email"), Placeholder("you@example.com")),
)
```

- Text is always escaped. For your own HTML, CSS, or script use `l.HTML("<b>x</b>")`, which
  must have one root element.
- Where a tag and an attribute have the same name, the attribute has `Attr` on the end:
  `Title("My app")` is `<title>`, and `TitleAttr("a tooltip")`, `StyleAttr`, `FormAttr`.
- For an attribute with no function, like `data-*` and `aria-*`, use
  `l.Attrs{"data-id": "7"}`.
- A builder returns an `l.Adder`. Keep it in a variable, and call `el.Add(...)` later to add
  to it or to change an attribute.

**A builder makes a component only if one of its own arguments is an event binding.**
Otherwise it makes a plain tag. A component is matched by its ID when the page changes, and
a plain tag by its position. That matters for list rows, see the table. To have a component
without a binding use `l.C("li", ...)`. For one with `Mount` and `Unmount` use
`l.CM("main", ...)`. A tag name that isn't HTML is `l.T("my-element", ...)`.

## Events

`l.On(name, handler)` is the only way to bind an event, and `l.OnOnce` is one that's removed
after it's called. The name is the DOM's: `click`, `dblclick`, `input`, `change`, `submit`,
`keydown`, `focus`, `blur`.

```go
Input(Type("text"), l.On("input", func(ctx context.Context, e l.Event) { name = e.Value }))
```

`l.Event` has `Value` (a field's text), `Selected` (a checkbox or radio is checked), `Key`
(`"Enter"`, `"Escape"`, `"a"`), `ShiftKey`/`AltKey`/`CtrlKey`/`MetaKey`, `Mouse`, `File`, and
`Values` for a multiple select.

- The page renders after every handler. You don't ask for it.
- Events bubble. `l.StopPropagation()` and `l.PreventDefault()` go on the component with the
  binding, and apply to all of its bindings. So `PreventDefault` on an input with a `keydown`
  binding stops the user from typing.
- Every event is a message to the server. Don't bind `mousemove`, `pointermove`, `scroll`, or
  `wheel`.

## State

A plain variable is copied when it's added to the tree, so changing it later shows nothing.
For something that changes, add a box and set it:

```go
count := l.Box(0)              // shows its value, as text
count.Set(5)
count.Lock(func(v int) int { return v + 1 }) // read and write in one step
```

`l.NewLockBox("")` shows its value as text in the same way. An `l.Box` can hold a node
too, to show something different in the same place. A pointer, like `&count`, is not a
node: it's left out and an error is logged.

State that belongs to one page goes in the page function's closure. Data that every user
shares goes in a value made once in `main`, with its own lock, as in the example.

## How to

| To | Do this |
| --- | --- |
| Turn on `checked`, `disabled`, `hidden` | `el.Add(Checked(""))`, and `el.Add(l.AttrsOff{"checked"})` to turn it off |
| Change an attribute | `el.Add(Href("/new"))` replaces the old one |
| Turn a class on or off | `el.Add(l.ClassBool{"done": isDone})` |
| Change one style | `el.Add(l.Style{"width": "50%"})`, and `l.StyleOff{"width"}` |
| Show or hide | `l.ClassBool{"hidden": !show}` with CSS, or set a box to `l.G()`, an empty group |
| Swap one element for another | `body := l.Box[l.Adder](label)`, then `body.Set(field)` |
| A list that changes | Keep each row's component in a map by ID. On a change, add the rows to a new `l.G()` in order, and `Set` it in an `l.Box(l.G())`. Rows must be components. Making them again each time sends every row |
| Act on Enter | Put the field in a `Form` with `l.PreventDefault()` and `l.On("submit", ...)`. Or `l.On("keydown", ...)` and check `e.Key == "Enter"` |
| Read a field | Keep its value from an `input` binding. A `submit` or `click` event doesn't have it |
| Empty a field | `input.Add(Value(""), hlivekit.ResetField())`. `Value("")` alone sends nothing if the server never set a value |
| Give a field the focus | Add `hlivekit.Focus()`, and `l.OnOnce("focus", ...)` that calls `hlivekit.FocusRemove(field)` |
| Do slow work (database, HTTP) | `l.Async(ctx, work, done)`. A slow handler holds up that user's page |
| Change a page from a goroutine, a timer, or another user's event | `l.Do(ctx, fn)`, with the `ctx` given to that page's `Mount` |
| Show every user the same data, live | Share the data. Each page listens for changes in `Mount`, and calls `l.Do`. Stop listening in `Unmount` |
| Load data for a page | In `SetMount` of an `l.CM`, not while building the tree |

## Page and server

```go
func home() *l.Page {
    page := l.NewPage()
    page.DOM().Title().Add("My App")
    page.DOM().Head().Add(Link(Rel("stylesheet"), Href("/assets/main.css")))
    page.DOM().Body().Add( /* the tree */ )

    return page
}

func main() {
    http.Handle("/", l.NewPageServer(home)) // an http.Handler
    log.Fatal(http.ListenAndServe(":3000", nil))
}
```

## Rules that cause bugs when broken

- **The page function runs twice for each visit**: once for the HTML, and again when the
  browser's WebSocket connects. Each run is a new `Page`. Build the same HTML both times, so
  put the time, random values, and loaded data in `Mount`, which is only called for the
  WebSocket.
- **Make new components in the page function.** A component in a package variable is on
  every user's page. Share data, not components.
- **Don't do I/O or change state while building the tree.** Do it in a handler or `Mount`.
- **A session runs one handler at a time**, in order. A panic in one ends that user's
  session. A page's own state needs no lock. Data shared by pages does.
- **HLive doesn't see the browser's DOM.** What a user typed isn't on the server until an
  event sends it. Keep the HTML valid, as the browser changing it breaks updates.
- **In a browser test, wait for `hlive.ready`** before clicking. See the **hlive-testing**
  skill.

## More, when you need it

Read these only for the task they're about. They're next to this file.

- `references/lifecycle.md`: how a page is served, `Async` and `Do` in detail, `Mount` and
  `Unmount`, page hooks.
- `references/rendering.md`: `Render` and `RenderComponent`, keeping the diff small, big
  tables, reusing elements.
- `references/requests.md`: URL parameters, cookies, headers, POST, and values the browser
  kept after a reload.
- `references/production.md`: reconnecting, more than one server, upload size, compression.
- `references/debugging.md`: logs, the WebSocket messages, "Reconnecting…", "child not found".
- `references/plugins.md`: your own JavaScript.

Other skills: **hlivekit** for PubSub, `ComponentList`, scrolling, redirects, and events
when an element is seen. **hlive-project** for a multi-page app. **hlive-testing** for
browser tests. **hlive-macos**, **hlive-ios**, and **hlive-android** for apps. **hlive-docs** has the
whole documentation, for what these don't answer.
