// Package hlivewails runs HLive pages in Wails v3 windows.
//
// HLive's own browser code is used unchanged. The pages are served by the Wails asset server, and HLive's WebSocket is
// swapped for a Wails stream, so no network port is opened.
//
// Build the app with the server tag and Wails serves it to web browsers instead, on localhost. That's a way to try the
// app with a browser's developer tools, or to have it driven by a tool that can control a browser.
package hlivewails

import (
	"context"
	"crypto/rand"
	_ "embed"
	"encoding/json"
	"io/fs"
	"net/http"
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
	streamName = "hlive"
	pageIDName = "hlivewails-page"
)

// A page that no browser has connected to is forgotten after this long.
const connectTimeout = time.Minute

// PageFunc makes the page for a window. The context is cancelled when the window has finished with the page.
type PageFunc func(ctx context.Context) *hlive.Page

type servedPage struct {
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

	return app, bridge
}

// AddPage sets the page that's shown for a URL path. Call it before the app is run.
func (b *Bridge) AddPage(route string, pageFunc PageFunc) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.routes[route] = pageFunc
}

func (b *Bridge) handler(files http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == socketPath {
			w.Header().Set("Content-Type", "application/javascript")
			_, _ = w.Write(socketJS)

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
	b.mu.Unlock()

	if !found {
		w.WriteHeader(http.StatusNotFound)

		return
	}

	id := rand.Text()

	sp := &servedPage{}
	sp.ctx, sp.cancel = context.WithCancel(context.Background())
	sp.page = pageFunc(sp.ctx)
	sp.page.DOM().Head().Add(
		hlive.T("meta", hlive.Attrs{"name": pageIDName, "content": id}),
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

// serveStream is the life of one connection from a window.
func (b *Bridge) serveStream(conn *application.StreamConn) {
	// The first message is the page's ID
	id, err := conn.Receive()
	if err != nil {
		return
	}

	b.mu.Lock()
	sp, found := b.pages[string(id)]
	// A page can't be resumed
	if found && sp.connected {
		found = false
	}

	if found {
		sp.connected = true
	}
	b.mu.Unlock()

	// Closing the connection makes socket.js load a new page
	if !found {
		return
	}

	defer func() {
		sp.cancel()

		b.mu.Lock()
		delete(b.pages, string(id))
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

			// Streams are all binary. HLive's text messages are JSON, its file uploads aren't.
			select {
			case fromWindow <- hlive.MessageWS{Message: message, IsBinary: !json.Valid(message)}:
			case <-ctx.Done():
				return
			}
		}
	}()

	if err := sp.page.ServeWS(ctx, conn.Name(), toWindow, fromWindow); err != nil && ctx.Err() == nil {
		hlive.Logger.Error("hlivewails: serve page", "error", err)
	}
}
