package main

import (
	"io"
	"log"
	"net/http"
	"os"
	"runtime/debug"
	"strings"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivedocs/page"
	"github.com/SamHennessy/hlive/hlivedocs/page/demo"
	"github.com/SamHennessy/hlive/hlivedocs/page/examples"
	"github.com/SamHennessy/hlive/hlivedocs/site"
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

	liveHandlers := map[string]http.Handler{
		"click":           l.NewPageServer(examples.ClickDemo),
		"hover":           l.NewPageServer(examples.HoverDemo),
		"diff-apply":      l.NewPageServer(examples.DiffApplyDemo),
		"animation":       l.NewPageServer(examples.AnimationDemo),
		"clock":           examples.ClockDemo(),
		"background-work": l.NewPageServer(examples.BackgroundWorkDemo),
		"sortable-list":   l.NewPageServer(examples.SortableListDemo),
		"file-upload":     examples.FileUploadDemo(),
		"initial-sync":    l.NewPageServer(examples.InitialSyncDemo),
		"local-render":    l.NewPageServer(examples.LocalRenderDemo),
		"session":         examples.SessionDemo(),
		"to-do-list":      l.NewPageServer(examples.ToDoListDemo),
		"url-parameters":  examples.URLParametersDemo(),
		"preempt":         l.NewPageServer(examples.PreemptDemo),
		"pubsub":          l.NewPageServer(examples.PubSubDemo),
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

	log.Println("Listing on :" + port)

	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Println("Error: http listen and serve:", err)
	}
}
