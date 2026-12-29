package main

import (
	"context"
	"errors"
	"io"
	"log"
	"log/slog"
	"net/http"
	"os"
	"runtime/debug"
	"strings"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivedocs/admin"
	"github.com/SamHennessy/hlive/hlivedocs/page"
	"github.com/SamHennessy/hlive/hlivedocs/page/demo"
	"github.com/SamHennessy/hlive/hlivedocs/page/examples"
	"github.com/SamHennessy/hlive/hlivedocs/sessions"
	"github.com/SamHennessy/hlive/hlivedocs/site"
	"github.com/SamHennessy/hlive/hliveobserver"
)

func main() {
	debug.SetMemoryLimit((1 << 20) * 512) // 512 MB

	index, err := site.NewIndex()
	if err != nil {
		log.Fatalln("Error: search index:", err)
	}

	page.SetSearchIndex(index)
	// Building the index leaves a lot of garbage, so give that memory back before there are visitors
	debug.FreeOSMemory()
	http.Handle(page.SearchPath, page.SearchHandler())

	for _, p := range site.Pages() {
		http.Handle(p.Path, p.Handler())
	}

	// The old address of the coding agents page
	http.Handle("/claude-code-plugin", http.RedirectHandler("/coding-agents", http.StatusMovedPermanently))

	// The docs as Markdown, for coding agents
	llms, err := site.LLMs()
	if err != nil {
		log.Fatalln("Error: llms.txt:", err)
	}

	for path, content := range llms {
		contentType := "text/plain; charset=utf-8"
		if strings.HasSuffix(path, ".md") {
			contentType = "text/markdown; charset=utf-8"
		}

		http.HandleFunc(path, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", contentType)

			if _, err := io.WriteString(w, content); err != nil {
				log.Println("Error: write llms file:", err)
			}
		})
	}

	http.Handle("/demos/data-table", demo.DataTable())
	http.Handle("/demos/clickers", demo.Clickers())
	http.Handle("/demos/latency", demo.Latency())

	example := func(build func() *l.Page) http.Handler {
		return l.NewPageServerWithSessionStore(build, sessions.Examples)
	}

	liveHandlers := map[string]http.Handler{
		"click":           example(examples.ClickDemo),
		"hover":           example(examples.HoverDemo),
		"diff-apply":      example(examples.DiffApplyDemo),
		"animation":       example(examples.AnimationDemo),
		"clock":           examples.ClockDemo(),
		"background-work": example(examples.BackgroundWorkDemo),
		"sortable-list":   example(examples.SortableListDemo),
		"file-upload":     examples.FileUploadDemo(),
		"initial-sync":    example(examples.InitialSyncDemo),
		"local-render":    example(examples.LocalRenderDemo),
		"session":         examples.SessionDemo(),
		"to-do-list":      example(examples.ToDoListDemo),
		"url-parameters":  examples.URLParametersDemo(),
		"preempt":         example(examples.PreemptDemo),
		"pubsub":          example(examples.PubSubDemo),
	}
	// The source of the examples is shown to readers, so their stores are set from here. The Session and URL Parameters
	// examples wrap their PageServer, so the observer doesn't see them.
	if ps, ok := liveHandlers["clock"].(*l.PageServer); ok {
		sessions.Track("clock", ps.Sessions)
	}

	if ps, ok := liveHandlers["file-upload"].(*l.PageServer); ok {
		ps.Sessions = sessions.Examples
	}

	for slug, h := range liveHandlers {
		http.Handle("/examples/"+slug+"/live", h)
	}

	// Serve static files from the "static" directory
	// Files will be accessible at http://localhost:8080/static/
	fs := http.FileServer(http.Dir("./assets"))
	http.Handle("/assets/", http.StripPrefix("/assets/", fs))

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	// This is after the other handlers, as they make the session stores
	handler := observe(http.DefaultServeMux, admin.HashFile)

	log.Println("Listing on :" + port)

	if err := http.ListenAndServe(":"+port, handler); err != nil {
		log.Println("Error: http listen and serve:", err)
	}
}

// How many of the latest log records and requests the observer keeps.
const (
	keptLogs     = 500
	keptRequests = 200
)

// observe adds the observer, if there's a password hash for it. It returns what to serve, which records the traffic.
func observe(mux *http.ServeMux, hashFile string) http.Handler {
	hash, err := os.ReadFile(hashFile)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			log.Println("Error: the observer is off:", err)
		}

		return mux
	}

	logs := hliveobserver.NewLogBuffer(keptLogs)
	traffic := hliveobserver.NewTraffic(keptRequests)

	handler, err := admin.Handler(context.Background(), string(hash), hliveobserver.Config{
		Sessions: sessions.All(),
		Logs:     logs,
		Traffic:  traffic,
		Links:    []hliveobserver.Link{{Label: "Back to the docs", URL: "/observer"}},
	})
	if err != nil {
		log.Println("Error: the observer is off:", err)

		return mux
	}

	mux.Handle(admin.Path, handler)

	// The server's journal gets what it did before, as these are HLive's own handlers, and the observer keeps a copy
	slog.SetDefault(slog.New(logs.Wrap(slog.NewTextHandler(os.Stderr, nil))))
	l.Logger = slog.New(logs.Wrap(slog.NewJSONHandler(os.Stderr, nil)))
	l.LoggerDev = slog.New(logs.Wrap(slog.NewTextHandler(os.Stderr, nil)))

	return traffic.Middleware(mux)
}
