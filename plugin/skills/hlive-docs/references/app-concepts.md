<!-- Generated from the hlivedocs pages by `make docs` in hlivedocs. Don't edit. -->

# App Concepts

How an HLive page works when it's in an app. It's the same on every platform.

To make your first app, follow the guide for its platform, and come back here when you want to know more:

- [macOS](macos-apps.md)
- [Windows](windows-apps.md)
- [Linux](linux-apps.md)
- [iOS](ios-apps.md)
- [Android](android-apps.md)

[Multi Platform](multi-platform.md) makes one project that has all of them, and a website.

## What's Different from the Web

Your pages are written the same way. Only `main.go` is different. Where a web app listens on a port, an app opens a window. Nothing is listening on the network: the pages are served from inside the app, and HLive's messages go over the window's own connection to it.

The windows are made by [Wails](https://v3.wails.io/), a Go library for apps. HLive works with it through `hlivewails`, a module in the HLive repository. It's a module of its own, so that a web app doesn't get Wails as a dependency:

```shell
go get github.com/SamHennessy/hlive/hlivewails
```

## Pages and Files

```go
app, bridge := hlivewails.New(application.Options{Name: "Tips"}, assets)

bridge.AddPage("/", home)
bridge.AddPage("/settings", settings)
```

- `hlivewails.New` takes Wails' options, and returns the Wails app and a bridge. The app is Wails' own, so everything in its documentation about windows, menus, and dialogs works here.
- `bridge.AddPage` is the routing. It takes a URL path, and a function that makes the page. A window shows the page that's at its `URL`.
- The second argument of `New` is where your files are. Anything under `/assets/` is served from it, so the folder you embed has to be named `assets`. Use `nil` if you have none.
- The page function is like the one you'd give to `l.NewPageServer` on the web. It's also given a context, which is cancelled when the window has finished with the page.

## How Long a Page Lasts

A page lasts as long as its window's connection. The page function is called each time a window loads the page, and again if the window is reloaded. There's no [session to come back to](concepts.md) as there is on the web, as the app and its window are on the same device and don't lose each other.

So keep what has to last outside of the page: make it in `main`, and use it in the page function. An app has one user, so that's often a single struct.

## Changing a Page from Outside

A menu, a dialog, or anything else that Wails calls isn't an HLive event handler, so HLive doesn't know to look for changes when it's done. It's the same as [changing a page from a goroutine](concepts.md): keep the page's context, and make the change inside `hlive.Do`.

Here the page shows a file's path, and `show` can be called from anywhere:

```go
// viewer is what the app knows, and the page that's showing it.
type viewer struct {
	path *l.LockBox[string]

	mu sync.Mutex
	// The page's session, nil until the window has connected
	ctx context.Context
}

func (v *viewer) page(_ context.Context) *l.Page {
	root := l.CM("main", "File: ", v.path)

	root.SetMount(func(ctx context.Context) {
		v.mu.Lock()
		v.ctx = ctx
		v.mu.Unlock()
	})

	page := l.NewPage()
	page.DOM().Body().Add(root)

	return page
}

// show is for code that isn't an event handler, like a menu.
func (v *viewer) show(path string) {
	v.mu.Lock()
	ctx := v.ctx
	v.mu.Unlock()

	if ctx == nil {
		v.path.Set(path)

		return
	}

	l.Do(ctx, func(context.Context) {
		v.path.Set(path)
	})
}
```

Make the `viewer` in `main`, so that it's there before the page is, and lasts longer:

```go
v := &viewer{path: l.NewLockBox("")}

bridge.AddPage("/", v.page)
```

## Opening Something Else in the Same Place

When you swap a component for a new one in the same place, HLive changes the element that's in the window to match, instead of making a new one. That's what keeps the user's focus. It also keeps what the browser knows about the element, and for a text field that includes its undo history. If the field now has a different document in it, undo would bring back the old one.

To have a component start with a new element, give it `l.AttrOwnElement`:

```go
editor := l.C("textarea", l.Attrs{l.AttrOwnElement: ""}, text)
```

## Trying It in a Web Browser

An app doesn't have a browser's developer tools to hand. Build the app with the `server` tag, and it's served to web browsers on your computer instead:

```shell
WAILS_SERVER_PORT=3210 go run -tags server .
```

Open `http://localhost:3210` and everything on the [Debugging](debugging.md) page applies. There are no menus or dialogs, and no status bar or on-screen keyboard, so it's for working on your pages. Check the look in the real app.
