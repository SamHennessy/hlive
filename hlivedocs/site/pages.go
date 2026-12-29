// Package site lists the pages of the documentation site, and reads their content.
package site

import (
	"net/http"
	"strings"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivedocs/page"
	"github.com/SamHennessy/hlive/hlivedocs/page/demo"
	"github.com/SamHennessy/hlive/hlivedocs/page/examples"
	"github.com/SamHennessy/hlive/hlivedocs/page/tool"
	"github.com/SamHennessy/hlive/hlivedocs/sessions"
)

// Page is one documentation page of the site.
type Page struct {
	Path string
	// Handler serves the page
	Handler func() http.Handler
	// Static builds the page for reading its content, with no visitor
	Static func() *l.Page
	// Export is set for a page that's part of the plugin's reference docs
	Export bool
}

// Name is the page's name in file names.
func (p Page) Name() string {
	if p.Path == "/" {
		return "introduction"
	}

	return strings.ReplaceAll(strings.TrimPrefix(p.Path, "/"), "/", "-")
}

// Pages lists every documentation page. All of them are searchable. The demos that are apps of their own aren't here.
func Pages() []Page {
	return []Page{
		doc("/", page.Home),
		doc("/coding-agents", page.CodingAgents),
		guide("/tutorial", page.NewQuickStart(page.Tutorial)),
		doc("/concepts", page.Concepts),
		doc("/how-it-works", page.HowItWorks),
		doc("/plugins", page.Plugins),
		doc("/app-concepts", page.AppConcepts),
		guide("/macos-apps", page.NewQuickStart(page.MacOSApps)),
		doc("/ios-apps", page.IOSApps),
		guide("/android-apps", page.NewQuickStart(page.AndroidApps)),
		guide("/windows-apps", page.NewQuickStart(page.WindowsApps)),
		guide("/linux-apps", page.NewQuickStart(page.LinuxApps)),
		guide("/multi-platform", page.NewQuickStart(page.MultiPlatform)),
		doc("/debugging", page.Debugging),
		doc("/security", page.Security),
		doc("/known-issues", page.KnownIssues),
		doc("/inspiration", page.Inspiration),
		doc("/similar-projects", page.SimilarProjects),
		doc("/observer", page.Observer),
		searchOnly("/htmltohlive", tool.HTMLtoHLive),
		doc("/demos", page.Demos),
		doc("/demos/editor", page.DemoEditor),
		doc("/demos/todo", page.DemoToDo),
		doc("/demos/data-table/source", demo.DataTableSource),
		doc("/hlivekit", page.HLiveKitOverview),
		doc("/hlivekit/component-list", page.HLiveKitComponentList),
		doc("/hlivekit/component-get-nodes", page.HLiveKitComponentGetNodes),
		doc("/hlivekit/focus", page.HLiveKitFocus),
		doc("/hlivekit/reset-field", page.HLiveKitResetField),
		doc("/hlivekit/diff-apply", page.HLiveKitDiffApply),
		doc("/hlivekit/element-visibility", page.HLiveKitElementVisibility),
		doc("/hlivekit/scroll", page.HLiveKitScroll),
		doc("/hlivekit/redirect", page.HLiveKitRedirect),
		doc("/hlivekit/preempt-disable", page.HLiveKitPreemptDisable),
		doc("/hlivekit/pubsub", page.HLiveKitPubSub),
		doc("/hlivekit/cache", page.HLiveKitCache),
		doc("/examples", examples.Overview),
		doc("/examples/click", examples.Click),
		doc("/examples/hover", examples.Hover),
		doc("/examples/diff-apply", examples.DiffApply),
		doc("/examples/animation", examples.Animation),
		doc("/examples/clock", examples.Clock),
		doc("/examples/background-work", examples.BackgroundWork),
		doc("/examples/sortable-list", examples.SortableList),
		doc("/examples/file-upload", examples.FileUpload),
		doc("/examples/initial-sync", examples.InitialSync),
		doc("/examples/local-render", examples.LocalRender),
		doc("/examples/session", examples.Session),
		doc("/examples/to-do-list", examples.ToDoList),
		doc("/examples/url-parameters", examples.URLParameters),
		doc("/examples/preempt", examples.Preempt),
		doc("/examples/pubsub", examples.PubSub),
	}
}

func doc(path string, build func() *l.Page) Page {
	return Page{
		Path:    path,
		Handler: func() http.Handler { return l.NewPageServerWithSessionStore(build, sessions.Docs) },
		Static:  build,
		Export:  true,
	}
}

// searchOnly is a doc that's a tool, so it has nothing to put in the reference docs.
func searchOnly(path string, build func() *l.Page) Page {
	p := doc(path, build)
	p.Export = false

	return p
}

// guide is a page whose content depends on the reader's computer.
func guide(path string, g page.QuickStart) Page {
	return Page{
		Path:    path,
		Handler: g.Handler,
		Static:  g.Static,
		Export:  true,
	}
}
