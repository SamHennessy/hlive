package systemtests_test

import (
	"context"
	"testing"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivetest"
)

func TestAsync_PageWorksWhileLoading(t *testing.T) {
	t.Parallel()

	release := make(chan struct{})

	pageFn := func() *l.Page {
		status := l.Box("idle")
		count := l.Box(0)

		page := l.NewPage()
		page.DOM().Body().Add(
			l.T("div", l.Attrs{"id": "status"}, status),
			l.T("div", l.Attrs{"id": "count"}, count),
			l.C("button", l.Attrs{"id": "load"}, "Load", l.On("click", func(ctx context.Context, _ l.Event) {
				status.Set("loading")

				l.Async(ctx,
					func(context.Context) (string, error) {
						<-release

						return "loaded", nil
					},
					func(_ context.Context, result string, _ error) { status.Set(result) },
				)
			})),
			l.C("button", l.Attrs{"id": "btn"}, "Add", l.On("click", func(context.Context, l.Event) {
				count.Lock(func(v int) int { return v + 1 })
			})),
		)

		return page
	}

	h := setup(t, pageFn)
	defer h.teardown()

	hlivetest.ClickAndWait(t, h.pwpage, "#load")
	hlivetest.Diff(t, "loading", hlivetest.TextContent(t, h.pwpage, "#status"))

	hlivetest.ClickAndWait(t, h.pwpage, "#btn")
	hlivetest.Diff(t, "1", hlivetest.TextContent(t, h.pwpage, "#count"))
	hlivetest.Diff(t, "loading", hlivetest.TextContent(t, h.pwpage, "#status"))

	close(release)

	_, err := h.pwpage.WaitForFunction("() => document.querySelector('#status').textContent === 'loaded'", nil)
	hlivetest.FatalOnErr(t, err)
}
