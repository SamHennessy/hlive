package systemtests_test

import (
	"context"
	"sync/atomic"
	"testing"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivetest"
)

// What we send isn't encoded, so the browser has to get the characters that mean something in a message as they were
func TestEncoding_AwkwardCharacters(t *testing.T) {
	t.Parallel()

	const awkward = "a|b \\ c\\n d\\\\n\ne\n\nf 🙂 é € \\"

	pageFn := func() *l.Page {
		text := l.NewLockBox("start")

		attr := l.T("div", l.Attrs{"id": "attr", "title": "start"})
		parent := l.T("div", l.Attrs{"id": "parent"})

		page := l.NewPage()
		page.DOM().Body().Add(
			l.C("button", l.Attrs{"id": "btn"}, "Click Me",
				l.On("click", func(context.Context, l.Event) {
					text.Set(awkward)
					attr.Add(l.Attrs{"title": awkward})
					parent.Add(l.T("span", l.Attrs{"id": "new", "title": awkward}, awkward+"<&>"))
				}),
			),
			l.T("div", l.Attrs{"id": "text"}, text),
			attr,
			parent,
		)

		return page
	}

	h := setup(t, pageFn)
	defer h.teardown()

	hlivetest.ClickAndWait(t, h.pwpage, "#btn")

	hlivetest.Diff(t, awkward, hlivetest.TextContent(t, h.pwpage, "#text"))
	hlivetest.Diff(t, awkward, hlivetest.GetAttribute(t, h.pwpage, "#attr", "title"))
	hlivetest.Diff(t, awkward+"<&>", hlivetest.TextContent(t, h.pwpage, "#new"))
	hlivetest.Diff(t, awkward, hlivetest.GetAttribute(t, h.pwpage, "#new", "title"))
}

// The whole page is sent when what's rendered for the WebSocket isn't what the browser loaded
func TestEncoding_PageReplaced(t *testing.T) {
	t.Parallel()

	const awkward = "a|b \\ c\\n d\ne 🙂 é"

	var calls atomic.Int32

	pageFn := func() *l.Page {
		text := "start"
		if calls.Add(1) > 1 {
			text = awkward
		}

		page := l.NewPage()
		page.DOM().Body().Add(
			l.C("button", l.Attrs{"id": "btn"}, "Click Me", l.On("click", func(context.Context, l.Event) {})),
			l.T("div", l.Attrs{"id": "text", "title": text}, text),
		)

		return page
	}

	h := setup(t, pageFn)
	defer h.teardown()

	hlivetest.ClickAndWait(t, h.pwpage, "#btn")

	hlivetest.Diff(t, awkward, hlivetest.TextContent(t, h.pwpage, "#text"))
	hlivetest.Diff(t, awkward, hlivetest.GetAttribute(t, h.pwpage, "#text", "title"))
}
