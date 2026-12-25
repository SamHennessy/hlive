# HLive

Build interactive, real-time web UIs in pure Go. No JavaScript, no npm, no build step — just Go code that talks to the browser over a WebSocket.

If you know Go, you already have everything you need to build a modern, interactive web app. HLive lets you skip the second language: no JavaScript to write, no npm dependencies to audit, no frontend build pipeline to maintain, and no state to keep in sync by hand between a Go backend and a JS frontend. You write one program, in Go. HLive renders it as HTML, opens a WebSocket, and pushes only the DOM changes your Go code actually made — live, on every keystroke or click, without you writing a single line of client-side code.

[Learn more and see live demos](https://hlive.thefam.uk/)

## Contributing

Contributions welcome

### Run tests

#### Setup

Install Play wright Go

```shell
make install-test
```

or

```shell
go run github.com/playwright-community/playwright-go/cmd/playwright install --with-deps
```

#### Run

```shell
go test ./...
```


## TODO (out of date)

### Internal improvements

#### Other

- Add log level to client side logging
- Send config for debug, and log level down to client side
  - Set via an attribute

#### Add support for Wails
- would be a JS binding for reading incoming messages what just blocks when waiting for a message
- another binding sending messages

### Tests

- Add JavaScript test for multi child delete
    - E.g.:
      - d|d|doc|1>1>0>0>1>2||
      - d|d|doc|1>1>0>0>1>3||

### Security

- Add a CSRF token
  - https://github.com/gorilla/csrf
  - Is this needed?

### New Features/Improvements

- Allow adding mount and unmount function as elements?

- Add a `func() *l.NodeGroup` value
  - Reduce code count
  - Does it solve any real issues

- ComponentList
  - Operations by ID
    - Get by ID
    - Remove By ID

- User friendly HTTP error pages
  - Display a request ID if it exits

- Add can take a `func() string` this would be kept in the tree and re-run on each render
  - Could be expensive

#### Multi file upload using WS and HTTP

- Need a count of files
- Group them together in an event?
- Make a channel?
- File upload progress?

#### Visibility

- Is a component visible?
- Trigger event when visible?
- Scroll events
  - Page position
  - Viewport
