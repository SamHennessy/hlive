package hlive //nolint:testpackage // for things that are private

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// When a browser reconnects twice writePump can be told about the connections in the wrong order
func TestPageSession_ResumeOutOfOrder(t *testing.T) {
	t.Parallel()

	accepted := make(chan *websocket.Conn, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upgrader := websocket.Upgrader{}
		if ws, err := upgrader.Upgrade(w, r, nil); err == nil {
			accepted <- ws
		}
	}))
	t.Cleanup(server.Close)

	dial := func() (*sessionConn, *websocket.Conn) {
		t.Helper()

		browser, resp, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http"), nil)
		if err != nil {
			t.Fatal(err)
		}

		resp.Body.Close()

		ws := <-accepted

		t.Cleanup(func() { browser.Close(); ws.Close() })

		return newSessionConn(ws), browser
	}

	older, _ := dial()
	newer, browser := dial()

	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	sess := &PageSession{
		logger: slog.New(slog.DiscardHandler), ctxInitial: ctx, conn: newer, connected: true,
		Send: make(chan MessageWS), resumes: make(chan sessionResume), ackedChanged: make(chan struct{}, 1),
		stats: &sessionStats{},
	}

	go sess.writePump(nil)

	// The older one was closed when the newer one replaced it
	older.ws.Close()

	sess.resumes <- sessionResume{conn: newer}
	sess.resumes <- sessionResume{conn: older}
	sess.Send <- MessageWS{Message: []byte("hello")}

	browser.SetReadDeadline(time.Now().Add(5 * time.Second)) //nolint:errcheck

	for _, want := range []string{"r|ok|0", "hello"} {
		_, got, err := browser.ReadMessage()
		if err != nil {
			t.Fatalf("waiting for %q: %v", want, err)
		}

		if string(got) != want {
			t.Errorf("want %q, got %q", want, got)
		}
	}
}
