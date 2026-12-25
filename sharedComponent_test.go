package hlive_test

import (
	"context"
	"io"
	"strings"
	"sync/atomic"
	"testing"

	l "github.com/SamHennessy/hlive"
	"github.com/gorilla/websocket"
)

// A component can be on more than one page, each page numbers its own components so the IDs could clash
func TestPage_SharedComponent(t *testing.T) {
	t.Parallel()

	var shared, local, mounts, unmounts atomic.Int64

	click := func(n *atomic.Int64) *l.EventBinding {
		return l.On("click", func(context.Context, l.Event) { n.Add(1) })
	}

	c := l.CM("div", click(&shared))
	c.SetMount(func(context.Context) { mounts.Add(1) })
	c.SetUnmount(func(context.Context) { unmounts.Add(1) })

	text := l.Box("one")
	c.Add(text)

	var first atomic.Bool

	first.Store(true)

	refresh := make(chan func(), 2)

	_, server := newPageServer(t, 10, func() *l.Page {
		page := l.NewPage()

		if !first.Swap(false) {
			page.DOM().Body().Add(l.C("span", click(&local)))
		}

		page.DOM().Body().Add(c)
		page.HookMountAdd(func(ctx context.Context, _ *l.Page) {
			refresh <- func() { l.RenderComponent(ctx, c) }
		})

		return page
	})

	send := func(conn *websocket.Conn, id string) {
		t.Helper()

		if err := conn.WriteMessage(websocket.TextMessage, []byte(`{"t":"e","i":"`+id+`"}`)); err != nil {
			t.Fatal(err)
		}
	}

	connA, _ := dialPage(t, server)
	if c.GetID() != "5" {
		t.Fatalf("test needs the IDs to clash, got %q", c.GetID())
	}

	refreshA := <-refresh

	connB, _ := dialPage(t, server)

	if c.GetID() == "5" {
		t.Fatal("both components on the second page have the same ID")
	}

	// The first page still works with the ID that its browser has
	send(connA, "5-1")
	eventually(t, "click with the old ID", func() bool { return shared.Load() == 1 })

	send(connB, "5-1")
	eventually(t, "click on the local component", func() bool { return local.Load() == 1 })

	id := c.GetEventBindings()[0].ID
	send(connB, id)
	eventually(t, "click on the shared component", func() bool { return shared.Load() == 2 })

	// It gets the new ID when it's next rendered
	text.Set("two")
	refreshA()

	for {
		if msg := readString(t, connA); strings.HasPrefix(msg, "d|") && strings.Contains(msg, "|"+"t|dHdv") {
			break
		}
	}

	send(connA, id)
	eventually(t, "click with the new ID", func() bool { return shared.Load() == 3 })

	if m, u := mounts.Load(), unmounts.Load(); m != 2 || u != 0 {
		t.Errorf("want 2 mounts and 0 unmounts, got %d and %d", m, u)
	}
}

func TestPage_SharedComponentKeepsItsID(t *testing.T) {
	t.Parallel()

	c := l.C("div", l.On("click", func(context.Context, l.Event) {}))

	var ids []string

	for i := 0; i < 4; i++ {
		page := l.NewPage()
		page.DOM().Body().Add(c, l.C("p"))

		if _, err := page.RunRenderPipeline(context.Background(), io.Discard); err != nil {
			t.Fatal(err)
		}

		ids = append(ids, c.GetID())
	}

	// Only changes the first time that it's shared
	if ids[0] != "5" || ids[1] == ids[0] || ids[2] != ids[1] || ids[3] != ids[1] {
		t.Errorf("unexpected IDs: %v", ids)
	}
}
