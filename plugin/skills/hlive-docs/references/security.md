<!-- Generated from the hlivedocs pages by `make docs` in hlivedocs. Don't edit. -->

# Security

How HLive stops other sites from acting as your users, and what's left for you to do.

## Requests From Other Sites

When a user is logged in to your site, another site can try to make their browser send you a request. The browser may add your cookies to it, so it looks like the user did it. This is called cross-site request forgery (CSRF), and it's often stopped by adding a secret token to each form.

You don't need a token for HLive. Your event handlers can only be called using the page's WebSocket, and browsers say which site is opening one. If it's not the site that the page is on, the connection is refused. A different port or subdomain counts as another site.

### Don't Change Data in the Page Function

Any site can link to your page, and your page function is called before the connection is checked. Only use it to read data. `Mount` and event handlers are only called after the check.

### Keep the Check

You can replace the check with `Upgrader.CheckOrigin`. Don't use one that always returns `true`, even though it's often suggested. Any site could then open your page as the user, read it, and call its event handlers.

### If You Use a Proxy

The check compares the browser's `Origin` header with the `Host` header. Some proxies change `Host`, and then every connection is refused: the page is shown, but then it says "Reconnecting…". There's a warning in [your logs](debugging.md) that says "request origin not allowed", with both headers.

It's best to have the proxy pass on the original `Host`. Caddy does this already. For nginx add `proxy_set_header Host $host;`. If you can't change the proxy, list the address that your users see:

```go
ps := l.NewPageServer(home)
ps.Upgrader.CheckOrigin = func(r *http.Request) bool {
	return r.Header.Get("Origin") == "https://www.example.com"
}
```

### Your Other Handlers

This is only for HLive pages. If you also have normal HTML forms, or an API that uses cookies, protect those with Go's [http.CrossOriginProtection](https://pkg.go.dev/net/http#CrossOriginProtection):

```go
mux := http.NewServeMux()
mux.Handle("/", l.NewPageServer(home))
mux.HandleFunc("POST /login", login)

err := http.ListenAndServe(":3000", http.NewCrossOriginProtection().Handler(mux))
```

It's fine to have your HLive pages behind it too, but it doesn't replace the check above. A WebSocket starts as a `GET`, and it allows all of those.

## Showing Your Page Inside Another Site

Another site can put your page in an `iframe`, make it invisible, and get the user to click on something that's under it. This is called clickjacking. It's your real page, so it connects and the click works. A CSRF token wouldn't stop it.

Browsers don't usually send your login cookie in this case, but they will if it's set with `SameSite=None`, or if the other site is one of your own subdomains. HLive doesn't block this, as you may want your page to be used in other sites. To only allow your own site, add a header:

```go
func ownFramesOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "frame-ancestors 'self'")
		next.ServeHTTP(w, r)
	})
}

http.Handle("/", ownFramesOnly(l.NewPageServer(home)))
```

Use `'none'` instead of `'self'` if you don't use frames at all.

## Keep Session IDs Secret

Each [`PageSession`](concepts.md) has a random ID that can't be guessed. The browser uses it to [reconnect](concepts.md) to its session, so anyone who has it can take over the session until it ends. HLive doesn't put it in URLs, and only logs the first 8 characters.

If you use `page.GetSessionID()`, don't show it to other users, and don't log all of it.

## Compression and Secrets

Compressing a page that has a secret on it can let someone work out the secret. See [Compression](concepts.md) for when it's safe.
