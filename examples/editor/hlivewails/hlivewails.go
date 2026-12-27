// Package hlivewails runs HLive pages in Wails v3 windows.
//
// HLive's own browser code is used unchanged. The pages are served by the Wails asset server, and HLive's WebSocket is
// swapped for a Wails stream, so no network port is opened.
package hlivewails

import (
	"context"
	_ "embed"
	"encoding/json"
	"io/fs"
	"net/http"
	"strconv"
	"strings"
	"sync"

	"github.com/SamHennessy/hlive"
	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed socket.js
var socketJS []byte

const (
	socketPath = "/hlivewails/socket.js"
	streamName = "hlive"
)

// PageFunc makes the page for a window. The context is cancelled when the window loads another page.
type PageFunc func(ctx context.Context) *hlive.Page

type windowPage struct {
	page      *hlive.Page
	ctx       context.Context
	cancel    context.CancelFunc
	connected bool
}

// Bridge serves HLive pages to the windows of a Wails app.
type Bridge struct {
	mu     sync.Mutex
	routes map[string]PageFunc
	// The page each window is showing, by window ID
	windows map[uint]*windowPage
}

// New makes a Wails app that can serve HLive pages. Files under /assets/ are served from assets, which can be nil.
func New(options application.Options, assets fs.FS) (*application.App, *Bridge) {
	bridge := &Bridge{
		routes:  make(map[string]PageFunc),
		windows: make(map[uint]*windowPage),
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

	// Wails adds this header to every request from a window
	id, err := strconv.ParseUint(r.Header.Get("x-wails-window-id"), 10, 32)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)

		return
	}

	wp := &windowPage{}
	wp.ctx, wp.cancel = context.WithCancel(context.Background())
	wp.page = pageFunc(wp.ctx)
	// A module, so it runs before HLive connects on DOMContentLoaded
	wp.page.DOM().Head().Add(hlive.T("script", hlive.Attrs{"type": "module", "src": socketPath}))

	b.mu.Lock()
	if old, exists := b.windows[uint(id)]; exists {
		old.cancel()
	}
	b.windows[uint(id)] = wp
	b.mu.Unlock()

	if _, err := wp.page.RunRenderPipeline(r.Context(), w); err != nil {
		hlive.Logger.Error("hlivewails: render page", "error", err)
	}
}

// serveStream is the life of one connection from a window.
func (b *Bridge) serveStream(conn *application.StreamConn) {
	window := conn.Window()
	if window == nil {
		return
	}

	b.mu.Lock()
	wp, found := b.windows[window.ID()]
	reconnect := found && wp.connected
	if found {
		wp.connected = true
	}
	b.mu.Unlock()

	// A page can't be resumed, so load a new one
	if !found || reconnect {
		window.Reload()

		return
	}

	ctx, cancel := context.WithCancel(wp.ctx)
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

	if err := wp.page.ServeWS(ctx, conn.Name(), toWindow, fromWindow); err != nil && ctx.Err() == nil {
		hlive.Logger.Error("hlivewails: serve page", "error", err)
	}
}
