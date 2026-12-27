package guikit

import (
	"context"
	_ "embed"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivekit"
	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed assets/tailwind.4.js
var tailwindjs hlive.HTML

//go:embed assets/daisyui.5.css
var daisyui hlive.HTML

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
	fromWails chan hlive.MessageWS
	toWails   chan hlive.MessageWS
	ctx       context.Context
	ctxCancel context.CancelFunc
}

type GUI struct {
	app         *application.App
	routesMap   map[string]func(ctxWails context.Context) *hlive.Page
	windows     map[uint]winData // key is window id
	windowsLock sync.Mutex

	Renderer Renderer
}

func (gui *GUI) AssetsHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// find window from the app
		windowIDStr := r.Header.Get("x-wails-window-id")
		windowID, err := strconv.Atoi(windowIDStr)
		if err != nil {
			hlive.LoggerDev.Err(err).Msg("AssetHandler: get window id")

			return
		}
		// find page template for incoming URL
		pageFunc, pageFuncExist := gui.routesMap[r.URL.Path]
		if !pageFuncExist {
			w.WriteHeader(http.StatusNotFound)

			return
		}

		win := gui.app.GetWindowForID(uint(windowID))
		// close exisitng page
		gui.windowsLock.Lock()
		winData, winDataExist := gui.windows[uint(windowID)]
		if winDataExist {
			winData.page.Close(context.Background())
			winData.ctxCancel()
		}
		// new page
		winData.ctx, winData.ctxCancel = context.WithCancel(context.Background())
		winData.page = pageFunc(context.Background())
		winData.fromWails = make(chan hlive.MessageWS)
		winData.toWails = make(chan hlive.MessageWS)
		gui.windows[uint(windowID)] = winData
		gui.windowsLock.Unlock()

		// render static HTML
		hlive.LoggerDev.Debug().Msg("RunRenderPipeline: Start")
		t := time.Now()
		if _, err := winData.page.RunRenderPipeline(r.Context(), w); err != nil {
			// TODO fix log
			hlive.LoggerDev.Err(err).Msg("AssetHandler: pageFunc.RunRenderPipeline")

			return
		}
		hlive.LoggerDev.Debug().Dur("dur", time.Since(t)).Msg("RunRenderPipeline: Done")

		// listen for events for the browser
		go func() {
			// outCount := 0
			for {
				select {
				case <-winData.ctx.Done():
					return
				case msg := <-winData.toWails:

					// mesages := strings.Split(string(msg.Message), "\n")

					// hlive.LoggerDev.Debug().Str("msg", string(msg.Message)).Msg("to Wails")

					// for i := 0; i < len(mesages); i++ {
					// 	if mesages[i] == "" {
					// 		continue
					// 	}

					// 	outCount++
					// 	hlive.LoggerDev.Debug().Str("msg", string(mesages[i])).Int("count", outCount).Msg("to Wails")
					// 	jsonMsg := strings.ReplaceAll(string(mesages[i]), "\n", "\\n")
					// 	win.ExecJS("", fmt.Sprintf("hlive.processMsg({\"data\":\"%s\"});hlive.postMessage();", jsonMsg))

					// }

					jsonMsg := strings.ReplaceAll(string(msg.Message), "\n", "\\n")
					win.ExecJS("", fmt.Sprintf("hlive.processMsg({\"data\":\"%s\"});hlive.postMessage();", jsonMsg))
				}
			}
		}()

		// listen to events from the browser
		// TODO: need to wait for the page to load, maybe use the connect event?
		time.Sleep(100 * time.Millisecond)
		go winData.page.ServeWS(winData.ctx, windowIDStr, winData.toWails, winData.fromWails)
	})
}

func (gui *GUI) AddPage(route string, pageFunc func(ctx context.Context) *hlive.Page) {
	gui.routesMap[route] = func(ctxWails context.Context) *hlive.Page {
		page := pageFunc(ctxWails)
		pubSub := hlivekit.NewPubSub()

		page.DOM().Head().Add(
			hlivekit.InstallPubSub(pubSub),
			hlive.T("script", hlive.Attrs{"src": "/wails/ipc.js"}),
			hlive.T("script", hlive.Attrs{"src": "/wails/runtime.js"}),
		)

		if gui.Renderer != nil {
			gui.Renderer.RenderPage(page)
		}

		return page
	}
}
