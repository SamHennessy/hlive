package hlivewails

import (
	"context"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/SamHennessy/hlive"
)

const testTimeout = 5 * time.Second

// eventBridge has a page with a button that counts its clicks, and returns what's sent to windows.
func eventBridge(t *testing.T) (*Bridge, <-chan eventMessage, <-chan context.Context) {
	t.Helper()

	down := make(chan eventMessage, 100)
	contexts := make(chan context.Context, 10)

	bridge := newTestBridge()
	bridge.emit = func(message eventMessage) { down <- message }

	bridge.AddPage("/", func(ctx context.Context) *hlive.Page {
		contexts <- ctx

		count := hlive.NewLockBox(0)

		page := hlive.NewPage()
		page.DOM().Body().Add(hlive.C("button", "Clicks: ", count, hlive.On("click", func(context.Context, hlive.Event) {
			count.Lock(func(v int) int { return v + 1 })
		})))

		return page
	})

	return bridge, down, contexts
}

var (
	findID      = regexp.MustCompile(`name="` + pageIDName + `"[^>]*content="([^"]+)"|content="([^"]+)"[^>]*name="` + pageIDName + `"`)
	findBinding = regexp.MustCompile(`hon="([^"|]+)`)
)

func servedID(t *testing.T, html string) string {
	t.Helper()

	match := findID.FindStringSubmatch(html)
	if match == nil {
		t.Fatalf("no page ID in:\n%s", html)
	}

	return match[1] + match[2]
}

// waitFor returns the first message that ok likes.
func waitFor(t *testing.T, down <-chan eventMessage, what string, ok func(eventMessage) bool) eventMessage {
	t.Helper()

	timeout := time.After(testTimeout)

	for {
		select {
		case message := <-down:
			if ok(message) {
				return message
			}
		case <-timeout:
			t.Fatalf("gave up waiting for %s", what)
		}
	}
}

func TestEventsServeAPage(t *testing.T) {
	t.Parallel()

	bridge, down, _ := eventBridge(t)
	html := get(t, bridge.handler(nil), "/").Body.String()
	id := servedID(t, html)

	bridge.receiveEvent(eventMessage{Page: id})

	first := waitFor(t, down, "the page to be ready", func(m eventMessage) bool { return strings.Contains(string(m.Data), "ready") })
	if first.Page != id || first.Closed {
		t.Errorf("got %+v", first)
	}

	// Out of order, so the first click has to wait
	binding := findBinding.FindStringSubmatch(html)
	if binding == nil {
		t.Fatalf("no binding in:\n%s", html)
	}

	click := []byte(`{"t":"e","i":"` + binding[1] + `"}`)
	bridge.receiveEvent(eventMessage{Page: id, Seq: 2, Data: click})
	bridge.receiveEvent(eventMessage{Page: id, Seq: 1, Data: click})

	waitFor(t, down, "two clicks", func(m eventMessage) bool { return strings.Contains(string(m.Data), "2") })
}

func TestEventsNumberMessages(t *testing.T) {
	t.Parallel()

	var sent []int

	conn := newEventConn("page", func(m eventMessage) { sent = append(sent, m.Seq) })

	for range 3 {
		if err := conn.Send([]byte("x")); err != nil {
			t.Fatal(err)
		}
	}

	if len(sent) != 3 || sent[0] != 0 || sent[2] != 2 {
		t.Errorf("got %v", sent)
	}

	for _, seq := range []int{1, 0} {
		conn.receive(eventMessage{Seq: seq, Data: []byte{byte('a' + seq)}})
	}

	for _, want := range []string{"a", "b"} {
		if got, err := conn.Receive(); err != nil || string(got) != want {
			t.Errorf("got %q %v, want %q", got, err, want)
		}
	}

	conn.close()

	if _, err := conn.Receive(); err == nil {
		t.Error("received from a closed connection")
	}

	if err := conn.Send(nil); err == nil {
		t.Error("sent to a closed connection")
	}
}

func TestEventsUnknownPage(t *testing.T) {
	t.Parallel()

	bridge, down, _ := eventBridge(t)
	bridge.receiveEvent(eventMessage{Page: "gone", Seq: 7})

	if m := waitFor(t, down, "an answer", func(eventMessage) bool { return true }); !m.Closed || m.Page != "gone" {
		t.Errorf("got %+v", m)
	}
}

// A web view that's reloaded doesn't say that the last page has gone.
func TestEventsNewPageReplacesTheLast(t *testing.T) {
	t.Parallel()

	bridge, down, contexts := eventBridge(t)
	handler := bridge.handler(nil)

	first := servedID(t, get(t, handler, "/").Body.String())
	firstCtx := <-contexts
	bridge.receiveEvent(eventMessage{Page: first})
	waitFor(t, down, "the first page", func(m eventMessage) bool { return m.Page == first })

	second := servedID(t, get(t, handler, "/").Body.String())
	secondCtx := <-contexts
	bridge.receiveEvent(eventMessage{Page: second})
	waitFor(t, down, "the first page to be closed", func(m eventMessage) bool { return m.Page == first && m.Closed })

	select {
	case <-firstCtx.Done():
	case <-time.After(testTimeout):
		t.Error("the first page's context wasn't canceled")
	}

	if secondCtx.Err() != nil {
		t.Error("the second page's context was canceled")
	}

	bridge.mu.Lock()
	defer bridge.mu.Unlock()

	if len(bridge.pages) != 1 || bridge.pages[second] == nil {
		t.Errorf("kept %d pages", len(bridge.pages))
	}
}
