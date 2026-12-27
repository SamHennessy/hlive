// Package guikit runs HLive pages in Wails v3 windows.
//
// HLive's own browser code is used unchanged. The pages are served by the Wails asset server, and HLive's WebSocket is
// swapped for a Wails stream, so no network port is opened.
package guikit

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
	"github.com/SamHennessy/hlive/hlivekit"
	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed assets/tailwind.4.js
var tailwindjs hlive.HTML

//go:embed assets/daisyui.5.css
var daisyui hlive.HTML

//go:embed socket.js
var socketJS []byte

const (
	socketPath = "/guikit/socket.js"
	streamName = "hlive"
)

type Renderer interface {
	RenderPage(page *hlive.Page)
}

type RendererBase struct{}

func (r *RendererBase) RenderPage(page *hlive.Page) {
	page.DOM().Head().Add(
		hlive.T("style", daisyui),
		hlive.T("script", tailwindjs),
	)
}

type winData struct {
	page      *hlive.Page
	ctx       context.Context
	ctxCancel context.CancelFunc
	connected bool
}

type GUI struct {
	routesMap   map[string]func(ctxWails context.Context) *hlive.Page
	windows     map[uint]*winData // key is window id
	windowsLock sync.Mutex

	Renderer Renderer
}

// NewApp makes a Wails app that can serve HLive pages. Files under /assets/ are served from assets.
func NewApp(appOptions application.Options, assets fs.FS) (*application.App, *GUI) {
	gui := &GUI{
		routesMap: make(map[string]func(ctxWails context.Context) *hlive.Page),
		windows:   make(map[uint]*winData),
		Renderer:  &RendererBase{},
	}

	var files http.Handler
	if assets != nil {
		files = http.FileServer(http.FS(assets))
	}

	appOptions.Assets.Handler = gui.handler(files)

	app := application.New(appOptions)
	app.HandleStream(streamName, gui.serveStream)

	return app, gui
}

func (gui *GUI) handler(files http.Handler) http.Handler {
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

		gui.servePage(w, r)
	})
}

func (gui *GUI) servePage(w http.ResponseWriter, r *http.Request) {
	pageFunc, found := gui.routesMap[r.URL.Path]
	if !found {
		w.WriteHeader(http.StatusNotFound)

		return
	}

	// Wails adds this header to every request from a window
	windowID, ok := windowID(r)
	if !ok {
		w.WriteHeader(http.StatusBadRequest)

		return
	}

	data := &winData{}
	data.ctx, data.ctxCancel = context.WithCancel(context.Background())
	data.page = pageFunc(data.ctx)

	gui.windowsLock.Lock()
	if old, exists := gui.windows[windowID]; exists {
		old.ctxCancel()
	}
	gui.windows[windowID] = data
	gui.windowsLock.Unlock()

	if _, err := data.page.RunRenderPipeline(r.Context(), w); err != nil {
		hlive.Logger.Error("guikit: render page", "error", err)
	}
}

// serveStream is the life of one connection from a window.
func (gui *GUI) serveStream(conn *application.StreamConn) {
	window := conn.Window()
	if window == nil {
		return
	}

	gui.windowsLock.Lock()
	data, found := gui.windows[window.ID()]
	reconnect := found && data.connected
	if found {
		data.connected = true
	}
	gui.windowsLock.Unlock()

	// A page can't be resumed, so load a new one
	if !found || reconnect {
		window.Reload()

		return
	}

	ctx, cancel := context.WithCancel(data.ctx)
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
					hlive.Logger.Error("guikit: send to window", "error", err)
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

	if err := data.page.ServeWS(ctx, conn.Name(), toWindow, fromWindow); err != nil && ctx.Err() == nil {
		hlive.Logger.Error("guikit: serve page", "error", err)
	}
}

func (gui *GUI) AddPage(route string, pageFunc func(ctx context.Context) *hlive.Page) {
	gui.routesMap[route] = func(ctxWails context.Context) *hlive.Page {
		page := pageFunc(ctxWails)

		page.DOM().Head().Add(
			hlivekit.InstallPubSub(hlivekit.NewPubSub()),
			// A module, so it runs before HLive connects on DOMContentLoaded
			hlive.T("script", hlive.Attrs{"type": "module", "src": socketPath}),
		)

		if gui.Renderer != nil {
			gui.Renderer.RenderPage(page)
		}

		return page
	}
}

func windowID(r *http.Request) (uint, bool) {
	id, err := strconv.ParseUint(r.Header.Get("x-wails-window-id"), 10, 32)

	return uint(id), err == nil
}
