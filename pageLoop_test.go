package hlive_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	l "github.com/SamHennessy/hlive"
	"github.com/gorilla/websocket"
)

// testSession is a stand in for a browser
type testSession struct {
	t       *testing.T
	page    *l.Page
	receive chan l.MessageWS
	// Number of messages with DOM changes
	diffs atomic.Int64
	// Stop reading, like a slow browser
	paused atomic.Bool
	done   chan error
}

func connect(t *testing.T, page *l.Page) *testSession {
	t.Helper()

	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	s := &testSession{t: t, page: page, receive: make(chan l.MessageWS), done: make(chan error, 1)}
	send := make(chan l.MessageWS)

	go func() {
		for ctx.Err() == nil {
			if s.paused.Load() {
				time.Sleep(time.Millisecond)

				continue
			}

			select {
			case <-ctx.Done():
			case msg := <-send:
				if strings.HasPrefix(string(msg.Message), "d|") {
					s.diffs.Add(1)
				}
			}
		}
	}()

	mounted := make(chan struct{})
	page.HookMountAdd(func(context.Context, *l.Page) { close(mounted) })

	go func() { s.done <- page.ServeWS(ctx, "test", send, s.receive) }()

	select {
	case <-mounted:
	case <-time.After(5 * time.Second):
		t.Fatal("page didn't mount")
	}

	// The first render has been sent, but it may not have been counted yet
	time.Sleep(10 * time.Millisecond)

	return s
}

func (s *testSession) event(binding *l.EventBinding, value string) {
	s.t.Helper()

	msg, err := json.Marshal(map[string]any{"t": "e", "i": binding.ID, "d": map[string]string{"value": value}})
	if err != nil {
		s.t.Error(err)
	}

	select {
	case s.receive <- l.MessageWS{Message: msg}:
	case <-time.After(5 * time.Second):
		s.t.Error("event not accepted")
	}
}

func eventually(t *testing.T, what string, f func() bool) {
	t.Helper()

	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(2 * time.Millisecond) {
		if f() {
			return
		}
	}

	t.Fatal("timed out waiting for:", what)
}

func TestPageLoop_EventsInOrderOneAtATime(t *testing.T) {
	t.Parallel()

	const count = 1000

	var (
		got     []string
		running atomic.Int64
		handled atomic.Int64
	)

	binding := l.On("keyup", func(_ context.Context, e l.Event) {
		if running.Add(1) != 1 {
			t.Error("handlers overlap")
		}

		// No lock, the race detector will tell us if one is needed
		got = append(got, e.Value)

		running.Add(-1)
		handled.Add(1)
	})

	page := l.NewPage()
	page.DOM().Body().Add(l.C("input", binding))

	s := connect(t, page)

	for i := 0; i < count; i++ {
		s.event(binding, fmt.Sprintf("%04d", i))
	}

	eventually(t, "all events", func() bool { return handled.Load() == count })

	for i := 0; i < count; i++ {
		if want := fmt.Sprintf("%04d", i); got[i] != want {
			t.Fatalf("event %d: want %s, got %s", i, want, got[i])
		}
	}
}

func TestPageLoop_OnceOnlyRunsOnce(t *testing.T) {
	t.Parallel()

	var once, after atomic.Int64

	onceBinding := l.OnOnce("click", func(context.Context, l.Event) {
		time.Sleep(10 * time.Millisecond)
		once.Add(1)
	})
	afterBinding := l.On("click", func(context.Context, l.Event) { after.Add(1) })

	page := l.NewPage()
	page.DOM().Body().Add(l.C("button", onceBinding), l.C("button", afterBinding))

	s := connect(t, page)
	s.event(onceBinding, "")
	s.event(onceBinding, "")
	s.event(afterBinding, "")

	eventually(t, "last event", func() bool { return after.Load() == 1 })

	if n := once.Load(); n != 1 {
		t.Errorf("once handler ran %d times", n)
	}
}

func TestPageLoop_RenderFromMount(t *testing.T) {
	t.Parallel()

	page := l.NewPage()
	content := l.Box("before")

	c := l.CM("div", content)
	c.SetMount(func(ctx context.Context) {
		if page.GetSessionID() != "test" {
			t.Error("unexpected session id")
		}

		content.Set("after")
		l.Render(ctx)
		l.RenderComponent(ctx, c)
	})
	page.DOM().Body().Add(c)

	// Will time out if there's a deadlock
	connect(t, page)

	if tag := page.GetBrowserNodeByID(c.GetID()); tag == nil || tag.GetNodes().Get()[0] != "after" {
		t.Errorf("component not rendered: %#v", tag)
	}
}

func TestPageLoop_RenderPartWayThroughAHandler(t *testing.T) {
	t.Parallel()

	for name, render := range map[string]func(context.Context, l.Event){
		"page":      func(ctx context.Context, _ l.Event) { l.Render(ctx) },
		"component": func(ctx context.Context, e l.Event) { l.RenderComponent(ctx, e.Binding.Component) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			release := make(chan struct{})
			content := l.Box("idle")

			binding := l.On("click", func(ctx context.Context, e l.Event) {
				content.Set("loading")
				render(ctx, e)
				<-release
				content.Set("done")
			})

			page := l.NewPage()
			page.DOM().Body().Add(l.C("button", binding, content))

			s := connect(t, page)
			start := s.diffs.Load()
			s.event(binding, "")

			eventually(t, "loading", func() bool { return s.diffs.Load() == start+1 })
			close(release)
			eventually(t, "done", func() bool { return s.diffs.Load() == start+2 })
		})
	}
}

func TestPageLoop_RenderFromAGoroutine(t *testing.T) {
	t.Parallel()

	count := l.Box(0)

	c := l.CM("div", count)
	c.SetMount(func(ctx context.Context) {
		go func() {
			for ctx.Err() == nil {
				count.Lock(func(v int) int { return v + 1 })
				l.RenderComponent(ctx, c)
				time.Sleep(time.Millisecond)
			}
		}()
	})

	page := l.NewPage()
	page.DOM().Body().Add(c)

	s := connect(t, page)

	eventually(t, "renders", func() bool { return s.diffs.Load() > 20 })
}

func TestPageLoop_RenderDuringAnExternalRenderIsNotLost(t *testing.T) {
	t.Parallel()

	content := l.Box("before")

	var hold atomic.Bool

	holding, release := make(chan struct{}), make(chan struct{})

	c := l.C("div", content)
	page := l.NewPage()
	page.DOM().Body().Add(c)

	pp := l.NewPipelineProcessor("test_hold")
	pp.BeforeWalk = func(_ context.Context, _ io.Writer, node *l.NodeGroup) (*l.NodeGroup, error) {
		if hold.CompareAndSwap(true, false) {
			close(holding)
			<-release
		}

		return node, nil
	}
	page.PipelineDiff().Add(pp)

	var ctx context.Context

	page.HookMountAdd(func(c context.Context, _ *l.Page) { ctx = c })

	s := connect(t, page)
	start := s.diffs.Load()

	hold.Store(true)

	go page.RunDiffPipeline(context.Background(), io.Discard) //nolint:errcheck

	<-holding
	content.Set("after")
	l.Render(ctx)
	// Give the loop time to find that it can't render yet
	time.Sleep(20 * time.Millisecond)
	close(release)

	eventually(t, "render", func() bool { return s.diffs.Load() == start+1 })
}

func TestPageLoop_AfterRenderHookSeesEventContext(t *testing.T) {
	t.Parallel()

	type key struct{}

	var seen atomic.Int64

	binding := l.On("click", func(context.Context, l.Event) {})

	page := l.NewPage()
	page.DOM().Body().Add(l.C("button", binding))
	page.HookBeforeEventAdd(func(ctx context.Context, e l.Event) (context.Context, l.Event) {
		return context.WithValue(ctx, key{}, true), e
	})
	page.HookAfterRenderAdd(func(ctx context.Context, _ []l.Diff, _ chan<- l.MessageWS) {
		if ctx.Value(key{}) != nil {
			seen.Add(1)
		}
	})

	s := connect(t, page)

	for i := 0; i < 10; i++ {
		s.event(binding, "")
	}

	eventually(t, "hooks", func() bool { return seen.Load() == 10 })
}

func TestPageLoop_PanicEndsSession(t *testing.T) {
	t.Parallel()

	for name, handler := range map[string]func(add func(any)) l.EventHandler{
		"handler": func(func(any)) l.EventHandler {
			return func(context.Context, l.Event) { panic("boom") }
		},
		"mount": func(add func(any)) l.EventHandler {
			return func(context.Context, l.Event) {
				c := l.CM("div")
				c.SetMount(func(context.Context) { panic("boom") })
				add(c)
			}
		},
		"render in a goroutine": func(add func(any)) l.EventHandler {
			return func(ctx context.Context, _ l.Event) {
				c := l.CM("div")
				c.SetMount(func(context.Context) { panic("boom") })
				add(c)

				done := make(chan struct{})
				go func() {
					defer close(done)
					l.Render(ctx)
				}()
				<-done
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			page := l.NewPage()

			var unmounted atomic.Bool

			page.HookUnmountAdd(func(context.Context, *l.Page) { unmounted.Store(true) })

			binding := l.On("click", handler(func(el any) { page.DOM().Body().Add(el) }))
			page.DOM().Body().Add(l.C("button", binding))

			s := connect(t, page)
			s.event(binding, "")

			select {
			case err := <-s.done:
				if !errors.Is(err, l.ErrSessionPanic) || !strings.Contains(err.Error(), "boom") {
					t.Errorf("unexpected error: %v", err)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("session didn't end")
			}

			if !unmounted.Load() {
				t.Error("unmount hook not called")
			}
		})
	}
}

// A click in any of the pages changes, and renders, a component in all of them, starting with the first page
func linkedPages(t *testing.T, count int) ([]*testSession, []*l.EventBinding) {
	t.Helper()

	var (
		sessions []*testSession
		bindings []*l.EventBinding
		updates  = make([]func(), count)
	)

	for i := 0; i < count; i++ {
		content := l.Box(0)

		c := l.CM("div", content)
		c.SetMount(func(ctx context.Context) {
			updates[i] = func() {
				content.Lock(func(v int) int { return v + 1 })
				l.RenderComponent(ctx, c)
			}
		})

		binding := l.On("click", func(context.Context, l.Event) {
			for _, update := range updates {
				update()
			}
		})

		page := l.NewPage()
		page.DOM().Body().Add(c, l.C("button", binding))

		bindings = append(bindings, binding)
		sessions = append(sessions, connect(t, page))
	}

	return sessions, bindings
}

func TestPageLoop_SessionsRenderingEachOther(t *testing.T) {
	t.Parallel()

	sessions, bindings := linkedPages(t, 4)

	var wg sync.WaitGroup
	for i := range sessions {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for j := 0; j < 400; j++ {
				sessions[i].event(bindings[i], "")
			}
		}()
	}

	wg.Wait()
}

func TestPageLoop_SlowBrowserDoesNotBlockOtherSessions(t *testing.T) {
	t.Parallel()

	sessions, bindings := linkedPages(t, 2)
	sessions[0].paused.Store(true)
	// It could be waiting for one more message
	time.Sleep(5 * time.Millisecond)

	for i := 0; i < 20; i++ {
		start := sessions[1].diffs.Load()
		sessions[1].event(bindings[1], "")
		eventually(t, "other session to render", func() bool { return sessions[1].diffs.Load() > start })
	}
}

// All the way from a WebSocket client to the session being removed
func TestPageServer_PanicOnlyEndsThatSession(t *testing.T) {
	t.Parallel()

	store := newStore(t, 10)
	store.DisconnectTimeout = 0

	server := httptest.NewServer(l.NewPageServerWithSessionStore(func() *l.Page {
		page := l.NewPage()
		content := l.Box("before")
		page.DOM().Body().Add(
			l.C("button", l.On("click", func(context.Context, l.Event) { panic("boom") })),
			l.C("button", l.On("click", func(context.Context, l.Event) { content.Set("after") }), content),
		)

		return page
	}, store))
	defer server.Close()

	// html=1, head=2, title=3, body=4
	const panicEvent, okEvent = `{"t":"e","i":"5-1"}`, `{"t":"e","i":"6-1"}`

	dial := func() *websocket.Conn {
		conn, resp, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http")+"/?hlive=1", nil)
		if err != nil {
			t.Fatal(err)
		}

		resp.Body.Close()
		t.Cleanup(func() { conn.Close() })
		conn.SetReadDeadline(time.Now().Add(5 * time.Second)) //nolint:errcheck

		// Session id, then the first render
		for i := 0; i < 2; i++ {
			if _, _, err := conn.ReadMessage(); err != nil {
				t.Fatal(err)
			}
		}

		return conn
	}

	bad, good := dial(), dial()

	// Keep sending after the panic, that must not stop the session from being cleaned up
	for i := 0; i < 5; i++ {
		if err := bad.WriteMessage(websocket.TextMessage, []byte(panicEvent)); err != nil && i == 0 {
			t.Fatal(err)
		}
	}

	if _, _, err := bad.ReadMessage(); err == nil {
		t.Error("expected the connection to be closed")
	}

	if err := good.WriteMessage(websocket.TextMessage, []byte(okEvent)); err != nil {
		t.Fatal(err)
	}

	if _, msg, err := good.ReadMessage(); err != nil || !strings.HasPrefix(string(msg), "d|") {
		t.Errorf("other session stopped working: %q, %v", msg, err)
	}

	eventually(t, "session to be removed", func() bool { return store.GetSessionCount() == 1 })
}
