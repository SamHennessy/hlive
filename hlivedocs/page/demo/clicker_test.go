package demo

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// The counters are shared by every page, so one that keeps hold of a page after its session has ended keeps it forever.
func TestClickersForgetClosedPages(t *testing.T) {
	counts := make([]*counter, 250)
	for i := range counts {
		counts[i] = newCounter()
	}

	server := httptest.NewServer(clickerServer(counts))
	defer server.Close()

	listeners := func() (total int) {
		for _, c := range counts {
			c.mu.Lock()
			total += len(c.listeners)
			c.mu.Unlock()
		}

		return total
	}

	waitFor := func(want int) {
		t.Helper()

		for start := time.Now(); listeners() != want; time.Sleep(10 * time.Millisecond) {
			if time.Since(start) > 10*time.Second {
				t.Fatalf("got %d listeners, want %d", listeners(), want)
			}
		}
	}

	var conns []*websocket.Conn

	for range 2 {
		conn, res, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http")+"?hlive=1", nil)
		if err != nil {
			t.Fatal(err)
		}

		res.Body.Close()

		// The page is only sent while it's being read
		go func() {
			for {
				if _, _, err := conn.ReadMessage(); err != nil {
					return
				}
			}
		}()

		conns = append(conns, conn)
	}

	waitFor(2 * len(counts))

	// A click still tells the pages that are open
	counts[0].inc()

	for _, conn := range conns {
		conn.Close()
	}

	waitFor(0)
}
