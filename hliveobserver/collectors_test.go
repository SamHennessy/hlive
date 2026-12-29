package hliveobserver //nolint:testpackage // for things that are private

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	l "github.com/SamHennessy/hlive"
	"github.com/gorilla/websocket"
)

func TestLogBuffer(t *testing.T) {
	t.Parallel()

	buf := NewLogBuffer(3)

	var passedOn strings.Builder

	logger := slog.New(buf.Wrap(slog.NewTextHandler(&passedOn, nil)))
	logger.Info("one")
	logger.With("sess", "abc").WithGroup("req").Warn("two", "path", "/x", slog.Group("user", slog.Int("id", 7)))
	logger.Error("three")
	logger.Info("four")
	logger.Debug("not enabled")

	got := buf.Entries(slog.LevelDebug, "", 0)
	if len(got) != 3 || got[0].Message != "four" || got[2].Message != "two" || buf.Total() != 4 {
		t.Fatalf("unexpected entries: %+v", got)
	}

	if want := "sess=abc req.path=/x req.user.id=7"; got[2].Attrs != want {
		t.Errorf("attrs: want %q, got %q", want, got[2].Attrs)
	}

	if got := buf.Entries(slog.LevelWarn, "", 0); len(got) != 2 {
		t.Error("level filter:", got)
	}

	if got := buf.Entries(slog.LevelDebug, "ABC", 0); len(got) != 1 {
		t.Error("search:", got)
	}

	if got := buf.Entries(slog.LevelDebug, "", 1); len(got) != 1 {
		t.Error("limit:", got)
	}

	if !strings.Contains(passedOn.String(), "msg=one") {
		t.Error("not passed on:", passedOn.String())
	}

	buf.Clear()

	if len(buf.Entries(slog.LevelDebug, "", 0)) != 0 || buf.Total() != 0 {
		t.Error("not cleared")
	}
}

func TestTraffic(t *testing.T) {
	t.Parallel()

	traffic := NewTraffic(3)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /users/{id}", func(w http.ResponseWriter, _ *http.Request) {
		io.WriteString(w, "hello") //nolint:errcheck
	})
	mux.HandleFunc("/boom", func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) })

	server := httptest.NewServer(traffic.Middleware(mux))
	t.Cleanup(server.Close)

	for _, path := range []string{"/users/1", "/users/2", "/nope/1", "/boom"} {
		resp, err := http.Get(server.URL + path) //nolint:noctx
		if err == nil {
			resp.Body.Close()
		}
	}

	// The middleware records after the response has been sent
	deadline := time.Now().Add(5 * time.Second)
	for traffic.Snapshot().Total < 4 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}

	snap := traffic.Snapshot()
	if snap.Total < 4 || snap.Errors < 2 || len(snap.Recent) != 3 || snap.PerSecond == 0 {
		t.Fatalf("unexpected: %+v", snap)
	}

	routes := map[string]Route{}
	for _, route := range snap.Routes {
		routes[route.Route] = route
	}

	// The client tries the aborted one again, so it's not known how many of those there were
	if got := routes["GET /users/{id}"]; got.Count != 2 || got.Status2xx != 2 {
		t.Errorf("unexpected route: %+v", got)
	}

	if routes[routeNotFound].Status4xx != 1 || routes["/boom"].Status5xx == 0 {
		t.Errorf("unexpected routes: %+v", snap.Routes)
	}

	traffic.Clear()

	if snap := traffic.Snapshot(); snap.Total != 0 || len(snap.Routes) != 0 || len(snap.Recent) != 0 {
		t.Errorf("not cleared: %+v", snap)
	}
}

func TestTraffic_RouteLimit(t *testing.T) {
	t.Parallel()

	traffic := NewTraffic(1)
	for i := range maxDistinctRoutes + 10 {
		traffic.record(strings.Repeat("a", i+1), Request{Time: time.Now(), Status: http.StatusOK})
	}

	snap := traffic.Snapshot()
	if len(snap.Routes) != maxDistinctRoutes+1 || snap.Routes[0].Route != routeOther || snap.Routes[0].Count != 10 {
		t.Errorf("unexpected: %d routes, first %+v", len(snap.Routes), snap.Routes[0])
	}
}

func TestNormalizeRoute(t *testing.T) {
	t.Parallel()

	for path, want := range map[string]string{
		"/":               "/",
		"/users/12/posts": "/users/:id/posts",
		"/x/550e8400-e29b-41d4-a716-446655440000": "/x/:id",
		"/about/decade": "/about/decade",
		"/assets/app.0123456789abcdef0123456789.css": "/assets/app.0123456789abcdef0123456789.css",
	} {
		if got := normalizeRoute(path); got != want {
			t.Errorf("%s: want %s, got %s", path, want, got)
		}
	}
}

// A page, and its WebSocket, work behind the middleware.
func TestTraffic_HLive(t *testing.T) {
	t.Parallel()

	traffic := NewTraffic(0)
	ps := l.NewPageServer(func() *l.Page { return l.NewPage() })
	ps.Compress = true

	server := httptest.NewServer(traffic.Middleware(ps))
	t.Cleanup(server.Close)

	resp, err := http.Get(server.URL) //nolint:noctx
	if err != nil {
		t.Fatal(err)
	}

	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()

	if err != nil || !strings.Contains(string(body), "<html") {
		t.Fatal("bad page:", err, string(body))
	}

	conn, resp, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http")+"/?hlive=1", nil)
	if err != nil {
		t.Fatal(err)
	}

	resp.Body.Close()
	defer conn.Close()

	if _, _, err := conn.ReadMessage(); err != nil {
		t.Fatal(err)
	}

	if got := traffic.Snapshot().Total; got != 1 {
		t.Error("expected only the page to be recorded, got", got)
	}
}

func TestParseGoroutines(t *testing.T) {
	t.Parallel()

	groups, total := parseGoroutines(`goroutine profile: total 4
1 @ 0x1 0x2
#	0x1	runtime.gopark+0x1				/go/src/runtime/proc.go:1
#	0x2	github.com/SamHennessy/hlive.(*pageLoop).run+0x2	/src/hlive/pageLoop.go:80

3 @ 0x3
# labels: {"a":"b"}
#	0x3	net/http.(*conn).serve+0x3	/go/src/net/http/server.go:2
`)

	if total != 4 || len(groups) != 2 {
		t.Fatalf("unexpected: %d %+v", total, groups)
	}

	if g := groups[0]; g.count != 3 || g.category != categoryHTTP || g.location != "http/server.go:2" {
		t.Errorf("unexpected: %+v", g)
	}

	if g := groups[1]; g.category != categoryHLive || g.function != "github.com/SamHennessy/hlive.(*pageLoop).run" {
		t.Errorf("unexpected: %+v", g)
	}
}

func TestCollectGoroutines(t *testing.T) {
	t.Parallel()

	groups, total := collectGoroutines()
	if total == 0 || len(groups) == 0 || groups[0].stack == "" {
		t.Errorf("unexpected: %d %+v", total, groups)
	}
}

func TestReadBuildInfo_NoFlags(t *testing.T) {
	t.Parallel()

	for _, key := range []string{"-ldflags", "-gcflags", "CGO_LDFLAGS"} {
		if !secretSetting(key) {
			t.Error("should be left out:", key)
		}
	}

	if secretSetting("GOOS") || readBuildInfo().goVersion == "" {
		t.Error("unexpected")
	}
}
