package hliveobserver

import (
	"context"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivekit"
)

// row is a table row that's kept while its data is being shown.
type row struct {
	tr    *l.Component
	cells []*l.LockBox[string]
}

// newRow makes a row with a cell for each value that will be set, and then the extra cells.
func newRow(size int, extra ...any) *row {
	r := &row{tr: l.C("tr"), cells: make([]*l.LockBox[string], size)}

	for i := range r.cells {
		r.cells[i] = l.NewLockBox("")
		r.tr.Add(l.T("td", r.cells[i]))
	}

	r.tr.Add(extra...)

	return r
}

func (r *row) set(values ...string) {
	for i, value := range values {
		r.cells[i].Set(value)
	}
}

// keyedRows are the rows of a table. A row stays the same component for as long as its key is shown, so that the event
// bindings on it don't change. If they did, a click that was on its way would be lost.
type keyedRows[K comparable] struct {
	rows  map[K]*row
	group *l.NodeGroup
	// Keeps each cell on one line, for short values
	compact bool
}

// update shows a row for each key, in order. Make is called for keys that are new, and fill for all of them.
func (kr *keyedRows[K]) update(keys []K, create func(key K) *row, fill func(i int, r *row)) {
	rows := make(map[K]*row, len(keys))
	group := l.G()

	for i, key := range keys {
		r, ok := kr.rows[key]
		if !ok {
			r = create(key)
		}

		if fill != nil {
			fill(i, r)
		}

		rows[key] = r
		group.Add(r.tr)
	}

	kr.rows, kr.group = rows, group
}

// table is a table with the rows, and these headings. A heading can be a string or an element.
func (kr *keyedRows[K]) table(headings ...any) l.Adder {
	kr.group = l.G()
	head := l.T("tr")

	for _, heading := range headings {
		head.Add(l.T("th", heading))
	}

	table := l.T("table", l.T("thead", head), hlivekit.CGN("tbody", func() *l.NodeGroup { return kr.group }))
	if kr.compact {
		table.Add(l.Class("compact"))
	}

	return l.T("div", l.Class("scroll"), table)
}

// attrs are attributes from pairs of names and values. Use it instead of l.Attrs for more than one, as that's a map so the
// order changes each time, and the first render of a page has to be the same or HLive sends all of it again.
func attrs(pairs ...string) []l.Attributer {
	out := make([]l.Attributer, 0, len(pairs)/2) //nolint:mnd // pairs

	for i := 0; i+1 < len(pairs); i += 2 {
		out = append(out, l.NewAttribute(pairs[i], pairs[i+1]))
	}

	return out
}

// search is a text input that calls changed with what's typed.
func search(label string, changed func(value string)) l.Adder {
	return l.C("input", attrs("type", "search", "class", "search", "placeholder", label, "aria-label", label),
		l.On("input", func(_ context.Context, e l.Event) { changed(e.Value) }),
	)
}

// choose is a select with an option for each value, and its label. The first one is selected.
func choose(label string, options [][2]string, changed func(value string)) l.Adder {
	selector := l.C("select", l.Attrs{"aria-label": label},
		l.On("change", func(_ context.Context, e l.Event) { changed(e.Value) }),
	)

	for _, option := range options {
		selector.Add(l.T("option", l.Attrs{"value": option[0]}, option[1]))
	}

	return selector
}

// button calls clicked when it's clicked.
func button(label any, clicked func(), attrs ...any) *l.Component {
	b := l.C("button", l.Attrs{"type": "button"}, label,
		l.On("click", func(context.Context, l.Event) { clicked() }),
	)
	b.Add(attrs...)

	return b
}

// card is a titled box.
func card(title string, content ...any) l.Adder {
	c := l.T("section", l.Class("card"), l.T("h2", title))
	c.Add(content...)

	return c
}

// facts is a list of names and values.
func facts(pairs ...any) l.Adder {
	list := l.T("dl")

	for i := 0; i+1 < len(pairs); i += 2 {
		list.Add(l.T("div", l.T("dt", pairs[i]), l.T("dd", pairs[i+1])))
	}

	return list
}
