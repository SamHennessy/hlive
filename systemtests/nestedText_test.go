package systemtests_test

import (
	"context"
	"testing"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivetest"
)

// The browser combines text that's next to each other, even when it was added by different groups. We have to do the same, or
// what's after it is in a different position to where we think it is.
func TestText_NextToNestedGroup(t *testing.T) {
	t.Parallel()

	pageFn := func() *l.Page {
		count := l.NewLockBox(0)

		page := l.NewPage()
		page.DOM().Body().Add(
			l.C("button", l.Attrs{"id": "next"}, "Next", l.On("click", func(context.Context, l.Event) {
				count.Lock(func(v int) int { return v + 1 })
			})),
			l.T("p", "one ", l.G("two ", l.G("three")), l.T("b", l.Attrs{"id": "count"}, count), l.T("i", l.Attrs{"id": "after"}, "after")),
		)

		return page
	}

	h := setup(t, pageFn)
	defer h.teardown()

	hlivetest.ClickAndWait(t, h.pwpage, "#next")

	hlivetest.Diff(t, "1", hlivetest.TextContent(t, h.pwpage, "#count"))
	hlivetest.Diff(t, "after", hlivetest.TextContent(t, h.pwpage, "#after"))
}
