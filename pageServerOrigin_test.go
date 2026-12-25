package hlive_test

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	l "github.com/SamHennessy/hlive"
	"github.com/gorilla/websocket"
)

// Another site must not be able to open a page as the user, see it, or call its event handlers.
//
// Not parallel as it replaces a global. Parallel tests are paused until this has finished.
func TestPageServer_Origin(t *testing.T) { //nolint:paralleltest
	const host = "app.example:8080"

	allowSite := func(r *http.Request) bool { return r.Header.Get("Origin") == "https://www.example" }

	tests := []struct {
		name        string
		origin      string
		checkOrigin func(r *http.Request) bool
		allowed     bool
	}{
		{name: "same site", origin: "http://" + host, allowed: true},
		{name: "same site, using a proxy for TLS", origin: "https://" + host, allowed: true},
		{name: "not a browser", allowed: true},
		{name: "another site", origin: "http://evil.example"},
		{name: "another port", origin: "http://app.example:9090"},
		{name: "subdomain", origin: "http://sub." + host},
		{name: "sandboxed frame", origin: "null"},
		{name: "custom check, allowed", origin: "https://www.example", checkOrigin: allowSite, allowed: true},
		{name: "custom check, refused", origin: "https://evil.example", checkOrigin: allowSite},
	}

	for _, tt := range tests { //nolint:paralleltest
		// A new session, and continuing one
		for _, query := range []string{"/?hlive=1", "/?hlive=resume"} {
			t.Run(tt.name+" "+query, func(t *testing.T) {
				var mounted atomic.Bool

				ps, server := newPageServer(t, 1, func() *l.Page {
					c := l.CM("div")
					c.SetMount(func(context.Context) { mounted.Store(true) })

					page := l.NewPage()
					page.DOM().Body().Add(c)

					return page
				})
				ps.Upgrader.CheckOrigin = tt.checkOrigin

				logs := &bytes.Buffer{}
				original := l.Logger
				l.Logger = slog.New(slog.NewTextHandler(logs, nil))

				defer func() { l.Logger = original }()

				header := http.Header{"Host": {host}}
				if tt.origin != "" {
					header.Set("Origin", tt.origin)
				}

				conn, resp, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http")+query, header)
				if resp == nil {
					t.Fatal(err)
				}

				resp.Body.Close()

				if tt.allowed {
					if err != nil {
						t.Fatal("unexpected error:", err, resp.StatusCode)
					}

					conn.Close()
				} else if resp.StatusCode != http.StatusForbidden {
					t.Error("expected 403, got", resp.StatusCode)
				}

				// Waits for the request to finish, so that everything has been logged
				server.Close()

				if tt.allowed {
					if logs.Len() != 0 {
						t.Error("unexpected log:", logs)
					}

					return
				}

				if mounted.Load() {
					t.Error("the page was mounted")
				}

				for _, want := range []string{"level=WARN", "request origin not allowed", "origin=" + tt.origin, "host=" + host} {
					if !strings.Contains(logs.String(), want) {
						t.Errorf("expected %q in the log, got %q", want, logs)
					}
				}
			})
		}
	}
}
