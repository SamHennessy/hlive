package hlive_test

import (
	"context"
	"io"
	"strconv"
	"strings"
	"testing"

	l "github.com/SamHennessy/hlive"
)

// A list that's changed while it's being rendered must not be a data race.
func TestPage_AddWhileRendering(t *testing.T) {
	t.Parallel()

	// A tag gives the render a copy of its children, but a group is shared
	list := l.G(l.T("li", "first"))
	page := l.NewPage()
	page.DOM().Body().Add(l.T("ul", list))

	done := make(chan struct{})

	go func() {
		defer close(done)

		for range 200 {
			list.Add(l.T("li", l.Class("item"), "more"))
		}
	}()

	for range 20 {
		if _, err := page.RunDiffPipeline(context.Background(), io.Discard); err != nil {
			t.Error(err)
		}
	}

	<-done
}

// BenchmarkPage_Grid shows the next page of a data grid, with 100 rows and 10 columns.
func BenchmarkPage_Grid(b *testing.B) {
	click := func(context.Context, l.Event) {}

	grid := func(cell func(i int) any) *l.NodeGroup {
		rows := l.G()

		for r := range 100 {
			row := l.T("tr")
			for c := range 10 {
				row.Add(cell(r*10 + c))
			}

			rows.Add(row)
		}

		return rows
	}

	value := func(page, i int) string { return "value " + strconv.Itoa(page*1000+i) }

	boxes := make([]*l.LockBox[string], 1000)
	for i := range boxes {
		boxes[i] = l.NewLockBox("")
	}

	for name, newBody := range map[string]func() (any, func(page int)){
		"tags": func() (any, func(int)) {
			body := l.Box(l.G())

			return body, func(page int) {
				body.Set(grid(func(i int) any { return l.T("td", value(page, i)) }))
			}
		},
		"new components": func() (any, func(int)) {
			body := l.Box(l.G())

			return body, func(page int) {
				body.Set(grid(func(i int) any { return l.C("td", value(page, i), l.On("click", click)) }))
			}
		},
		"reused components": func() (any, func(int)) {
			return grid(func(i int) any { return l.C("td", boxes[i], l.On("click", click)) }), func(page int) {
				for i := range boxes {
					boxes[i].Set(value(page, i))
				}
			}
		},
	} {
		b.Run(name, func(b *testing.B) {
			body, show := newBody()
			current := 0
			page := l.NewPage()
			// html=1, head=2, title=3, body=4, button=5
			page.DOM().Body().Add(l.C("button", l.On("click", func(context.Context, l.Event) {
				current++
				show(current)
			})), l.T("table", l.T("tbody", body)))

			ctx, cancel := context.WithCancel(b.Context())
			defer cancel()

			send, receive := make(chan l.MessageWS, 1), make(chan l.MessageWS)

			go func() { _ = page.ServeWS(ctx, "bench", send, receive) }()

			next := func() int {
				for {
					message := (<-send).Message
					if strings.HasPrefix(string(message[:2]), "d|") {
						return len(message)
					}
				}
			}
			next()

			size := 0

			b.ReportAllocs()

			for b.Loop() {
				receive <- l.MessageWS{Message: []byte(`{"t":"e","i":"5-1"}`)}

				size = next()
			}

			b.ReportMetric(float64(size), "B/message")
		})
	}
}
