package hlive_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	l "github.com/SamHennessy/hlive"
	"github.com/gorilla/websocket"
)

// statsApp is a page with buttons that do the things that are counted.
type statsApp struct {
	ps     *l.PageServer
	server *httptest.Server
	// Closed to let the slow handler finish
	release chan struct{}
	started chan struct{}

	click, slow, panics, again *l.EventBinding
}

func newStatsApp(t *testing.T) *statsApp {
	t.Helper()

	app := &statsApp{release: make(chan struct{}), started: make(chan struct{}, 1)}

	pageFn := func() *l.Page {
		count := l.NewLockBox(0)
		add := func() { count.Lock(func(v int) int { return v + 1 }) }

		// Every page numbers its components the same way, so these are the IDs for all of them
		app.click = l.On("click", func(context.Context, l.Event) { add() })
		app.slow = l.On("click", app.slowHandler)
		app.panics = l.On("click", func(context.Context, l.Event) { panic("on purpose") })
		app.again = l.On("click", func(ctx context.Context, _ l.Event) {
			l.Do(ctx, func(context.Context) { add() })
		})

		page := l.NewPage()
		page.DOM().Body().Add(
			l.C("button", app.click), l.C("button", app.slow), l.C("button", app.panics), l.C("button", app.again), count,
		)

		return page
	}

	app.ps, app.server = newPageServer(t, 10, pageFn)
	app.ps.Sessions.DisconnectTimeout = time.Minute

	return app
}

func (a *statsApp) slowHandler(context.Context, l.Event) {
	a.started <- struct{}{}
	<-a.release
}

func sendEvent(t *testing.T, conn *websocket.Conn, binding *l.EventBinding) {
	t.Helper()

	msg, err := json.Marshal(map[string]string{"t": "e", "i": binding.ID})
	if err != nil {
		t.Fatal(err)
	}

	if err := conn.WriteMessage(websocket.TextMessage, msg); err != nil {
		t.Fatal(err)
	}
}

// waitStats waits for the store to be as expected, and returns it.
func waitStats(t *testing.T, store *l.PageSessionStore, what string, ok func(s l.StoreSnapshot) bool) l.StoreSnapshot {
	t.Helper()

	deadline := time.Now().Add(5 * time.Second)

	for {
		snap := store.Snapshot()
		if ok(snap) {
			return snap
		}

		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s, got %+v", what, snap)
		}

		time.Sleep(time.Millisecond)
	}
}

func TestPageSessionStore_Snapshot(t *testing.T) {
	t.Parallel()

	app := newStatsApp(t)
	store := app.ps.Sessions
	conn, id := dialPage(t, app.server)

	snap := waitStats(t, store, "the first render", func(s l.StoreSnapshot) bool {
		return len(s.Sessions) == 1 && s.Sessions[0].Renders == 1 && s.Sessions[0].BusySince.IsZero()
	})

	sess := snap.Sessions[0]

	if sess.State != l.SessionConnected || sess.Path != "/" || sess.ConnectedAt.IsZero() || sess.Components != 8 { // The buttons, and html, head, title, and body
		t.Errorf("unexpected session: %+v", sess)
	}

	if sess.MessagesSent == 0 || sess.BytesSent == 0 {
		t.Errorf("nothing sent: %+v", sess)
	}

	if sess.LogID == "" || !strings.HasPrefix(id, sess.LogID) {
		t.Errorf("log ID %q isn't the start of the ID", sess.LogID)
	}

	if strings.Contains(fmt.Sprintf("%+v", snap), id) {
		t.Error("the snapshot has the whole session ID")
	}

	if snap.Count != 1 || snap.Started != 1 || snap.Limit != 10 || snap.InboxLimit == 0 {
		t.Errorf("unexpected store: %+v", snap)
	}

	sendEvent(t, conn, app.click)

	waitStats(t, store, "a click", func(s l.StoreSnapshot) bool {
		got := s.Sessions[0]

		return s.Events == 1 && got.Events == 1 && got.Renders == 2 && got.BytesReceived != 0 && got.Handler == ""
	})

	// The click, and then what it asked Do to run
	sendEvent(t, conn, app.again)

	waitStats(t, store, "Do", func(s l.StoreSnapshot) bool { return s.Sessions[0].Renders == 4 })
}

func TestPageSessionStore_SnapshotWhileBusy(t *testing.T) {
	t.Parallel()

	app := newStatsApp(t)
	store := app.ps.Sessions
	conn, _ := dialPage(t, app.server)

	sendEvent(t, conn, app.slow)
	waitFor(t, "the slow handler", app.started)
	sendEvent(t, conn, app.click)
	sendEvent(t, conn, app.click)

	snap := waitStats(t, store, "events to be waiting", func(s l.StoreSnapshot) bool { return s.Sessions[0].Waiting == 2 })

	if got := snap.Sessions[0]; got.BusySince.IsZero() || !strings.Contains(got.Handler, "slowHandler") {
		t.Errorf("expected it to be busy in slowHandler: %+v", got)
	}

	close(app.release)

	waitStats(t, store, "it to finish", func(s l.StoreSnapshot) bool {
		got := s.Sessions[0]

		return got.Waiting == 0 && got.Events == 3 && got.BusySince.IsZero()
	})
}

func TestPageSessionStore_SnapshotFromPageFunction(t *testing.T) {
	t.Parallel()

	got := make(chan l.StoreSnapshot, 1)
	release := make(chan struct{})

	var ps *l.PageServer

	ps, server := newPageServer(t, 10, func() *l.Page {
		// The session is locked while we're in here
		got <- ps.Sessions.Snapshot()
		<-release

		return l.NewPage()
	})

	dialed := make(chan struct{})

	go func() {
		defer close(dialed)

		conn, resp, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http")+"/?hlive=1", nil)
		if err != nil {
			t.Error(err)

			return
		}

		resp.Body.Close()
		conn.Close()
	}()

	select {
	case snap := <-got:
		if len(snap.Sessions) != 1 || snap.Sessions[0].State != l.SessionConnecting {
			t.Errorf("unexpected: %+v", snap)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Snapshot blocked")
	}

	if n := len(ps.Sessions.Snapshot().Sessions); n != 1 {
		t.Error("expected 1 session, got", n)
	}

	close(release)
	waitFor(t, "the dial", dialed)
}

func TestPageSessionStore_SnapshotResumeAndTimeout(t *testing.T) {
	t.Parallel()

	app := newStatsApp(t)
	store := app.ps.Sessions
	conn, id := dialPage(t, app.server)

	conn.Close()

	waitStats(t, store, "disconnect", func(s l.StoreSnapshot) bool {
		return s.Sessions[0].State == l.SessionDisconnected
	})

	again, resp, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(app.server.URL, "http")+"/?hlive=resume", http.Header{})
	if err != nil {
		t.Fatal(err)
	}

	resp.Body.Close()
	t.Cleanup(func() { again.Close() })

	if err := again.WriteJSON(map[string]any{"id": id, "received": 0}); err != nil {
		t.Fatal(err)
	}

	waitStats(t, store, "resume", func(s l.StoreSnapshot) bool {
		return s.Resumed == 1 && s.Sessions[0].State == l.SessionConnected && s.Sessions[0].OutboxMessages != 0
	})

	store.DisconnectTimeout = 0

	again.Close()

	waitStats(t, store, "timeout", func(s l.StoreSnapshot) bool {
		return s.TimedOut == 1 && s.Ended == 1 && s.Count == 0 && len(s.Sessions) == 0
	})
}

func TestPageSessionStore_SnapshotPanic(t *testing.T) {
	t.Parallel()

	app := newStatsApp(t)
	conn, _ := dialPage(t, app.server)

	sendEvent(t, conn, app.panics)

	waitStats(t, app.ps.Sessions, "the panic", func(s l.StoreSnapshot) bool { return s.Panics == 1 && s.Ended == 1 })
}

func TestPageSessionStore_End(t *testing.T) {
	t.Parallel()

	app := newStatsApp(t)
	store := app.ps.Sessions
	conn, _ := dialPage(t, app.server)

	number := store.Snapshot().Sessions[0].Number

	if store.End(number + 1000) {
		t.Error("ended a session that doesn't exist")
	}

	if !store.End(number) {
		t.Fatal("didn't end it")
	}

	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			break
		}
	}

	if snap := store.Snapshot(); snap.Count != 0 || snap.Ended != 1 || len(snap.Sessions) != 0 {
		t.Errorf("unexpected: %+v", snap)
	}
}

func TestPageSessionStore_SnapshotWaitingForRoom(t *testing.T) {
	t.Parallel()

	store := newStore(t, 1)
	first := store.New()

	got := make(chan struct{})

	go func() {
		store.New()
		close(got)
	}()

	waitStats(t, store, "one to be waiting", func(s l.StoreSnapshot) bool { return s.Waiting == 1 })
	store.Delete(first.GetID())
	waitFor(t, "a session", got)

	if n := store.Snapshot().Waiting; n != 0 {
		t.Error("still waiting:", n)
	}
}
