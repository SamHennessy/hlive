<!-- Generated from the hlivedocs pages by `make docs` in hlivedocs. Don't edit. -->

# Plugins

Add your own JavaScript to HLive, and use it from Go as an attribute.

## Attribute Plugins

Some things can only be done in the browser. A plugin is an attribute that brings the JavaScript it needs. You add it to a tag like any other attribute, and the script is only on pages that use it. Most of [HLiveKit](hlivekit.md) is made this way, so check there first.

To make one, implement `hlive.AttributePluginer`. It's an `Attributer` with two more functions:

- `InitializeSSR(page *Page)` is called when the page is made into HTML.
- `Initialize(page *Page)` is called when it's rendered for a connected browser.

Each is called once for each page, the first time that the attribute's name is seen. If it's on ten buttons, that's still only once. You need both, as the attribute could be added after the page has loaded.

## The Preempt Pattern

A click has to go to the server and back before the user sees a change. A preempt makes the change in the browser first, before the event is sent. HLiveKit's [Preempt Disable](hlivekit-preempt-disable.md) does this to stop a button from being clicked twice.

This plugin adds a `busy` CSS class to a button as soon as it's clicked:

```go
const busyJS = `
if (!hlive.beforeSendEvent.has("busy")) {
	hlive.beforeSendEvent.set("busy", (e, msg) => {
		if (e.currentTarget.hasAttribute("data-busy")) {
			e.currentTarget.classList.add("busy");
		}

		return msg;
	});
}`

type busyAttribute struct {
	*l.Attribute

	added bool
}

// Busy adds the busy class in the browser, without waiting for the server.
func Busy() l.Attributer {
	return &busyAttribute{Attribute: l.NewAttribute("data-busy", "")}
}

func (a *busyAttribute) InitializeSSR(page *l.Page) {
	a.added = true
	page.DOM().Head().Add(l.T("script", l.HTML(busyJS)))
}

func (a *busyAttribute) Initialize(page *l.Page) {
	// It could already be in the HTML
	if !a.added {
		page.DOM().Head().Add(l.T("script", l.HTML(busyJS)))
	}
}
```

HLive doesn't know that the browser has changed. Make the same change in your handler, or it won't have anything to undo later:

```go
btn := l.C("button", Busy(), "Save")

btn.Add(l.On("click", func(ctx context.Context, _ l.Event) {
	// The browser has already done this, now HLive knows about it
	btn.Add(l.Class("busy"))

	l.Async(ctx, save, func(_ context.Context, _ int, err error) {
		btn.Add(l.ClassOff("busy"))
	})
}))
```

Only do this for things that will always happen. If the server might say no, the user will see it change and then change back.

## JavaScript Hooks

Each of these is a `Map`. Add your function with `set`, using a name that no other plugin will use.

- `beforeSendEvent`: `(event, message)`. An event is about to be sent. You must return the message. To send more data, set `message.e` to an object of strings. Your handler gets it in `Event.Extra`.
- `beforeProcessMessage`: `(line)`. Called for each line of a message from the server. Return the line, or an empty string to ignore it. See [Reading the Messages](debugging.md).
- `afterMessage`: no parameters. All of a message has been processed, so the page is up to date. It's called often, so make it quick.
- `beforeRemoveEventHandlers` and `afterRemoveEventHandlers`: `(element)`. An element was removed, or its event bindings changed. They're not called for the elements inside of it.

### Finding Your Elements

Searching the whole page after every message is slow when the page is large. `hlive.track` keeps a list of the elements that match a selector, and only looks at what each message changed. This is all of the JavaScript for [HLiveKit's scroll top](hlivekit-scroll.md):

```javascript
if (!hlive.afterMessage.has("hscrollTop")) {
	const scrolled = hlive.track("[data-scrollTop]");

	hlive.afterMessage.set("hscrollTop", () => {
		scrolled().forEach((el) => {
			el.scrollTop = Number(el.getAttribute("data-scrollTop"));
		});
	});
}
```

- Call `track` once, and the function that it returns once in each `afterMessage`. It would miss changes if it was only called sometimes.
- The selector can only be about the element's own attributes, like `[data-example]`. Something like `.open [data-example]` won't notice when the parent changes.

Your script can read the page, and change things that HLive doesn't know about, like focus and scrolling. If it adds, removes, or moves nodes, HLive won't be able to find the right place for its changes.

## On the Server

A plugin is given the `Page`, so it can do more than add a script:

- [Page hooks](concepts.md) run your code when the page connects, for each event, after each render, and when the user leaves.
- The [pipelines](concepts.md) let you look at, or change, each part of the page as it's rendered. Add a `PipelineProcessor` to `page.PipelineSSR()` for the HTML, and `page.PipelineDiff()` for a connected browser. [PubSub](hlivekit-pubsub.md) uses this to find the components that want messages. It runs for every render, so it can make your page slower.
