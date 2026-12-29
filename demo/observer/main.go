// An app that gives the observer dashboard something to show.
//
//	go run ./demo/observer
//
// Open the app at http://localhost:3101 and the dashboard at http://localhost:3101/debug/hlive/
package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hliveobserver"
)

const css = `
body { font: 16px system-ui, sans-serif; margin: 24px; max-width: 640px; }
button { font: inherit; padding: 6px 12px; margin: 0 8px 8px 0; }
`

var errDemo = errors.New("something went wrong")

func main() {
	addr := flag.String("addr", "localhost:3101", "address to listen on")
	flag.Parse()

	logs := hliveobserver.NewLogBuffer(0)
	l.Logger = slog.New(logs.Wrap(slog.NewJSONHandler(os.Stderr, nil)))
	l.LoggerDev = slog.New(logs.Wrap(slog.NewTextHandler(os.Stderr, nil)))
	traffic := hliveobserver.NewTraffic(0)

	app := l.NewPageServer(workload)

	mux := http.NewServeMux()
	mux.Handle("/", app)
	// There's no login, so this is only safe because we're listening on localhost
	mux.Handle("/debug/hlive/", hliveobserver.New(context.Background(), hliveobserver.Config{
		Sessions: []hliveobserver.Sessions{{Name: "demo", Store: app.Sessions}},
		Logs:     logs,
		Traffic:  traffic,
		Actions:  true,
		Links:    []hliveobserver.Link{{Label: "Back to the app", URL: "/"}},
	}))

	log.Printf("observer demo: http://%s and http://%s/debug/hlive/", *addr, *addr)

	// Only for the headers, as a WebSocket stays open
	server := &http.Server{Addr: *addr, Handler: traffic.Middleware(mux), ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(server.ListenAndServe())
}

// workload is a page with a button for each kind of thing that shows up in the dashboard.
func workload() *l.Page {
	clicks := 0
	count := l.NewLockBox(0)
	status := l.NewLockBox("Ready")

	button := func(label string, handler l.EventHandler) *l.Component {
		return l.C("button", l.Attrs{"type": "button"}, label, l.On("click", handler))
	}

	page := l.NewPage()
	page.DOM().Title().Add("HLive observer demo")
	page.DOM().Head().Add(l.T("style", l.HTML(css)))
	page.DOM().Body().Add(
		l.T("h1", "Observer demo"),
		l.T("p", l.T("a", l.Attrs{"href": "/debug/hlive/"}, "Open the dashboard")),
		l.T("p", "Clicks: ", count),
		button("Click", func(context.Context, l.Event) {
			clicks++
			count.Set(clicks)
		}),
		button("Slow handler (10s)", func(context.Context, l.Event) {
			time.Sleep(10 * time.Second)
			status.Set("The slow handler finished")
		}),
		button("Async work (3s)", func(ctx context.Context, _ l.Event) {
			status.Set("Working…")
			l.Async(ctx, func(context.Context) (string, error) {
				time.Sleep(3 * time.Second)

				return "The async work finished", nil
			}, func(_ context.Context, result string, _ error) { status.Set(result) })
		}),
		button("Log messages", func(context.Context, l.Event) {
			for i := range 20 {
				l.Logger.Info("demo message", "number", i)
			}

			l.Logger.Warn("demo warning", "clicks", clicks)
			l.Logger.Error("demo error", "error", errDemo)
			status.Set("Logged 22 messages")
		}),
		button("Panic", func(context.Context, l.Event) { panic("the demo's panic button") }),
		l.T("p", status),
	)

	return page
}
