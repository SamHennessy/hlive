package systemtests_test

import (
	"context"
	"testing"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivetest"
)

func TestPanic_OnlyDisconnectsThatBrowser(t *testing.T) {
	t.Parallel()

	pageFn := func() *l.Page {
		count := l.Box(0)

		page := l.NewPage()
		page.DOM().Body().Add(
			l.T("div", l.Attrs{"id": "content"}, count),
			l.C("button", l.Attrs{"id": "btn"}, "Add", l.On("click", func(context.Context, l.Event) {
				count.Lock(func(v int) int { return v + 1 })
			})),
			l.C("button", l.Attrs{"id": "panic"}, "Panic", l.On("click", func(context.Context, l.Event) {
				panic("test panic")
			})),
		)

		return page
	}

	h := setup(t, pageFn)
	defer h.teardown()

	other := hlivetest.NewBrowserPage()
	defer other.Close()

	_, err := other.Goto(h.server.HTTPServer.URL)
	hlivetest.FatalOnErr(t, err)
	hlivetest.ClickAndWait(t, other, "#btn")

	hlivetest.ClickAndWait(t, h.pwpage, "#btn")
	hlivetest.Click(t, h.pwpage, "#panic")

	_, err = h.pwpage.WaitForFunction("() => hlive.conn.readyState === 3", nil)
	hlivetest.FatalOnErr(t, err)

	hlivetest.ClickAndWait(t, other, "#btn")
	hlivetest.Diff(t, "2", hlivetest.TextContent(t, other, "#content"))
}
