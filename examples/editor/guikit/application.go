package guikit

import (
	"context"
	"net/http"
	"strings"

	"github.com/SamHennessy/hlive"
	"github.com/wailsapp/wails/v3/pkg/application"
)

func NewApp(appOptions application.Options) (*application.App, *GUI) {
	ah := &GUI{
		routesMap: make(map[string]func(ctxWails context.Context) *hlive.Page),
		windows:   make(map[uint]winData),
		Renderer:  &RendererBase{},
	}

	// TODO: combine with the exisitng asset handler
	if appOptions.Assets.FS != nil {
		fs := appOptions.Assets.FS // pin
		fsServer := http.StripPrefix("/", http.FileServer(http.FS(fs)))
		ah := ah.AssetsHandler()

		appOptions.Assets.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, "/assets/") {
				fsServer.ServeHTTP(w, r)
			} else {
				ah.ServeHTTP(w, r)
			}
		})

		appOptions.Assets.FS = nil
	} else {
		appOptions.Assets.Handler = ah.AssetsHandler()
	}

	app := application.New(appOptions)

	ah.app = app

	app.Events.On("connect", func(e *application.WailsEvent) {
		win := app.GetWindowByName(e.Sender)
		// TODO fix log
		hlive.LoggerDev.Debug().Any("event", e).Any("win id", win.ID()).Msg("connect")
	})

	app.Events.On("out", func(e *application.WailsEvent) {
		win := app.GetWindowByName(e.Sender)
		// TODO fix log
		hlive.LoggerDev.Debug().Any("event", e).Any("win id", win.ID()).Msg("out")

		winData, exist := ah.windows[win.ID()]
		// TODO: check the context
		if !exist {
			// TODO fix log
			hlive.LoggerDev.Error().Any("win id", win.ID()).Msg("out: window not found")

			return
		}

		var message []byte
		str, ok := e.Data.(string)
		if ok {
			message = []byte(str)
		}

		go func() {
			// TODO: file upload
			winData.fromWails <- hlive.MessageWS{
				Message:  message,
				IsBinary: false,
			}
		}()
	})

	return app, ah
}
