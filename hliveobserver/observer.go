package hliveobserver

import (
	"context"
	_ "embed"
	"net/http"
	"slices"
	"strings"
	"time"

	l "github.com/SamHennessy/hlive"
)

const (
	defaultTitle          = "HLive Observer"
	defaultSampleInterval = time.Second
	minSampleInterval     = 250 * time.Millisecond
	// The dashboard's browser only sends clicks and search text
	maxMessageSize = 64 * 1024
	selfName       = "observer"
)

//go:embed observer.css
var observerCSS string

//go:embed observer.js
var observerJS string

// Sessions are the sessions of an app.
type Sessions struct {
	// Name is shown when there's more than one
	Name string
	// Store is usually the Sessions of a PageServer
	Store *l.PageSessionStore
}

// Link is shown at the top of the dashboard, to get back to your app for example.
type Link struct {
	Label string
	URL   string
}

// Config is what the dashboard shows and can do. All of it is optional.
type Config struct {
	Title    string
	Sessions []Sessions
	// Logs is shown on the logs tab, it has what you've sent to it using LogBuffer.Wrap
	Logs *LogBuffer
	// Traffic is shown on the logs tab, it has what has been through Traffic.Middleware
	Traffic *Traffic
	// Actions allows ending sessions, running the garbage collector, and clearing logs and traffic. It's off by default.
	Actions bool
	// SampleInterval is how often the runtime is measured for the charts. The default is a second.
	SampleInterval time.Duration
	// IncludeSelf also lists the dashboard's own sessions
	IncludeSelf bool
	Links       []Link
}

type observer struct {
	config  Config
	stores  []Sessions
	own     *l.PageSessionStore
	sampler *sampler
	build   buildInfo
}

// New makes the dashboard. Mount it at a path that ends with a slash, "/debug/hlive/" for example.
//
// It shows stack traces, logs, the paths that people are visiting, and more, so don't let just anyone use it: put it
// behind a login, or only listen on an address that the public can't reach.
//
// The context stops the measuring of the runtime.
func New(ctx context.Context, config Config) http.Handler {
	if config.Title == "" {
		config.Title = defaultTitle
	}

	if config.SampleInterval == 0 {
		config.SampleInterval = defaultSampleInterval
	}

	o := &observer{config: config, own: l.NewPageSessionStore(), build: readBuildInfo()}

	for _, sessions := range config.Sessions {
		if sessions.Store != nil {
			o.stores = append(o.stores, sessions)
		}
	}

	if config.IncludeSelf {
		o.stores = append(o.stores, Sessions{Name: selfName, Store: o.own})
	}

	o.sampler = newSampler(ctx, max(config.SampleInterval, minSampleInterval), o.measureApp)

	context.AfterFunc(ctx, func() { close(o.own.Done) })

	return o
}

func (o *observer) measureApp() (int, float64) {
	var sessions int

	for i := range o.stores {
		sessions += o.stores[i].Store.GetSessionCount()
	}

	var perSecond float64
	if o.config.Traffic != nil {
		perSecond = o.config.Traffic.Snapshot().PerSecond
	}

	return sessions, perSecond
}

// Tabs, in the order they're shown. The path is the last part of the URL.
var tabs = []struct {
	path  string
	name  string
	build func(v *view) l.Adder
}{
	{"", "Overview", overviewTab},
	{"sessions", "Sessions", sessionsTab},
	{"goroutines", "Goroutines", goroutinesTab},
	{"logs", "Logs & Traffic", logsTab},
	{"system", "System", systemTab},
}

func (o *observer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Only the last part, as we don't know where we've been mounted
	name := r.URL.Path[strings.LastIndexByte(r.URL.Path, '/')+1:]

	tab := slices.IndexFunc(tabs, func(t struct {
		path  string
		name  string
		build func(v *view) l.Adder
	},
	) bool {
		return t.path == name
	})
	if tab < 0 {
		http.NotFound(w, r)

		return
	}

	// It's out of date as soon as it's sent
	w.Header().Set("Cache-Control", "no-store")

	server := l.NewPageServerWithSessionStore(func() *l.Page { return o.page(tab) }, o.own)
	server.MaxMessageSize = maxMessageSize

	server.ServeHTTP(w, r)
}
