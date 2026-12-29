<!-- Generated from the hlivedocs pages by `make docs` in hlivedocs. Don't edit. -->

# Debugging

How to see what HLive is doing, in the server's logs and in the browser.

## Logging

HLive uses Go's `log/slog`. There are three loggers, and you can replace any of them:

- `hlive.LoggerDev` tells you about mistakes in your code: a value that can't be added to a page, a slow event handler, or a component that's on more than one page. Look here first. It's written to stderr as text.
- `hlive.Logger` is for problems while running, like a panic, or a connection that was refused. Keep this one in production. It's written to stderr as JSON.
- Each page has its own logger, for the details of what that page is doing. It's off until you set it.

To see everything for one page, including each message sent to the browser, use HLive's trace level:

```go
logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
	Level: l.LevelTrace, // Lower than slog.LevelDebug, there's a lot of it
}))

page := l.NewPage()
page.SetLogger(logger)
```

Those messages have the data that's on the page, so don't leave this on in production. To add something to all of a page's logs, like a user ID, pass it `logger.With(...)`.

The global loggers are used by every session. Set them once, before you start the server:

```go
func main() {
	l.Logger = logger
	l.LoggerDev = slog.New(slog.DiscardHandler) // Not needed in production

	http.Handle("/", l.NewPageServer(home))
	// ...
}
```

## A Running App

To see what each session is doing, along with the runtime and your logs, add the [observer](observer.md) dashboard.

## In the Browser

Open your browser's developer tools. These are the places to look:

- **Elements:** a component has its ID in `hid`, and its event bindings in `hon`. If there's no `hon`, the browser won't send any events for it.
- **Network:** find the WebSocket request, it has `hlive=1` in its URL. Its messages are everything that's sent in both directions. If there's nothing when you click, the problem is in the browser. If the click is sent but nothing comes back, look at your handler.
- **Console:** HLive's script is available as `hlive`. `hlive.ready` is true once the page is connected and can send events.

### Reading the Messages

A change to the page has six parts, separated by `|`:

```
d|u|5|>0|t|Clicks: 1
```

1. `d` for a change to the page. `s` is about the session, and `r` about the connection.
2. Create (`c`), update (`u`), delete (`d`), or move (`m`).
3. The ID of the component to start from, or `doc` for the whole page.
4. How to get to the node from there. `>0>2` is the third child of the first child.
5. Text (`t`), HTML (`h`), an attribute (`a`), or the new position (`i`). It's empty when deleting a node.
6. The content. A line break is sent as `\n`, and a backslash as `\\`.

To see them in the console as they arrive, add this to your page while you're developing:

```go
page.DOM().Head().Add(l.T("script", l.HTML(`
	hlive.debug = true;
	hlive.beforeProcessMessage.set("log", (msg) => {
		console.log(msg);

		return msg;
	});
`)))
```

`hlive.debug` shows HLive's own log messages in the console, like when it connects or can't find a node. They're also sent to the server, and are in the page's log as "ws log".

## Common Problems

- **The change is in the wrong place, or "child not found" is logged.** The browser's page isn't the same as the server's. It's usually [invalid HTML](known-issues.md), or a script or browser extension that changed the page.
- **The value changed but the page didn't.** Check that you added the `l.Box` to the page, and not the value from it. If it was changed outside of an event handler, use [`hlive.Do`](concepts.md). If it was changed in `Mount`, see [Changing Other Parts of the Page](concepts.md).
- **A field still has the user's text in it.** Use [Reset Field](hlivekit-reset-field.md).
- **The page jumps, or loses what was typed, just after it loads.** It's a different page each time it's made. See [Render the Same HTML Each Time](concepts.md).
- **The page stops responding for a while.** Look for "slow handler" in the logs, and use [`hlive.Async`](concepts.md) for the slow part.
- **"You've been disconnected" is shown straight away.** There was probably a panic. It's in the logs, with a stack trace.
- **"Reconnecting…" is shown soon after the page loads.** The browser can't connect. Look for "websocket refused" in the logs. If it says "request origin not allowed", see [If You Use a Proxy](security.md). If it says "'upgrade' token not found", you have a proxy that isn't passing on WebSockets.
