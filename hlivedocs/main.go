package main

import (
	"log"
	"net/http"
	"os"
	"runtime/debug"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivedocs/page"
	"github.com/SamHennessy/hlive/hlivedocs/page/demo"
	"github.com/SamHennessy/hlive/hlivedocs/page/examples"
	"github.com/SamHennessy/hlive/hlivedocs/page/tool"
)

func main() {
	debug.SetMemoryLimit((1 << 20) * 124) // 124 MB

	http.Handle("/", l.NewPageServer(page.Home))
	http.Handle("/claude-code-plugin", l.NewPageServer(page.ClaudeCodePlugin))
	http.Handle("/tutorial", page.Guide(page.Tutorial))
	http.Handle("/concepts", l.NewPageServer(page.Concepts))
	http.Handle("/how-it-works", l.NewPageServer(page.HowItWorks))
	http.Handle("/plugins", l.NewPageServer(page.Plugins))
	http.Handle("/app-concepts", l.NewPageServer(page.AppConcepts))
	http.Handle("/macos-apps", page.Guide(page.MacOSApps))
	http.Handle("/ios-apps", l.NewPageServer(page.IOSApps))
	http.Handle("/android-apps", page.Guide(page.AndroidApps))
	http.Handle("/windows-apps", page.Guide(page.WindowsApps))
	http.Handle("/linux-apps", page.Guide(page.LinuxApps))
	http.Handle("/multi-platform", page.Guide(page.MultiPlatform))
	http.Handle("/debugging", l.NewPageServer(page.Debugging))
	http.Handle("/security", l.NewPageServer(page.Security))
	http.Handle("/known-issues", l.NewPageServer(page.KnownIssues))
	http.Handle("/inspiration", l.NewPageServer(page.Inspiration))
	http.Handle("/similar-projects", l.NewPageServer(page.SimilarProjects))
	http.Handle("/htmltohlive", l.NewPageServer(tool.HTMLtoHLive))
	http.Handle("/demos", l.NewPageServer(page.Demos))
	http.Handle("/demos/editor", l.NewPageServer(page.DemoEditor))
	http.Handle("/demos/todo", l.NewPageServer(page.DemoToDo))
	http.Handle("/demos/data-table", demo.DataTable())
	http.Handle("/demos/data-table/source", l.NewPageServer(demo.DataTableSource))
	http.Handle("/demos/clickers", demo.Clickers())
	http.Handle("/demos/latency", demo.Latency())

	http.Handle("/hlivekit", l.NewPageServer(page.HLiveKitOverview))
	http.Handle("/hlivekit/component-list", l.NewPageServer(page.HLiveKitComponentList))
	http.Handle("/hlivekit/component-get-nodes", l.NewPageServer(page.HLiveKitComponentGetNodes))
	http.Handle("/hlivekit/focus", l.NewPageServer(page.HLiveKitFocus))
	http.Handle("/hlivekit/reset-field", l.NewPageServer(page.HLiveKitResetField))
	http.Handle("/hlivekit/diff-apply", l.NewPageServer(page.HLiveKitDiffApply))
	http.Handle("/hlivekit/element-visibility", l.NewPageServer(page.HLiveKitElementVisibility))
	http.Handle("/hlivekit/scroll", l.NewPageServer(page.HLiveKitScroll))
	http.Handle("/hlivekit/redirect", l.NewPageServer(page.HLiveKitRedirect))
	http.Handle("/hlivekit/preempt-disable", l.NewPageServer(page.HLiveKitPreemptDisable))
	http.Handle("/hlivekit/pubsub", l.NewPageServer(page.HLiveKitPubSub))
	http.Handle("/hlivekit/cache", l.NewPageServer(page.HLiveKitCache))

	http.Handle("/examples", l.NewPageServer(examples.Overview))
	http.Handle("/examples/click", l.NewPageServer(examples.Click))
	http.Handle("/examples/hover", l.NewPageServer(examples.Hover))
	http.Handle("/examples/diff-apply", l.NewPageServer(examples.DiffApply))
	http.Handle("/examples/animation", l.NewPageServer(examples.Animation))
	http.Handle("/examples/clock", l.NewPageServer(examples.Clock))
	http.Handle("/examples/background-work", l.NewPageServer(examples.BackgroundWork))
	http.Handle("/examples/sortable-list", l.NewPageServer(examples.SortableList))
	http.Handle("/examples/file-upload", l.NewPageServer(examples.FileUpload))
	http.Handle("/examples/initial-sync", l.NewPageServer(examples.InitialSync))
	http.Handle("/examples/local-render", l.NewPageServer(examples.LocalRender))
	http.Handle("/examples/session", l.NewPageServer(examples.Session))
	http.Handle("/examples/to-do-list", l.NewPageServer(examples.ToDoList))
	http.Handle("/examples/url-parameters", l.NewPageServer(examples.URLParameters))
	http.Handle("/examples/preempt", l.NewPageServer(examples.Preempt))
	http.Handle("/examples/pubsub", l.NewPageServer(examples.PubSub))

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
