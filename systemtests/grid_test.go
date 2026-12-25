package systemtests_test

import (
	"context"
	"fmt"
	"testing"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivetest"
)

// Every cell is a new component on each page, so the browser has to find elements by an ID that the same message gave them.
func TestGrid_NewComponentsOnEachPage(t *testing.T) {
	t.Parallel()

	pageFn := func() *l.Page {
		clicked := l.NewLockBox("none")
		body := l.Box(l.G())
		current := 0

		show := func() {
			rows := l.G()

			for r := range 5 {
				row := l.C("tr")
				for c := range 3 {
					value := fmt.Sprintf("é%d-%d-%d", current, r, c)
					row.Add(l.C("td", value, l.On("click", func(context.Context, l.Event) { clicked.Set(value) })))
				}

				rows.Add(row)
			}

			body.Set(rows)
		}
		show()

		page := l.NewPage()
		page.DOM().Body().Add(
			l.C("button", l.Attrs{"id": "next"}, l.On("click", func(context.Context, l.Event) {
				current++
				show()
			}), "Next"),
			l.T("div", l.Attrs{"id": "clicked"}, clicked),
			l.T("table", l.T("tbody", l.Attrs{"id": "grid"}, body)),
		)

		return page
	}

	h := setup(t, pageFn)
	defer h.teardown()

	for range 3 {
		hlivetest.ClickAndWait(t, h.pwpage, "#next")
	}

	hlivetest.Diff(t, "é3-0-0", hlivetest.TextContent(t, h.pwpage, "#grid tr:first-child td:first-child"))
	hlivetest.Diff(t, "é3-4-2", hlivetest.TextContent(t, h.pwpage, "#grid tr:last-child td:last-child"))

	hlivetest.ClickAndWait(t, h.pwpage, "#grid tr:nth-child(3) td:nth-child(2)")

	hlivetest.Diff(t, "é3-2-1", hlivetest.TextContent(t, h.pwpage, "#clicked"))
}
