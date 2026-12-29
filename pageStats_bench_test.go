package hlive_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	l "github.com/SamHennessy/hlive"
)

// BenchmarkPage_Click is a click that goes through the page loop, runs a handler, and sends a render.
func BenchmarkPage_Click(b *testing.B) {
	count := l.NewLockBox(0)
	click := l.On("click", func(context.Context, l.Event) {
		count.Lock(func(v int) int { return v + 1 })
	})
	page := l.NewPage()
	page.DOM().Body().Add(l.C("button", click), l.T("p", count))

	ctx, cancel := context.WithCancel(b.Context())
	defer cancel()

	send, receive := make(chan l.MessageWS, 1), make(chan l.MessageWS)

	go func() { _ = page.ServeWS(ctx, "bench", send, receive) }()

	waitFor := func(prefix string) {
		for !strings.HasPrefix(string((<-send).Message), prefix) {
			continue
		}
	}

	waitFor("s|ready")

	event, err := json.Marshal(map[string]string{"t": "e", "i": click.ID})
	if err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()

	for b.Loop() {
		receive <- l.MessageWS{Message: event}
		waitFor("d|")
	}
}
