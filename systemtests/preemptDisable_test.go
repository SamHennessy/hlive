package systemtests_test

import (
	"context"
	"testing"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivekit"
	"github.com/SamHennessy/hlive/hlivetest"
)

// Once the handler is gone nothing would enable the button again
func TestPreemptDisable_Once(t *testing.T) {
	t.Parallel()

	n := newNetwork(t, l.NewPageServer(func() *l.Page {
		count, enabled := l.Box(0), l.Box(0)
		add := func(v int) int { return v + 1 }

		btn := l.C("button", l.Attrs{"id": "btn"}, "Once", hlivekit.PreemptDisableOn(
			l.OnOnce("click", func(context.Context, l.Event) { count.Lock(add) }),
		))

		page := l.NewPage()
		page.DOM().Body().Add(btn,
			l.T("p", l.Attrs{"id": "count"}, count),
			l.T("p", l.Attrs{"id": "enabled"}, enabled),
			l.C("button", l.Attrs{"id": "enable"}, "Enable", l.On("click", func(context.Context, l.Event) {
				btn.Add(l.AttrsOff{"disabled"})
				enabled.Lock(add)
			})),
		)

		return page
	}))
	page := openPage(t, n.URL)

	hlivetest.Click(t, page, "#btn")
	waitForJS(t, page, hasText("#count", "1"))
	waitForJS(t, page, `document.querySelector("#btn").disabled`)

	hlivetest.Click(t, page, "#enable")
	waitForJS(t, page, hasText("#enabled", "1"))
	waitForJS(t, page, `!document.querySelector("#btn").disabled`)

	hlivetest.Click(t, page, "#btn")
	// Anything that the last click did has happened by now
	hlivetest.Click(t, page, "#enable")
	waitForJS(t, page, hasText("#enabled", "2"))
	hlivetest.Diff(t, "1", hlivetest.TextContent(t, page, "#count"))

	hlivetest.Click(t, page, "#btn")

	if disabled, _ := eval(t, page, `document.querySelector("#btn").disabled`).(bool); disabled {
		t.Error("disabled by a click that has no handler")
	}
}

func TestPreemptDisable_FormIsSubmitted(t *testing.T) {
	t.Parallel()

	n := newNetwork(t, l.NewPageServer(func() *l.Page {
		page := l.NewPage()
		page.DOM().Body().Add(
			l.T("form", l.Attrs{"method": "get"},
				l.T("input", l.Attrs{"name": "q", "value": "sent"}),
				l.C("button", l.Attrs{"id": "submit", "type": "submit"}, "Go",
					hlivekit.PreemptDisableOn(l.On("click", func(context.Context, l.Event) {}))),
			),
		)

		return page
	}))
	page := openPage(t, n.URL)

	hlivetest.Click(t, page, "#submit")
	waitForJS(t, page, `location.search === "?q=sent"`)
}
