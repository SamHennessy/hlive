# Debugging

- **See a running app** with the `hliveobserver` dashboard: each session's state, running
  handler, and waiting messages, plus goroutines, logs, and traffic. See
  `hlive-docs/references/observer.md`. `PageSessionStore.Snapshot()` has the session numbers.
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
