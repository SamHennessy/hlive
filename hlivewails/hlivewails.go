// Package hlivewails runs HLive pages in Wails v3 apps, for the desktop, iOS, and Android.
//
// HLive's own browser code is used unchanged. The pages are served by the Wails asset server, and HLive's WebSocket is
// swapped for a Wails stream, or for Wails events on Android, so no network port is opened.
//
// Build the app with the server tag and Wails serves it to web browsers instead, on localhost. That's a way to try the
// app with a browser's developer tools, or to have it driven by a tool that can control a browser.
package hlivewails

import (
	"bytes"
	"context"
	"crypto/rand"
	"embed"
	"encoding/json"
	"io/fs"
	"net/http"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/SamHennessy/hlive"
	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed socket.js
var socketJS []byte

const (
	socketPath = "/hlivewails/socket.js"

	wailsRuntimePath = "/wails/runtime.js"
	ownRuntimePath   = "/hlivewails/runtime.js"
	streamName       = "hlive"
	pageIDName       = "hlivewails-page"
)

// A page that no browser has connected to is forgotten after this long.
const connectTimeout = time.Minute

// PageFunc makes the page for a window. The context is canceled when the window has finished with the page.
type PageFunc func(ctx context.Context) *hlive.Page

type servedPage struct {
	id        string
	page      *hlive.Page
	ctx       context.Context
	cancel    context.CancelFunc
	connected bool
}

// Bridge serves HLive pages to the windows of a Wails app. It also works when the app is built with the server tag,
// which serves it to web browsers instead.
type Bridge struct {
	mu     sync.Mutex
	routes map[string]PageFunc
	// The pages that have been sent to a window, by the ID we gave each one. The window sends it back when it
	// connects, which is how we know which page it's showing.
	pages map[string]*servedPage
	// The page that's connected with events, instead of a stream
	events *eventConn
	emit   func(message eventMessage)
}

// New makes a Wails app that can serve HLive pages. Files under /assets/ are served from assets, which can be nil.
func New(options application.Options, assets fs.FS) (*application.App, *Bridge) {
	bridge := &Bridge{
		routes: make(map[string]PageFunc),
		pages:  make(map[string]*servedPage),
	}

	var files http.Handler
	if assets != nil {
		files = http.FileServer(http.FS(assets))
	}

	options.Assets.Handler = bridge.handler(files)

	app := application.New(options)
	app.HandleStream(streamName, bridge.serveStream)
	bridge.handleEvents(app)
	startControl(app)

	return app, bridge
}

// AddPage sets the page that's shown for a URL path. Call it before the app is run.
func (b *Bridge) AddPage(route string, pageFunc PageFunc) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.routes[route] = pageFunc
}

// runtimePath is where a page can import Wails' runtime from. On Android, Wails says everything under /wails/ is JSON, and
// a web view won't import that. A page that imports the runtime from both places gets two of them, and only one works.
// This can go once Wails gives /wails/runtime.js the right content type on Android.
func runtimePath(goos string) string {
	if goos == "android" {
		return ownRuntimePath
	}

	return wailsRuntimePath
}

func (b *Bridge) handler(files http.Handler) http.Handler {
	wailsRuntime := application.BundledAssetFileServer(embed.FS{})

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case socketPath:
			w.Header().Set("Content-Type", "application/javascript")
			_, _ = w.Write(bytes.ReplaceAll(socketJS, []byte(wailsRuntimePath), []byte(runtimePath(runtime.GOOS))))

			return
		case ownRuntimePath:
			r = r.Clone(r.Context())
			r.URL.Path = wailsRuntimePath
			wailsRuntime.ServeHTTP(w, r)

			return
		}

		if files != nil && strings.HasPrefix(r.URL.Path, "/assets/") {
			files.ServeHTTP(w, r)

			return
		}

		b.servePage(w, r)
	})
}

func (b *Bridge) servePage(w http.ResponseWriter, r *http.Request) {
	b.mu.Lock()

	pageFunc, found := b.routes[r.URL.Path]
	if !found && r.URL.Path == "/index.html" {
		// What Android asks for instead of /
		pageFunc, found = b.routes["/"]
	}

	b.mu.Unlock()

	if !found {
		w.WriteHeader(http.StatusNotFound)

		return
	}

	id := rand.Text()

	sp := &servedPage{id: id}
	sp.ctx, sp.cancel = context.WithCancel(context.Background())
	sp.page = pageFunc(sp.ctx)
	sp.page.DOM().Head().Add(
		hlive.T("meta", hlive.Attrs{"name": pageIDName, "content": id, "data-platform": runtime.GOOS}),
		// A module, so it runs before HLive connects on DOMContentLoaded
		hlive.T("script", hlive.Attrs{"type": "module", "src": socketPath}),
	)

	b.mu.Lock()
	b.pages[id] = sp
	b.mu.Unlock()

	time.AfterFunc(connectTimeout, func() {
		b.mu.Lock()
		defer b.mu.Unlock()

		if !sp.connected {
			sp.cancel()
			delete(b.pages, id)
		}
	})

	if _, err := sp.page.RunRenderPipeline(r.Context(), w); err != nil {
		hlive.Logger.Error("hlivewails: render page", "error", err)
	}
}

// serveStream is the life of one connection from a window, where Wails has streams.
func (b *Bridge) serveStream(conn *application.StreamConn) {
	// The first message is the page's ID
	id, err := conn.Receive()
	if err != nil {
		return
	}

	// If it's not found, closing the connection makes socket.js load a new page
	if sp := b.claim(string(id)); sp != nil {
		b.serve(sp, conn.Name(), conn)
	}
}

// claim finds the page that's asking to be connected. It's nil if there isn't one, or it has been connected before, as a
// page can't be resumed.
func (b *Bridge) claim(id string) *servedPage {
	b.mu.Lock()
	defer b.mu.Unlock()

	sp := b.pages[id]
	if sp == nil || sp.connected {
		return nil
	}

	sp.connected = true

	return sp
}

// transport carries messages to and from a window, in order.
type transport interface {
	Send(message []byte) error
	// Receive waits for a message. It returns an error once the connection is closed.
	Receive() ([]byte, error)
}

// serve runs a page until its connection is closed. The page is then finished with.
func (b *Bridge) serve(sp *servedPage, name string, conn transport) {
	defer func() {
		sp.cancel()

		b.mu.Lock()
		delete(b.pages, sp.id)
		b.mu.Unlock()
	}()

	ctx, cancel := context.WithCancel(sp.ctx)
	defer cancel()

	toWindow := make(chan hlive.MessageWS)
	fromWindow := make(chan hlive.MessageWS)

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case msg := <-toWindow:
				if err := conn.Send(msg.Message); err != nil {
					cancel()

					return
				}
			}
		}
	}()

	// One reader, so messages stay in order
	go func() {
		defer cancel()

		for {
			message, err := conn.Receive()
			if err != nil {
				return
			}

			// They're all bytes by now. HLive's text messages are JSON, its file uploads aren't.
			select {
			case fromWindow <- hlive.MessageWS{Message: message, IsBinary: !json.Valid(message)}:
			case <-ctx.Done():
				return
			}
		}
	}()

	if err := sp.page.ServeWS(ctx, name, toWindow, fromWindow); err != nil && ctx.Err() == nil {
		hlive.Logger.Error("hlivewails: serve page", "error", err)
	}
}
