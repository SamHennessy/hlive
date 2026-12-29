<!-- Generated from the hlivedocs pages by `make docs` in hlivedocs. Don't edit. -->

# Sortable List

Add, remove, and reorder rows without losing what's been typed into them.

## Sortable List

Each row is a component that's kept between renders. HLive finds it by its ID, so when the order changes the row is moved in the browser instead of being changed into a different one.

Type a note in a few rows and then use the buttons. To see that you don't lose focus either, turn on the timer and keep typing.

### Live Demo

[Open live demo in a new tab ↗](https://hlive.thefam.uk/examples/sortable-list/live)

### Source

```go
package examples

import (
	"context"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"time"

	l "github.com/SamHennessy/hlive"
	. "github.com/SamHennessy/hlive/hhtml"
)

// sortableRow keeps its component, so that it's the same one in every render.
type sortableRow struct {
	name string
	comp *l.Component
}

// SortableListDemo is a live, interactive instance of the Sortable List
// example, served for the "Live Demo" iframe.
func SortableListDemo() *l.Page {
	var (
		body = l.Box(l.G())
		// These are only used on the session loop, so they don't need a lock
		rows     []*sortableRow
		added    int
		shuffler context.CancelFunc
	)

	// Call this after changing rows
	update := func() {
		g := l.G()
		for _, row := range rows {
			g.Add(row.comp)
		}

		body.Set(g)
	}

	move := func(row *sortableRow, by int) {
		from := slices.Index(rows, row)

		to := from + by
		if from == -1 || to < 0 || to >= len(rows) {
			return
		}

		rows[from], rows[to] = rows[to], rows[from]
		update()
	}

	newRow := func(name string) *sortableRow {
		row := &sortableRow{name: name}
		row.comp = l.C("tr",
			Td(name),
			// We don't know what's typed in here, it's only in the browser
			Td(Input(Type("text"), Placeholder("Type a note"), l.Attrs{"aria-label": "Note for " + name})),
			Td(
				Button("↑", l.Attrs{"aria-label": "Move " + name + " up"},
					l.On("click", func(context.Context, l.Event) { move(row, -1) })), " ",
				Button("↓", l.Attrs{"aria-label": "Move " + name + " down"},
					l.On("click", func(context.Context, l.Event) { move(row, 1) })), " ",
				Button("Remove", l.Attrs{"aria-label": "Remove " + name},
					l.On("click", func(context.Context, l.Event) {
						rows = slices.DeleteFunc(rows, func(r *sortableRow) bool { return r == row })
						update()
					})),
			),
		)

		return row
	}

	shuffle := func() {
		rand.Shuffle(len(rows), func(i, j int) { rows[i], rows[j] = rows[j], rows[i] })
		update()
	}

	for _, name := range []string{"Apple", "Banana", "Cherry", "Damson", "Elderberry"} {
		rows = append(rows, newRow(name))
	}

	update()

	page := l.NewPage()
	describeDemo(page, "sortable-list")
	page.DOM().Head().Add(Link(Rel("stylesheet"), Href("https://cdn.simplecss.org/simple.min.css")))

	page.DOM().Body().Add(
		Header(
			H1("Sortable List"),
			P("Type a note, then change the order. It stays with its row."),
		),
		Main(
			P(
				Button(Id("add"), "Add to Top", l.On("click", func(context.Context, l.Event) {
					added++
					rows = slices.Insert(rows, 0, newRow(fmt.Sprint("New ", added)))
					update()
				})), " ",
				Button(Id("sort"), "Sort", l.On("click", func(context.Context, l.Event) {
					slices.SortFunc(rows, func(a, b *sortableRow) int { return strings.Compare(a.name, b.name) })
					update()
				})), " ",
				Button(Id("shuffle"), "Shuffle", l.On("click", func(context.Context, l.Event) { shuffle() })),
			),
			Label(
				Input(Id("auto"), Type("checkbox"), l.On("change", func(ctx context.Context, e l.Event) {
					if shuffler != nil {
						shuffler()
						shuffler = nil
					}

					if e.Selected {
						ctx, shuffler = context.WithCancel(ctx)
						go everyTwoSeconds(ctx, shuffle)
					}
				})),
				" Shuffle every 2 seconds, so you can see what happens while you're typing",
			),
			Table(
				Thead(Tr(Th("Name"), Th("Note"), Th("Actions"))),
				Tbody(Id("rows"), body),
			),
		),
	)

	return page
}

// everyTwoSeconds changes the page until ctx is canceled, that also happens when the user leaves.
func everyTwoSeconds(ctx context.Context, change func()) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			// We're not on the session loop here, so use Do to change the page
			l.Do(ctx, func(context.Context) {
				// It could have been stopped while this was waiting to run
				if ctx.Err() == nil {
					change()
				}
			})
		}
	}
}
```
