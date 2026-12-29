<!-- Generated from the hlivedocs pages by `make docs` in hlivedocs. Don't edit. -->

# Observer

A dashboard that shows what a running HLive app is doing: its sessions, the Go runtime, goroutines, logs, and traffic.

## Keep It Private

The observer shows stack traces, your logs, the paths that people are visiting, and what your program was built from. **Put it behind a login, or only listen on an address that the public can't reach.** It doesn't have a login of its own.

Session IDs are never shown, only the first 8 characters. It can't change anything unless you turn on `Actions`.

## Add It to Your App

The observer is the `hliveobserver` package, which is part of HLive, so there's nothing extra to install. It works with web apps that use a `PageServer`, not with Wails apps.

```bash
go get github.com/SamHennessy/hlive@latest
```

There are three things to do: collect your logs, record your HTTP requests, and mount the dashboard with the `Sessions` of your `PageServer`.

```go
func main() {
	// 1. Keep recent logs, and still write them to stderr
	logs := hliveobserver.NewLogBuffer(500)
	handler := logs.Wrap(slog.NewTextHandler(os.Stderr, nil))
	// Your app's logs
	slog.SetDefault(slog.New(handler))
	// HLive's: panics, and mistakes like slow event handlers
	l.Logger = slog.New(handler)
	l.LoggerDev = slog.New(handler)

	// 2. Record HTTP requests
	traffic := hliveobserver.NewTraffic(200)

	// 3. Mount the dashboard
	home := l.NewPageServer(homePage)

	mux := http.NewServeMux()
	mux.Handle("/", home)
	observer := hliveobserver.New(context.Background(), hliveobserver.Config{
		Sessions: []hliveobserver.Sessions{
			{Name: "app", Store: home.Sessions},
		},
		Logs:    logs,
		Traffic: traffic,
	})
	mux.Handle("/debug/hlive/", requireAdmin(observer))

	// Around the router, to group requests by route
	log.Fatal(http.ListenAndServe(":3000", traffic.Middleware(mux)))
}
```

Then open `/debug/hlive/`. You can use any path, as long as it ends with a slash. `requireAdmin` is yours to write, see below.

## Choose Who Can Get In

### Use Your Own Login

Wrap the handler with the check that your app already has for administrators.

```go
func requireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// isAdmin is your own check of who's logged in
		if !isAdmin(r) {
			http.NotFound(w, r)

			return
		}

		next.ServeHTTP(w, r)
	})
}
```

The check also runs when the dashboard opens its WebSocket. A browser sends cookies with that, but your code can't add other headers to it, so use a cookie.

### Or Use a Private Address

If your app doesn't have a login, serve the dashboard on an address that only the server itself can reach. Do this instead of adding it to your app's router, so remove that line.

```go
admin := http.NewServeMux()
admin.Handle("/debug/hlive/", observer) // what hliveobserver.New returned

go func() {
	log.Println(http.ListenAndServe("localhost:3001", admin))
}()
```

From your computer, make a tunnel to the server, then open `http://localhost:3001/debug/hlive/`.

```bash
ssh -L 3001:localhost:3001 you@your-server
```

## Settings

Everything in `Config` is optional.

- `Sessions`: the session stores to show, each with a name.
- `Logs` and `Traffic`: without them, those parts of the dashboard are empty.
- `Actions`: allow changes, see [Actions](#actions). Off by default.
- `Title`: the dashboard's heading.
- `Links`: links at the top, back to your app for example.
- `SampleInterval`: how often memory and the like are measured. A second by default.
- `IncludeSelf`: also list the dashboard's own sessions.

## More Than One PageServer

Add each one to `Sessions` with its own name.

```go
Sessions: []hliveobserver.Sessions{
	{Name: "home", Store: home.Sessions},
	{Name: "admin", Store: admin.Sessions},
},
```

If you make a `PageServer` for each request, for example to give the page a value from the URL, give them all one store, and give that store to the observer.

```go
store := l.NewPageSessionStore()

mux.HandleFunc("/users/{id}", func(w http.ResponseWriter, r *http.Request) {
	page := func() *l.Page { return userPage(r.PathValue("id")) }
	server := l.NewPageServerWithSessionStore(page, store)
	server.ServeHTTP(w, r)
})

// In hliveobserver.Config:
//	Sessions: []hliveobserver.Sessions{{Name: "users", Store: store}},
```

## What It Shows

- **Overview:** memory, goroutines, garbage collection pauses, sessions, and requests a second over time, and totals for each app.
- **Sessions:** each session's page, state, waiting messages, running event handler, and how much it has sent. A session that's been busy for more than a second, or has a lot waiting, is highlighted.
- **Goroutines:** goroutines grouped by their stack.
- **Logs & Traffic:** recent log records, and HTTP requests by route. WebSockets aren't counted.
- **System:** the Go version, dependencies, and build settings. Compiler and linker flags are left out, as they're sometimes used for secrets.

Press `1` to `5` to change tab, `/` to search, and `p` to pause.

## Actions

Set `Actions: true` to be able to end a session, run the garbage collector, and clear the logs and traffic. Each one is logged with `hlive.Logger`. Anyone who can see the dashboard can use them.

Ending a session makes its browser load the page again, so what was only in your Go values is lost. It can't stop an event handler that's already running.

## Using the Numbers Yourself

`PageSessionStore.Snapshot` has what the dashboard shows about sessions, to send to your own monitoring. It never waits for a session, so it's safe to call from anywhere.

```go
snap := home.Sessions.Snapshot()

slog.Info("sessions", "count", snap.Count, "limit", snap.Limit, "panics", snap.Panics)

for _, sess := range snap.Sessions {
	if !sess.BusySince.IsZero() && time.Since(sess.BusySince) > 10*time.Second {
		slog.Warn("stuck session", "sess", sess.LogID, "handler", sess.Handler)
	}
}
```

## If Something's Missing

- **No sessions:** the store you gave isn't the one your pages use. See [More Than One PageServer](#more-than-one-pageserver).
- **No logs:** only what's written through the handler from `Wrap` is kept.
- **The app hangs when it logs:** don't pass `slog.Default().Handler()` to `Wrap` and then call `slog.SetDefault`. It deadlocks. Use a handler of your own.
- **The dashboard doesn't update:** it uses a WebSocket, so a proxy in front of your app has to allow them on this path too.
