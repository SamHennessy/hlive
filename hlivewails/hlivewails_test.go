package hlivewails

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/SamHennessy/hlive"
)

func newTestBridge() *Bridge {
	return &Bridge{routes: make(map[string]PageFunc), pages: make(map[string]*servedPage)}
}

func get(t *testing.T, handler http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))

	return rec
}

func TestHandlerServesFiles(t *testing.T) {
	t.Parallel()

	assets := fstest.MapFS{"assets/app.css": {Data: []byte("body {}")}}
	handler := newTestBridge().handler(http.FileServer(http.FS(assets)))

	if rec := get(t, handler, socketPath); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "WailsSocket") {
		t.Errorf("socket.js: %d %q", rec.Code, rec.Body.String())
	}

	rec := get(t, handler, ownRuntimePath)
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "application/javascript" ||
		!strings.Contains(rec.Body.String(), "WailsSocket") {
		t.Errorf("runtime.js: %d %q", rec.Code, rec.Header())
	}

	if rec := get(t, handler, "/assets/app.css"); rec.Code != http.StatusOK || rec.Body.String() != "body {}" {
		t.Errorf("an asset: %d %q", rec.Code, rec.Body.String())
	}

	for _, path := range []string{"/assets/missing.css", "/no-such-page"} {
		if rec := get(t, handler, path); rec.Code != http.StatusNotFound {
			t.Errorf("%s: %d", path, rec.Code)
		}
	}
}

func TestHandlerWithoutAssets(t *testing.T) {
	t.Parallel()

	if rec := get(t, newTestBridge().handler(nil), "/assets/app.css"); rec.Code != http.StatusNotFound {
		t.Errorf("got %d", rec.Code)
	}
}

func TestHandlerServesPages(t *testing.T) {
	t.Parallel()

	bridge := newTestBridge()

	var contexts []context.Context

	bridge.AddPage("/", func(ctx context.Context) *hlive.Page {
		contexts = append(contexts, ctx)

		page := hlive.NewPage()
		page.DOM().Body().Add("Hello from HLive")

		return page
	})

	handler := bridge.handler(nil)
	first, second := get(t, handler, "/").Body.String(), get(t, handler, "/").Body.String()

	for _, want := range []string{"Hello from HLive", `src="` + socketPath + `"`, `name="` + pageIDName + `"`} {
		if !strings.Contains(first, want) {
			t.Errorf("the page doesn't have %q:\n%s", want, first)
		}
	}

	// Each one is a page of its own, waiting for its window to connect
	if len(contexts) != 2 || len(bridge.pages) != 2 {
		t.Fatalf("made %d pages, and kept %d", len(contexts), len(bridge.pages))
	}

	for id, sp := range bridge.pages {
		if sp.connected {
			t.Error("a page is connected before its window has asked")
		}

		if strings.Contains(first, id) == strings.Contains(second, id) {
			t.Errorf("page ID %s should be in one of them", id)
		}
	}
}

// Wails asks for this on Android, instead of /.
func TestHandlerServesIndex(t *testing.T) {
	t.Parallel()

	bridge := newTestBridge()
	bridge.AddPage("/", func(context.Context) *hlive.Page { return hlive.NewPage() })

	if rec := get(t, bridge.handler(nil), "/index.html"); rec.Code != http.StatusOK {
		t.Errorf("got %d", rec.Code)
	}
}
