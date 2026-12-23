package hlive_test

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	l "github.com/SamHennessy/hlive"
	"github.com/gorilla/websocket"
)

func newPageServer(t *testing.T, limit uint32, pageFn func() *l.Page) (*l.PageServer, *httptest.Server) {
	t.Helper()

	store := newStore(t, limit)
	store.DisconnectTimeout = 0

	ps := l.NewPageServerWithSessionStore(pageFn, store)
	server := httptest.NewServer(ps)
	t.Cleanup(server.Close)

	return ps, server
}

// dialPage connects and waits for the first render
func dialPage(t *testing.T, server *httptest.Server) (*websocket.Conn, string) {
	t.Helper()

	conn, resp, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http")+"/?hlive=1", nil)
	if err != nil {
		t.Fatal(err)
	}

	resp.Body.Close()
	t.Cleanup(func() { conn.Close() })
	conn.SetReadDeadline(time.Now().Add(5 * time.Second)) //nolint:errcheck

	_, msg, err := conn.ReadMessage()
	if err != nil {
		t.Fatal(err)
	}

	if _, _, err := conn.ReadMessage(); err != nil {
		t.Fatal(err)
	}

	return conn, strings.TrimSpace(strings.TrimPrefix(string(msg), "s|id|"))
}

func waitFor(t *testing.T, what string, c <-chan struct{}) {
	t.Helper()

	select {
	case <-c:
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for:", what)
	}
}

func TestPageSession_UnmountAfterTheHandlerHasFinished(t *testing.T) {
	t.Parallel()

	var running, componentDone atomic.Bool

	started, unmounted := make(chan struct{}), make(chan struct{})

	_, server := newPageServer(t, 10, func() *l.Page {
		c := l.CM("div")
		c.SetUnmount(func(ctx context.Context) {
			if running.Load() {
				t.Error("unmount overlaps an event handler")
			}

			// It must be possible to use the context, to save something for example
			if ctx.Err() != nil {
				t.Error("unmount context:", ctx.Err())
			}

			componentDone.Store(true)
		})

		page := l.NewPage()
		page.HookUnmountAdd(func(context.Context, *l.Page) {
			if !componentDone.Load() {
				t.Error("page unmounted before its components")
			}

			close(unmounted)
		})
		page.DOM().Body().Add(c, l.C("button", l.On("click", func(ctx context.Context, _ l.Event) {
			running.Store(true)
			close(started)
			<-ctx.Done()
			time.Sleep(50 * time.Millisecond)
			running.Store(false)
		})))

		return page
	})

	conn, _ := dialPage(t, server)
	// html=1, head=2, title=3, body=4, div=5
	if err := conn.WriteMessage(websocket.TextMessage, []byte(`{"t":"e","i":"6-1"}`)); err != nil {
		t.Fatal(err)
	}

	waitFor(t, "handler", started)
	conn.Close()
	waitFor(t, "unmount", unmounted)
}

func TestPageSession_StuckUnmountOnlyAffectsItself(t *testing.T) {
	t.Parallel()

	release := make(chan struct{})
	t.Cleanup(func() { close(release) })

	ps, server := newPageServer(t, 10, func() *l.Page {
		c := l.CM("div")
		c.SetUnmount(func(context.Context) { <-release })

		page := l.NewPage()
		page.DOM().Body().Add(c)

		return page
	})

	for i := 0; i < 3; i++ {
		conn, _ := dialPage(t, server)
		conn.Close()
	}

	eventually(t, "sessions to be removed", func() bool { return ps.Sessions.GetSessionCount() == 0 })
}

func TestPageSession_UnmountPanic(t *testing.T) {
	t.Parallel()

	var others atomic.Int64

	_, server := newPageServer(t, 10, func() *l.Page {
		page := l.NewPage()

		for i := 0; i < 5; i++ {
			c := l.CM("div")
			c.SetUnmount(func(context.Context) {
				if i == 2 {
					panic("boom")
				}

				others.Add(1)
			})
			page.DOM().Body().Add(c)
		}

		return page
	})

	conn, _ := dialPage(t, server)
	conn.Close()

	eventually(t, "other components to be unmounted", func() bool { return others.Load() == 4 })
	// Still serving
	dialPage(t, server)
}

func TestPageSession_Delete(t *testing.T) {
	t.Parallel()

	unmounted := make(chan struct{})

	ps, server := newPageServer(t, 10, func() *l.Page {
		c := l.CM("div")
		c.SetUnmount(func(context.Context) { close(unmounted) })

		page := l.NewPage()
		page.DOM().Body().Add(c)

		return page
	})

	conn, id := dialPage(t, server)
	ps.Sessions.Delete(id)
	waitFor(t, "unmount", unmounted)

	if _, _, err := conn.ReadMessage(); !websocket.IsCloseError(err, websocket.CloseGoingAway) {
		t.Error("connection not closed:", err)
	}

	if n := ps.Sessions.GetSessionCount(); n != 0 {
		t.Errorf("want 0 sessions, got %d", n)
	}
}

func TestPageSession_FailedUpgradeDoesNotUseASession(t *testing.T) {
	t.Parallel()

	ps, server := newPageServer(t, 1, func() *l.Page { return l.NewPage() })
	ps.Sessions.DisconnectTimeout = time.Hour

	// Not a WebSocket request
	resp, err := http.Get(server.URL + "/?hlive=1") //nolint:noctx
	if err != nil {
		t.Fatal(err)
	}

	resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("unexpected status: %d", resp.StatusCode)
	}

	eventually(t, "session to be removed", func() bool { return ps.Sessions.GetSessionCount() == 0 })
}

func TestPageServer_MaxMessageSize(t *testing.T) {
	t.Parallel()

	var clicks atomic.Int64

	ps, server := newPageServer(t, 10, func() *l.Page {
		page := l.NewPage()
		page.DOM().Body().Add(l.C("button", l.On("click", func(context.Context, l.Event) { clicks.Add(1) })))

		return page
	})
	ps.MaxMessageSize = 1000

	message := func(size int) []byte {
		msg := `{"t":"e","i":"5-1","d":{"value":""}}`

		return []byte(strings.Replace(msg, `""`, `"`+strings.Repeat("a", size-len(msg))+`"`, 1))
	}

	conn, _ := dialPage(t, server)

	if err := conn.WriteMessage(websocket.TextMessage, message(1000)); err != nil {
		t.Fatal(err)
	}

	eventually(t, "message at the limit", func() bool { return clicks.Load() == 1 })

	if err := conn.WriteMessage(websocket.TextMessage, message(1001)); err != nil {
		t.Fatal(err)
	}

	if _, _, err := conn.ReadMessage(); !websocket.IsCloseError(err, websocket.CloseMessageTooBig) {
		t.Error("unexpected error:", err)
	}

	eventually(t, "session to be removed", func() bool { return ps.Sessions.GetSessionCount() == 0 })

	if n := clicks.Load(); n != 1 {
		t.Errorf("want 1 click, got %d", n)
	}
}

// brokenListener makes connections that can stop accepting writes. Reads don't fail, as when a browser disappears
// without closing the connection.
type brokenListener struct {
	net.Listener

	broken atomic.Bool
}

func (b *brokenListener) Accept() (net.Conn, error) {
	conn, err := b.Listener.Accept()

	return &brokenConn{Conn: conn, broken: &b.broken}, err
}

type brokenConn struct {
	net.Conn

	broken *atomic.Bool
}

func (c *brokenConn) Write(b []byte) (int, error) {
	if c.broken.Load() {
		return 0, errors.New("write failed")
	}

	return c.Conn.Write(b)
}

func TestPageSession_EndsWhenWritesFail(t *testing.T) {
	t.Parallel()

	unmounted := make(chan struct{})
	store := newStore(t, 10)
	store.DisconnectTimeout = 0

	server := httptest.NewUnstartedServer(l.NewPageServerWithSessionStore(func() *l.Page {
		count := l.Box(0)
		c := l.CM("div", count)
		c.SetMount(func(ctx context.Context) {
			go func() {
				for ctx.Err() == nil {
					l.Do(ctx, func(context.Context) { count.Lock(func(v int) int { return v + 1 }) })
					time.Sleep(5 * time.Millisecond)
				}
			}()
		})
		c.SetUnmount(func(context.Context) { close(unmounted) })

		page := l.NewPage()
		page.DOM().Body().Add(c)

		return page
	}, store))
	listener := &brokenListener{Listener: server.Listener}
	server.Listener = listener
	server.Start()
	t.Cleanup(server.Close)

	dialPage(t, server)
	listener.broken.Store(true)

	waitFor(t, "unmount", unmounted)
	eventually(t, "session to be removed", func() bool { return store.GetSessionCount() == 0 })
}

func dialReconnect(t *testing.T, server *httptest.Server, id, token string, received int) *websocket.Conn {
	t.Helper()

	conn, resp, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http")+"/?hlive="+id, nil)
	if err != nil {
		t.Fatal(err)
	}

	resp.Body.Close()
	t.Cleanup(func() { conn.Close() })
	conn.SetReadDeadline(time.Now().Add(5 * time.Second)) //nolint:errcheck

	if err := conn.WriteJSON(map[string]any{"token": token, "received": received}); err != nil {
		t.Fatal(err)
	}

	return conn
}

func readString(t *testing.T, conn *websocket.Conn) string {
	t.Helper()

	_, msg, err := conn.ReadMessage()
	if err != nil {
		t.Fatal(err)
	}

	return string(msg)
}

func TestPageSession_Resume(t *testing.T) {
	t.Parallel()

	unmounted := make(chan struct{})

	ps, server := newPageServer(t, 10, func() *l.Page {
		page := l.NewPage()
		page.HookUnmountAdd(func(context.Context, *l.Page) { close(unmounted) })

		return page
	})
	ps.Sessions.DisconnectTimeout = 2 * time.Second

	conn, resp, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http")+"/?hlive=1&hresume=1", nil)
	if err != nil {
		t.Fatal(err)
	}

	resp.Body.Close()

	token := strings.TrimPrefix(readString(t, conn), "r|token|")
	id := strings.TrimPrefix(readString(t, conn), "s|id|")
	render := readString(t, conn)

	if len(token) < 20 || strings.Contains(token, id) {
		t.Errorf("unexpected token: %q", token)
	}

	// The ID isn't a secret, so it must not be enough
	for name, bad := range map[string]*websocket.Conn{
		"no token":      dialReconnect(t, server, id, "", 2),
		"wrong token":   dialReconnect(t, server, id, token+"x", 2),
		"wrong session": dialReconnect(t, server, "x", token, 2),
	} {
		if _, _, err := bad.ReadMessage(); !websocket.IsCloseError(err, 4001) {
			t.Errorf("%s: unexpected error: %v", name, err)
		}
	}

	// Still connected
	if err := conn.WriteMessage(websocket.TextMessage, []byte(`{"t":"l"}`)); err != nil {
		t.Fatal(err)
	}

	time.Sleep(50 * time.Millisecond)

	next := dialReconnect(t, server, id, token, 1)
	if got := readString(t, next); got != "r|ok|1" {
		t.Errorf("unexpected message: %q", got)
	}

	if got := readString(t, next); got != render {
		t.Errorf("want missed render, got: %q", got)
	}

	if _, _, err := conn.ReadMessage(); err == nil {
		t.Error("old connection is still open")
	}

	select {
	case <-unmounted:
		t.Fatal("session ended")
	default:
	}

	next.Close()
	waitFor(t, "session to end", unmounted)
}

// The time to reconnect starts when the browser disconnects, it doesn't matter how long it's been since the last event
func TestPageSession_DisconnectTimeout(t *testing.T) {
	t.Parallel()

	ps, server := newPageServer(t, 10, func() *l.Page { return l.NewPage() })
	ps.Sessions.DisconnectTimeout = 2 * time.Second

	conn, _ := dialPage(t, server)

	time.Sleep(2500 * time.Millisecond)
	conn.Close()
	time.Sleep(1200 * time.Millisecond)

	if got := ps.Sessions.GetSessionCount(); got != 1 {
		t.Error("session ended too soon")
	}

	eventually(t, "session to end", func() bool { return ps.Sessions.GetSessionCount() == 0 })
}
