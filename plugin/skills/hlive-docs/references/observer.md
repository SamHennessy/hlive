<!-- Generated from the hlivedocs pages by `make docs` in hlivedocs. Don't edit. -->

# Observer

A dashboard that shows what a running HLive app is doing: its sessions, the Go runtime, goroutines, logs, and traffic.

## Keep It Private

The observer shows stack traces, your logs, the paths that people are visiting, and what your program was built from. **Put it behind a login, or only listen on an address that the public can't reach.** It doesn't have a login of its own.

Session IDs are never shown, only the first 8 characters. It can't change anything unless you turn on `Actions`.

## Set Up

The observer is in the `hliveobserver` package. It's a handler, so mount it at a path that ends with a slash. Give it the `Sessions` of each `PageServer` that you want to see.

```go
func main() {
	logs := hliveobserver.NewLogBuffer(500)
	// Panics and refused connections
	l.Logger = slog.New(logs.Wrap(slog.NewJSONHandler(os.Stderr, nil)))
	// Mistakes, like slow event handlers
	l.LoggerDev = slog.New(logs.Wrap(slog.NewTextHandler(os.Stderr, nil)))

	traffic := hliveobserver.NewTraffic(200)

	home := l.NewPageServer(homePage)

	mux := http.NewServeMux()
	mux.Handle("/", home)
	mux.Handle("/debug/hlive/", requireAdmin(hliveobserver.New(context.Background(), hliveobserver.Config{
		Sessions: []hliveobserver.Sessions{{Name: "app", Store: home.Sessions}},
		Logs:     logs,
		Traffic:  traffic,
	})))

	log.Fatal(http.ListenAndServe(":3000", traffic.Middleware(mux)))
}
```

`requireAdmin` is your own middleware. Everything in `Config` is optional: without `Logs` or `Traffic` those parts of the dashboard are empty.

If you make a `PageServer` for each request, give them one shared `PageSessionStore`, and give that to the observer.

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
