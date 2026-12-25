package systemtests_test

import (
	"context"
	"testing"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivetest"
)

func TestHTML_Update(t *testing.T) {
	t.Parallel()

	pageFn := func() *l.Page {
		content := l.Box(l.HTML("<b>old</b>"))
		steps := []l.HTML{"<i>new</i>", "", "<u>back</u>"}

		page := l.NewPage()

		page.DOM().Body().Add(
			l.T("div", l.Attrs{"id": "content"}, content, l.T("span", "after")),
			l.C("button", l.Attrs{"id": "btn"}, "Next",
				l.On("click", func(_ context.Context, _ l.Event) {
					content.Set(steps[0])
					steps = steps[1:]
				})),
		)

		return page
	}

	h := setup(t, pageFn)
	defer h.teardown()

	for _, want := range []string{
		"<b>old</b><span>after</span>",
		"<i>new</i><span>after</span>",
		"<span>after</span>",
		"<u>back</u><span>after</span>",
	} {
		got, err := h.pwpage.Locator("#content").InnerHTML()
		hlivetest.FatalOnErr(t, err)
		hlivetest.Diff(t, want, got)

		if want != "<u>back</u><span>after</span>" {
			hlivetest.ClickAndWait(t, h.pwpage, "#btn")
		}
	}
}
