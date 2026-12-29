<!-- Generated from the hlivedocs pages by `make docs` in hlivedocs. Don't edit. -->

# Concepts

The vocabulary and mental model behind HLive's server-side virtual DOM.

## Tag

A static HTML tag. A Tag has a name (e.g., a `<p></p>`'s name is `p`). A Tag can have zero or more Attributes. A Tag can have child Tags nested inside it. A Tag may be Void, which means it doesn't have a closing tag (e.g., `<hr>`). Void tags can't have child Tags.

## Attribute

An Attribute has a name and a value (e.g., `href="https://example.com"` or `disabled=""`).

### CSS Classes

The HLive implementation of Tag has an optional special way to work with the `class` attribute. These types are all designed to make toggling CSS classes on and off easy.

HLive's `ClassBool` is a `map[string]bool` type. The key is a CSS class, and the value enables the class for rendering if true. This allows you to turn a class on and off (e.g. `l.ClassBool{"foo": true, "bar": true, "fizz": true}`). The order of the class names in a single `ClassBool` is NOT respected. If the order of class names is significant, you can add them as separate `ClassBool` elements, and the order will be respected. You can add new `ClassBool` elements with the same class name, and the original `ClassBool` element will be updated.

Even better is `Class`, a string type that converts into a `ClassBool` (e.g. `l.Class("foo bar fizz")`). The order of the class names is respected. Each class can still be turned off individually using a `ClassBool` of the `ClassOff` string type.

`ClassList` and `ClassListOff` are string slices that will enable or disable, respectively, CSS classes (e.g. `l.ClassList{"foo", "bar", "fizz"}`).

### Style Attribute

The HLive implementation of Tag has an optional special way to work with the `style` attribute.

HLive's `Style` is a `map[string]string` type. The key is the CSS style rule, and the value is the value of the rule (e.g. `l.Style{"display": "none"}`). To remove rules, add a `StyleOff` with their names (e.g. `l.StyleOff{"display"}`).

If a value will change, you can use a `StyleLockBox`. It's a `map[string]*l.LockBox[string]`, so you only need to set the `LockBox` to update the style.

The order of the style rules in a single `Style` is NOT respected. If the order of rules is significant, you can add them as separate `Style` elements, and the order will be respected.

## Tag Children

`Tag` has `func GetNodes() *l.NodeGroup`. This returns the children a `Tag` has.

This function is called many times, and not always when it's time to render. Calls to `GetNodes` must be [deterministic](https://en.wikipedia.org/wiki/Deterministic_algorithm). If you've not made a change to the `Tag`, the output is expected to be the same.

This function should not get or change data. For example, no calls to a remote API or database should happen in this function.

## Components

A `Component` wraps a `Tag`. It adds the ability to bind events that primarily happen in the browser to itself.

### EventBinding

An `EventBinding` is a combination of an `EventType` (e.g., click, focus, mouseenter), with a `Component` and an `EventHandler`.

### EventHandler

The `EventHandler` is a `func(ctx context.Context, e Event)` type.

These handlers are where you can fetch data from remote APIs or databases. If that could be slow, use [Async](#async) so that the page keeps working while you wait.

Depending on the `EventType` you'll have data in the `Event` parameter.

- **Fields:** `Value`, `Values`, `Selected`, and `File`.
- **Keyboard:** `Key` is what was typed (e.g. `a`), and `Code` is the physical key (e.g. `KeyA`). `Repeat` is true if the key is being held down.
- **Mouse:** `Mouse` has the button, the position in the window and in the component, and if it was a mouse, pen, or touch. It's set for click, pointer, wheel, and drag events, and is `nil` for the rest.
- **Keyboard and mouse:** `ShiftKey`, `AltKey`, `CtrlKey`, and `MetaKey` (Command on a Mac), to support things like shift-click.

```go
l.C("canvas", l.On("click", func(_ context.Context, e l.Event) {
	if e.ShiftKey {
		removePoint(e.Mouse.OffsetX, e.Mouse.OffsetY)

		return
	}

	addPoint(e.Mouse.OffsetX, e.Mouse.OffsetY)
}))
```

Every event is a message to the server, and normally a render. Avoid events that can happen many times a second, like `pointermove`, `wheel`, and `scroll`. Use CSS, or your own JavaScript, for things like dragging.

### Event Bubbling

In a browser, a click on a button is also a click on everything that the button is inside of. This is called bubbling, and HLive doesn't change it. If two of those have a click binding, both handlers are called, starting with the innermost one. They're two separate events, each with its own render.

It's useful too: a binding on a list will be called for a click on anything in it. Not all events bubble, `focus`, `blur`, and `mouseenter` don't.

### Stop Propagation

Add `l.StopPropagation()` to stop an event from bubbling any further. For example, a delete button in a row that can also be clicked:

```go
l.C("tr", l.On("click", openRow),
	l.T("td", name),
	l.T("td", l.C("button", "Delete", l.StopPropagation(), l.On("click", deleteRow))),
)
```

### Prevent Default

Browsers do things by themselves after an event, like following a link or submitting a form. Add `l.PreventDefault()` to stop that:

```go
l.C("form", l.PreventDefault(), l.On("submit", save),
	// ...
)
```

For both of these:

- It must be on the component that has the event binding. On its own it does nothing, as it's done when HLive handles the event.
- It's for all of the bindings on that component. If you prevent the default on an input with a `keydown` binding, the user can't type in it.
- It does nothing until the browser has connected. If someone submits a form before then, the browser submits it as normal.
- To turn it off again, use `l.PreventDefaultRemove(form)` or `l.StopPropagationRemove(btn)`.

### Share Data, Not Components

Create new components each time your page function is called. If you keep one in a package variable, or anywhere else outside of that function, the same component is on every user's page. It's easy to do by accident, with a header or a menu for example.

- Everyone sees what's put in it, but an event only renders the page that it came from.
- Handlers for different users can run at the same time, so its data needs a lock.
- An `l.OnOnce` is only called once in total, not once for each user.

To show the same thing to everyone, share the data and make a component for each page. Then use [PubSub](hlivekit-pubsub.md) to tell the other pages when it changes:

```go
// Shared by every page
var visitors = l.Box(0)

func home() *l.Page {
	page := l.NewPage()
	// Made for this page
	page.DOM().Body().Add(l.C("div", "Visitors: ", visitors))

	return page
}
```

HLive logs a "component is on more than one page" warning when this happens.

## Node

A Node is something that can be rendered into an HTML tag. For example, a string, `Tag`, or `Component`. An `Attribute` is not a Node, as it can't be rendered to a complete HTML tag.

## Element

An Element is anything associated with a `Tag` or `Component`. This means that, in addition to Nodes, `Attribute` and `EventBinding` are also Elements.

## Groups

A group is several things that you can use as one, without adding a tag around them. Use `l.G` for Nodes:

```go
rows := l.G(l.T("li", "One"), l.T("li", "Two"))
list := l.T("ul", rows)

// Also added to the list
rows.Add(l.T("li", "Three"))
```

Use `l.E` for any Elements, so it can also have Attributes and EventBindings. It's a good way to share behaviour. It's only read when you add it to something, so anything you add to the group later is ignored.

```go
func tooltip(text string, onHover l.EventHandler) *l.ElementGroup {
	return l.E(l.Attrs{"title": text}, l.On("mouseenter", onHover))
}

btn := l.C("button", tooltip("Save your changes", loadPreview), "Save")
```

In both of them, an `l.Box` can still be updated after the group has been added.

## Page

A `Page` is the root element in HLive. There's one for each connected user. If someone has your page open in two browser tabs, that's two pages that don't know about each other. To give them the same data, see [Share Data, Not Components](#share-data-not-components).

`Page` has HTML5 boilerplate pre-defined. This boilerplate also includes HLive's JavaScript.

### HTML vs WebSocket

When a user requests a page, there are two requests. The first is the initial request that generates the page's HTML. The second is to establish a WebSocket connection.

HLive considers the initial HTML to be the Server Side Rendering phase (SSR). This SSR request will not be used when processing WebSocket requests. This render is a good candidate for use in a CDN.

When an HLive SSR page is loaded in a browser, the HLive JavaScript library will kick into action.

The first thing the JavaScript will do is establish a WebSocket connection to the server. This connection is made using the same URL with `?hlive=1` added to it. Due to typical load balancing strategies, the server that HLive establishes a WebSocket connection to may not be the one that generated the SSR page. That's fine, see [More Than One Server](#more-than-one-server).

### Forms and POST Requests

The WebSocket request is a GET, so it doesn't have any form data. If you use the data from a POST in your page, to show an error for example, it's in the HTML but disappears as soon as the browser connects.

Use an event handler for your forms instead, with `l.PreventDefault()` to stop the browser from submitting them. See the [To Do List example](examples-to-do-list.md). If you do need a POST, to set a login cookie for example, redirect afterwards and put an error code in the URL. The WebSocket request has the same URL parameters, so it can show the same error.

## PageSession

When the JavaScript establishes the WebSocket connection, the backend will create a new session and send down the session id to the browser.

A `PageSession` represents a single instance of a `Page`. There will be a single WebSocket connection to a `PageSession` at a time. If it drops, the browser [reconnects](#reconnecting) to the same one.

## Session Loop

Each connected `PageSession` has its own loop, a single goroutine that runs its event handlers and does its rendering. It does one thing at a time:

- Handlers run in the order the browser sent the events, and never overlap. A handler sees everything the one before it did.
- A slow handler holds up that user's other events and renders. It doesn't hold up other users.
- State that belongs to one page, and is only used in its handlers, doesn't need a lock. State that's shared between users, or used in your own goroutines, still does.

If a handler is still running after a second, HLive logs a "slow handler" warning with the handler's name and where to find it. To fix it, move the slow part to [Async](#async).

### When a Render Happens

You can call `hlive.Render` and `hlive.RenderComponent` from anywhere that has the session's context. They never wait for a render that's already running. When the render happens depends on where you call them:

- **In an event handler:** straight away, so you can show a loading message part way through.
- **Anywhere else:** soon after, when the loop is free. This includes your own goroutines, `Mount`, and another user's session. If you ask for several renders before then, they may be done as one.

### Panics

A panic in an event handler, or while rendering, ends that session. We can't know what state the page was left in, so it's not safe to carry on. The user is told that they've been disconnected, with a button to reload the page. Everyone else is unaffected. The panic and its stack trace are logged to `hlive.Logger`.

> HLive can't catch a panic in a goroutine you start with `go`. Like in any Go program, it will stop the whole server. Work started with `hlive.Async` is protected.

### The Session's Context

The context passed to your handlers, and to `Mount`, is cancelled when the session ends. Use it to stop any goroutines you start for the page. The one from `Mount` is also cancelled when that [component leaves the page](#when-a-component-is-unmounted). If you have work that must finish after the user has gone, give it a context of its own, with `context.WithoutCancel` for example.

### Ending a Session

When the browser disconnects, the session is kept for a short time so that it can [reconnect](#reconnecting). If it doesn't, the session is ended. The default is 5 seconds, and you can change it with `DisconnectTimeout` on the [PageSessionStore](#pagesessionstore). You can also end a session yourself with the store's `Delete` function. It then happens in this order:

1. The session's context is cancelled, to stop your handlers and goroutines.
2. If an event handler is running, we wait for it to finish.
3. `Unmount` is called on each component that's still on the page.
4. The page's `HookCloseAdd` hooks are called, and then its `HookUnmountAdd` hooks.

Each session cleans up after itself, so a slow `Unmount` doesn't hold up any others. After a panic, cleanup starts straight away.

> If a handler ignores its context and never finishes, `Unmount` is never called. Pass the context on to anything that could wait, such as a database query.

## Reconnecting

Connections drop, for example when a phone changes from Wi-Fi to mobile data. The browser reconnects by itself, and carries on with the same `PageSession`. Anything that either side sent in the meantime is sent again, and nothing is done twice. You don't need to do anything to turn this on.

Most of the time the user won't notice. If it takes longer than half a second, the page is covered with a "Reconnecting…" message until it's back.

### When the Session Has Gone

A session can't be resumed if the browser was away for longer than the [`DisconnectTimeout`](#ending-a-session), if the server was restarted, or if the browser missed more than about 1 MB of changes. The browser then reloads the page by itself:

- The user gets a new `Page`, so anything you only kept in your components is lost. Save what matters somewhere else, such as a database.
- What the user typed is put back, if the field has an `id` or a `name`. Passwords, card details, files, and fields with `autocomplete="off"` are left empty.
- It won't reload twice within 10 seconds, in case the reload isn't helping. The user is given a button to reload the page instead.

The user is also given the button if their session ended because of a [panic](#panics), or they sent a message that's over the [maximum size](#maximum-message-size), as the same thing could happen again.

A longer timeout gives users more time to come back, but each session uses memory while it waits, and counts towards your `SessionLimit`:

```go
ps := l.NewPageServer(home)
ps.Sessions.DisconnectTimeout = 30 * time.Second
```

### Changing the Message

The cover has the ID `hlive-disconnected`. Its `data-state` is `reconnecting`, or `failed` when the user has to reload the page. The default look is set with inline styles, so you need `!important` to change it:

```css
#hlive-disconnected {
	background: rgba(255, 255, 255, 0.8) !important;
}

#hlive-disconnected[data-state="failed"] > div {
	background: #b00020 !important;
	color: #fff !important;
}
```

To change the words, add a script to the page's head:

```go
page.DOM().Head().Add(l.T("script", l.HTML(`
	hlive.text.reconnecting = "Hold on, we're getting you back…";
	hlive.text.failed = "We lost the connection.";
	hlive.text.reload = "Try again";
`)))
```

The browser keeps trying for as long as the page is open. Set `hlive.reconnectLimit` in the same script if you want it to give up after a number of tries.

### Render the Same HTML Each Time

Your page is made once for the HTML request, and again for the WebSocket. If they're different, HLive's changes would be made in the wrong place. To prevent that, the browser sends a hash of the page it has. If it doesn't match, the server sends the whole page again.

That's what you want after you've deployed a new version, or if the page came from a CDN and is out of date. But if your page is never the same twice, because it has the current time or a random value in it, then it's sent again every time it's loaded. HLive logs "the page has changed" to `hlive.LoggerDev` when it does this. To fix it, set those values in [`Mount`](#lifecycle), as that isn't called for the HTML request.

### More Than One Server

You can run HLive on several servers behind a load balancer, and you don't need sticky sessions. The HTML and the WebSocket can come from different servers. Once it's connected, a WebSocket stays on the same server.

A session is kept in the memory of one server. If a dropped connection comes back to a different one, the page is reloaded, as [above](#when-the-session-has-gone). Sticky sessions make that less likely, so they're worth turning on if it's easy to do. They don't help when a server is replaced, so don't rely on them to keep a user's data.

## PageServer

The `PageServer` is what handles incoming HTTP requests. It's an `http.Handler`, so it can be used in your router of choice. When `PageServer` receives a request, if the request has the `hlive=1` query parameter, it will start the WebSocket flow. It will create a new instance of your `Page`, then make a new `PageSession`. Finally, it will pass the request to `Page`'s `ServeWS` function.

If not, then it will create a new `Page`, generate a complete SSR page render, return that, and discard that `Page`.

### Maximum Message Size

A browser can send messages of up to 32 MB. If it sends a larger one it's disconnected, and a warning is logged. A file upload is a single message, so this also limits the size of those. Set `MaxMessageSize` to change the limit, or to 0 to remove it:

```go
ps := l.NewPageServer(home)
ps.MaxMessageSize = 100 * 1024 * 1024 // 100 MB

http.Handle("/", ps)
```

The limit is for each message, and a session can have many of them waiting for a slow event handler. On a public site, use the smallest limit that works for you. If your page has a file upload, check the file's size before you start it, so that you can show the user a message instead of disconnecting them. The [File Upload example](examples-file-upload.md) does this.

To make what's sent to the browser smaller, see [Compression](#compression).

## Using the Request

Your page function doesn't have any parameters. To use something from the request, like the path or a cookie, make the `PageServer` in your own handler:

```go
// Shared by every request, so that a dropped connection can be resumed
sessions := l.NewPageSessionStore()

http.HandleFunc("/products/{id}", func(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	ps := l.NewPageServerWithSessionStore(func() *l.Page {
		return product(id)
	}, sessions)

	ps.ServeHTTP(w, r)
})
```

This runs for both of the [requests that are made for a page](#html-vs-websocket). The path, query parameters, and cookies are the same in both, so you'll make the same page.

Copy the values you need, instead of using the request in your event handlers. They're from when the browser connected, and aren't updated if it [reconnects](#reconnecting). If a user's access can be taken away while they have the page open, check it again in your event handlers.

### Using the Response

You can only change the response to the first request, the one for the HTML. Set any cookies, headers, or status code before you call `ServeHTTP`. For example, to use a 404 status when there's no product:

```go
ps.Compress = found

// Not for the WebSocket request
if !found && r.URL.Query().Get("hlive") == "" {
	w.WriteHeader(http.StatusNotFound)
}

ps.ServeHTTP(w, r)
```

- On the WebSocket request, cookies and headers are ignored. Calling `WriteHeader` stops the browser from connecting.
- Turn off [`Compress`](#compression) if you call `WriteHeader`. It's too late to tell the browser that the page is compressed, so it would show the compressed data.
- There's no response in an event handler. To set a cookie, [redirect](hlivekit-redirect.md) the browser to a normal HTTP handler that sets it.

## Middleware

It's possible to wrap `PageServer` in middleware. You can add data to the context as normal. The context will be passed to your `Component`'s `Mount` function if it has one.

When a browser [reconnects](#reconnecting), that request goes through your middleware too, but the session keeps the context it started with.

## PageSessionStore

To manage all of its `PageSession`s, `PageServer` uses a `PageSessionStore`. By default, each page gets its own `PageSessionStore`, but it's recommended that you have a single `PageSessionStore` that's shared by all your `Page`s on a server.

`PageSessionStore` can control the number of active `PageSession`s you have at one time. This control can prevent your servers from becoming overloaded. Once the `PageSession` limit is reached, `PageSessionStore` will make incoming WebSocket requests wait for an existing connection to disconnect.

## HTTP vs WebSocket Render

`Mount` is not called on SSR requests but is called on WebSocket requests.

## Tree and Tree Copy

Tree describes a Node and all its child Nodes.

Tree copy is a critical process that takes your `Page`'s Tree and makes a simplified clone of it. Once done, the only elements in the cloned Tree are `Tag`s and `Attribute`s.

## WebSocket Render and Tree Diffing

When it's time to do a WebSocket render, no HTML is rendered. (1) What happens is a new Tree Copy is created from the `Page`. This Tree is compared to the Tree that should be in the browser. The differences are calculated, and instructions are sent to the browser on updating its DOM with the new Tree.

> **(1)** except Attributes, but that's just a convenient data format.

## First WebSocket Render

When a WebSocket connection is successfully established, we need to do 2 `Page` renders. The first is to duplicate what should be in the browser. This render will create a Tree Copy as if it were going to be an SSR render. This Tree is then set as the "current" Tree. Then a WebSocket Tree Copy is made. The HTML already has the IDs and event bindings, so they don't need to be sent. Each `Component` in the Tree that implements `Mounter` will be called with the context, meaning the Tree may also have more detail based on any data fetched. This render will then be diffed against the "current" Tree, and the diff instructions sent to the browser like normal.

If the first of those renders isn't the same as the page the browser has, all of it is sent again. See [Render the Same HTML Each Time](#render-the-same-html-each-time).

For an initial, successful `Page` load, there will be 3 renders: 2 HTML renders and a WebSocket render.

## AutoRender and Manual Render

By default, HLive's `Component` will do a render every time an `EventBinding` is triggered.

This behaviour can be turned off on a `Component` by setting `AutoRender` to `false`.

If you set `AutoRender` to `false` you can manually trigger a WebSocket render by calling `hlive.Render(ctx context.Context)` with the context passed to your handler. See [When a Render Happens](#when-a-render-happens) for what to expect when calling it from somewhere else.

## Local Render

If you want to render only a single `Component` and not the whole page, you can call `hlive.RenderComponent(ctx context.Context, comp Componenter)`. You will also want to set any relevant `Component`s to `AutoRender` `false`.

This is faster on a large page, but it's easy to forget something else that needed to change. See [Performance](#performance) for when it's worth it.

## Async and Do

These are for when an event handler isn't the right place to do the work. `Async` is for slow work, and `Do` is for changing a page from outside of its [session loop](#session-loop). To see them both running, try the [Background Work example](examples-background-work.md).

### Async

`hlive.Async` takes two functions. The first does the slow work in a new goroutine, so the page keeps working. The second is given what the first returned. It runs on the session loop, so that's where you change the page. The page is rendered when it finishes.

```go
Button("Load", l.On("click", func(ctx context.Context, _ l.Event) {
	// Rendered when this handler returns
	status.Set("Loading...")

	l.Async(ctx,
		// Runs in the background, don't change the page here
		func(ctx context.Context) ([]Story, error) {
			ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
			defer cancel()

			return db.Stories(ctx)
		},
		// Runs on the session loop, change the page here
		func(_ context.Context, stories []Story, err error) {
			if err != nil {
				status.Set("Sorry, we couldn't load the stories")

				return
			}

			status.Set(fmt.Sprintf("Found %d stories", len(stories)))
		},
	)
}))
```

- If the user leaves, the context given to the first function is cancelled and the second function is never run.
- A panic in the first function is logged, and passed to the second as an `hlive.ErrAsyncPanic` error. The session carries on.
- The second function is like an event handler. If it's slow it holds up the page, and if it panics the session ends.
- The user can click again while the work is running. If that's a problem, disable the button with [Preempt Disable](hlivekit-preempt-disable.md), or ignore the click.

### Do

`hlive.Do` runs a function on the session loop, and then renders the page. Use it to change a page from your own goroutine, or from another user's session. It never runs at the same time as one of the page's event handlers.

```go
clock.SetMount(func(ctx context.Context) {
	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done(): // The clock was removed, or the user has gone
				return
			case now := <-ticker.C:
				l.Do(ctx, func(context.Context) {
					text.Set(now.Format(time.TimeOnly))
				})
			}
		}
	}()
})
```

- `Do` doesn't wait for your function to run. If you call it in an event handler, your function is run after the handler has finished.
- Functions are run in the order they were added. If several are waiting they share a single render.
- The context decides which session is used. To change another user's page, keep the context from that page's `Mount`.
- If the session has ended, your function is never run.

> **Large pages:** `Do` and `Async` render the whole page. If you have a very large page that changes often, like our [10,000 Clickers](https://hlive.thefam.uk/demos/clickers) demo, a [Local Render](#local-render) is cheaper.

## Differ

`Differ` is HLive's tree-diffing engine. Its entry point, `Trees(selector, path string, oldNode, newNode any) ([]Diff, error)`, walks an "old" tree (what the browser currently has) and a "new" tree (the latest render) in lockstep and returns a flat list of `Diff` values describing how to turn one into the other.

Each `Diff` has a `Root` (`"doc"` for the whole page, or a component's element ID for a scoped diff), a `Path` of child indexes locating the node under that root, a `Type` (`DiffCreate`, `DiffUpdate`, `DiffDelete`, or `DiffMove`), and a payload describing what changed: a `Tag`, `Text`, `Attribute`, or `HTML` value. A move has an `Index` instead, the node's new position among its siblings.

Where both sides have the same kind of node, the comparison goes type-specific: strings and `HTML` values are compared directly, tags are diffed attribute-by-attribute and then recursed into child-by-child, and a tag carrying an ID attribute resets the diff's root to that component so its descendants are addressed relative to the component, not the page. This is what lets a component's subtree be patched independently of the rest of the page.

The resulting `[]Diff` is serialized to a wire message and sent down the WebSocket, where HLive's client-side JavaScript applies each instruction directly to the real DOM.

### Lists

How the children of a tag are compared depends on what they are:

- **Components** are matched by their ID. If you add, remove, or reorder them, only those changes are sent. A component that moves keeps its element in the browser, along with its focus and anything that's been typed into it.
- **Everything else** is matched by its position. If you add a plain tag to the start of a list, every one after it looks like it has changed, and will be updated. Typed text stays in the same position, so it can end up in the wrong row.

So if a list can change, make its rows components. A component is given its ID when it's first rendered, so you need to keep it and use it again. If you create new ones for each render they'll have new IDs, and can only be matched by position.

```go
// Good: each row is made once and kept
row := l.C("tr", l.T("td", name))
rows = append([]any{row}, rows...)
table.Set(l.G(rows...))

// Not as good: every row is a new component each time
table.Set(l.G(makeRows(names)...))
```

A [ComponentList](hlivekit-component-list.md) does this for you. To see it working, try the [Sortable List example](examples-sortable-list.md).

## Performance

Every render checks the whole page against what the browser has, and copies only what's different. That's fast enough to ignore for most pages: a small change to a page with 1,000 components takes well under a millisecond, and changing all of them takes a few. If you have a large page, or a lot of users, these make the most difference.

### Reuse Components

A new component gets a new ID, and new IDs for its event bindings. If you make new components to show different data in the same place, such as the next page of a table with clickable cells, all of those are sent along with the text. Make the components once, and change what's in them:

```go
// Made once, and used for every page of the table
name := l.NewLockBox("")
cell := l.C("td", name, l.On("click", edit))

// Only the text is sent to the browser
name.Set(people[i].Name)
```

For a table of 1,000 clickable cells, that's a third of the changes, a quarter of the data, and less than half the time on the server. Plain tags don't have an ID, so there's nothing to gain from keeping those.

If a row has things that only the browser knows, like text that's been typed into it, then it needs to stay with its data. Use a component for each row, as in [Lists](#lists).

### Render Less

The whole page is rendered after every event, even if nothing changed. For an event that happens often, like `input`, turn off [`AutoRender`](#autorender-and-manual-render) if there's nothing to show. If there is, a [local render](#local-render) of a small component is much faster than rendering a large page around it.

### Compression

Pages and large messages are often less than a fifth of the size when compressed. That can save more time than everything else here for a user with a slow connection. It's off by default:

```go
ps := l.NewPageServer(home)
ps.Compress = true

http.Handle("/", ps)
```

`Compress` covers the page's HTML and the WebSocket messages. If you have a proxy that already compresses HTML, you can turn it on for only the messages:

```go
ps.Upgrader.EnableCompression = true
```

If you set the status code yourself, leave `Compress` off for that response. See [Using the Response](#using-the-response).

> Don't compress a page that has a secret on it, like a CSRF token, along with text that someone else can choose. The size of the compressed data can be used to guess the secret. This is known as the BREACH attack.

The [Data Table demo](https://hlive.thefam.uk/demos/data-table) puts these into practice.

## Render

`Renderer` is the piece that turns a tree of Nodes into HTML bytes. Its `HTML(w io.Writer, el any) error` method writes the opening tag, renders each Attribute (HTML-escaping values by default), recurses into the tag's children unless it's Void, and writes the closing tag. It has no diffing logic of its own — it only knows how to serialize whatever Node tree it's handed.

The walk that builds that tree lives one layer up, in a `Pipeline` of `PipelineProcessor` stages. `Page` keeps two pipelines: an SSR pipeline that ends by calling `Renderer` to produce the HTML response for a plain HTTP request, and a diff pipeline that produces an in-memory tree (no HTML writing at all) for the `Differ` to compare against what the browser already has.

The package-level `Render(ctx)` and `RenderComponent(ctx, comp)` functions are thin wrappers: they pull a render function out of the context and call it. `Page` installs those functions when a WebSocket connection is established, so calling either from inside an event handler runs the diff pipeline, diffs the result, and pushes the resulting Diffs down the WebSocket — for the whole page, or scoped to a single component. Called from anywhere else, they leave the render for the [session loop](#session-loop) to do.

## HTML Type

HLive's `HTML` type is a special `string` type that will render what you've set, unescaped. One rule is that the HTML in `HTML` must have a single root node.

## JavaScript

The goal of HLive is to not require the developer to write any JavaScript. As such, we have unique solutions for things like giving fields focus.

If you do need some, a [plugin](plugins.md) is the best way to add it.

HLive's own JavaScript is part of the page's HTML, and not a separate file. The page can connect without waiting for another request, and the script is always the right version for the server that sent it. If you have a Content Security Policy, it needs to allow inline scripts.

Nothing is preventing you from adding your own JavaScript. If JavaScript changes the DOM in the browser, you could cause HLive's diffing to stop working. This is also [true in libraries like ReactJS](https://reactjs.org/docs/integrating-with-other-libraries.html#integrating-with-dom-manipulation-plugins).

## Virtual DOM, Browser DOM

HLive is blind to the actual state of the browser's DOM. It assumes that it's what it has set it to.

This includes what the user has entered in a field. If you set a field to the value that the server already has, nothing is sent, even if the user has changed it. To clear or reset a field, use [Reset Field](hlivekit-reset-field.md).

## Initial Sync

A field can have a value that the server doesn't know about, before the browser has connected. The user may have started typing, or the browser may have kept what was there before the page was reloaded, as Firefox does.

Once it's connected, the browser sends those values to your event handlers, as if the user had just entered them. It's only done for a field with a binding for `input`, `change`, `keyup`, `keydown`, or `keypress`. Without one of those, the server won't know what's in the field.

Use `IsInitial` if your handler needs to know. You should keep the value, but it's not a good time to do something that the user would notice:

```go
Input(Type("text"), l.On("input", func(ctx context.Context, e l.Event) {
	search.Set(e.Value)

	if !e.IsInitial {
		showSuggestions(ctx)
	}
}))
```

It doesn't always mean that there was a change. A `select`, a range with no value set, and a `textarea` that has text are always sent. There's an [Initial Sync example](examples-initial-sync.md) with every type of field.

## Lifecycle

A `Component` can opt into two small interfaces: `Mounter`, with `Mount(ctx context.Context)`, and `Unmounter`, with `Unmount(ctx context.Context)`. A `ComponentMountable` (created with `l.CM`) gives you both, wired up through `SetMount` and `SetUnmount`.

These hooks are only triggered by the diff pipeline, never by the plain SSR pipeline. `Mount` is called the first time a component is seen in that pipeline, which is also when it's given its element ID. It isn't called again for as long as the component stays on the page, no matter how many renders follow.

This is why a fresh page load does three renders in total, as described under [First WebSocket Render](#first-websocket-render): the initial HTTP response is one SSR render with no `Mount` calls. When the WebSocket then connects, `Page` does a second SSR render (discarding the HTML) just to record a baseline of what the browser already has, then a diff-pipeline render — the third render — where every component's `Mount` actually fires for the first time.

### When a Component is Unmounted

`Unmount` is called once for each `Mount`:

- **When the component leaves the page:** straight after the render that removed it. Moving it to another part of the page in a single render doesn't count.
- **When the session ends:** for every component that's still on the page. See [Ending a Session](#ending-a-session) for the full order.

The context that was passed to `Mount` is cancelled first, so a goroutine you started there can watch `ctx.Done()` to know when to stop. The context passed to `Unmount` isn't cancelled, so you can use it to save something. Children are unmounted before their parents. A panic is logged, and the other components are still unmounted.

A component's event bindings are dropped when it leaves the page. If an event was already on its way from the browser, it's ignored.

### Mounting Again

You can remove a component and add it back later. It keeps its element ID and content, and `Mount` is called again. Make sure that your `Mount` replaces content instead of only adding to it, or it will be there twice:

```go
rows := hlivekit.List("tbody")

table := l.CM("table", rows)
table.SetMount(func(ctx context.Context) {
	// Start again, we may have been mounted before
	rows.RemoveAllItems()

	for _, name := range fetchNames(ctx) {
		rows.AddItem(l.CM("tr", l.T("td", name)))
	}
})
```

If you only want to hide a component for a while, use CSS. It will stay mounted.

### Changing Other Parts of the Page

`Mount` is called in the middle of a render, when HLive gets to that component. It hasn't looked at the component's content yet, so you can change that and it will be shown. The same is true for anything after it on the page.

HLive has already finished with anything before it on the page. If you change that, it won't be shown until the next render, which could be when the user next does something. Ask for another render to show it straight away:

```go
total := l.Box("")

table := l.CM("table", rows)
table.SetMount(func(ctx context.Context) {
	orders := fetchOrders(ctx)
	addRows(rows, orders)

	// This is above the table, so we've missed it
	total.Set(fmt.Sprintf("%d orders", len(orders)))
	l.Render(ctx)
})

page.DOM().Body().Add(l.T("h1", total), table)
```

It's safe to call `Render` here. It's done after the current one has finished, and doesn't call `Mount` again.

### Page Hooks

These are for code that's about the whole page and not one component. Add them in your page function. They're only called for a connected browser, not when making the HTML.

- `HookBeforeMountAdd`: the browser has connected. It's before the first render, so nothing has been mounted.
- `HookMountAdd`: the first render has been sent, and the browser is ready for events.
- `HookBeforeEventAdd`: before each event handler. It can change the context and the event that the handler is given.
- `HookAfterRenderAdd`: after each render, with what was changed. That could be nothing.
- `HookCloseAdd`: the session has ended, and all of the components have been unmounted. The context isn't cancelled, so use this one to save something.
- `HookUnmountAdd`: the last to be called. Its context has already been cancelled.

```go
page.HookBeforeEventAdd(func(ctx context.Context, e l.Event) (context.Context, l.Event) {
	// Every handler on the page can use this
	return context.WithValue(ctx, requestIDKey, newRequestID()), e
})
```

Hooks are called in the order you added them. They're part of the [session loop](#session-loop), so a slow one holds up the page.
