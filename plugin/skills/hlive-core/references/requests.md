# The HTTP request, forms, and cookies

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
