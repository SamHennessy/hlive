# Running it for real users

- **Dropped connections are resumed.** The browser reconnects to the same session and
  nothing sent by either side is lost. It has `PageSessionStore.DisconnectTimeout`
  (5 seconds by default) to do that. After that, or if the server was restarted, the
  page is reloaded with a **new** `Page`: what the user typed into fields with an `id`
  or `name` is kept (not passwords), but your Go state isn't. Save anything that
  matters. After a panic the user gets a reload button instead. Style the message with
  `#hlive-disconnected` and its `data-state` (`reconnecting` or `failed`).
- **Watch it with the observer.** `hliveobserver.New` is a dashboard of sessions, the Go
  runtime, goroutines, logs, and traffic. It has no login, so put your own in front of it.
  It's read only unless `Config.Actions` is set.
- **More than one server works without sticky sessions.** The page and its WebSocket
  can be served by different servers. Sticky sessions only help a dropped connection to
  resume; if it reaches a different server the page is reloaded, as above. They don't
  help when a server is replaced, so don't rely on them to keep state. `PubSub` is in
  memory, so it only reaches users on the same server.
- **Messages from the browser have a size limit.** It's 32 MB by default, and a
  browser that sends more is disconnected. A file upload is one message, so set
  `MaxMessageSize` on the `PageServer` to allow larger files (or fewer). Check
  `e.File.Size` in a `change` handler first, to show a message instead.
- **Turn on compression for remote users.** Set `Compress` on the `PageServer`, and pages
  and large messages are often a sixth of the size. It's off by default. Don't use it on
  pages that have a secret (such as a CSRF token) along with text that someone else can
  choose, as the size can be used to guess the secret. If a proxy already compresses
  pages, set `Upgrader.EnableCompression` instead, for just the messages.
