package main

import (
	"context"
	"strconv"
	"time"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivedocs/examples/todo/todo"
	"github.com/SamHennessy/hlive/hlivekit"
	"github.com/SamHennessy/hlive/hlivewails"
)

// How long a snackbar is shown for. Material Design says between 4 and 10 seconds.
const snackbarTime = 6 * time.Second

// Icons from Material Icons, https://fonts.google.com/icons
const (
	iconAdd        = "M19 13h-6v6h-2v-6H5v-2h6V5h2v6h6v2z"
	iconCheck      = "M9 16.17 4.83 12l-1.42 1.41L9 19 21 7l-1.41-1.41z"
	iconClear      = "M15 16h4v2h-4zm0-8h7v2h-7zm0 4h6v2h-6zM3 18c0 1.1.9 2 2 2h6c1.1 0 2-.9 2-2V8H3v10zM14 5h-3l-1-1H6L5 5H2v2h12z"
	iconDelete     = "M6 19c0 1.1.9 2 2 2h8c1.1 0 2-.9 2-2V7H6v12zM19 4h-3.5l-1-1h-5l-1 1H5v2h14V4z"
	iconViewBox24  = `<svg viewBox="0 0 24 24" aria-hidden="true"><path d="`
	iconViewBoxEnd = `"/></svg>`
)

// Page is the to-do list for an Android phone, using Material Design 3. It has a top app bar, filter chips, and a floating
// action button. Adding and renaming is done in a bottom sheet, and a snackbar can undo a delete.
//
// Event handlers only change the list. The list then tells every page that's showing it, including this one, to refresh.
func Page(list *todo.List) *l.Page {
	v := &view{
		list:     list,
		filter:   todo.All,
		rows:     make(map[int]*row),
		shown:    l.Box(l.G()),
		chips:    make(map[todo.Filter]*l.Component),
		sheet:    l.Box(l.G()),
		snackbar: l.Box(l.G()),
	}

	chips := l.T("div", l.Class("chips"), l.Attrs{"role": "group", "aria-label": "Filter"})

	for _, filter := range todo.Filters() {
		chip := l.C("button", l.Class("chip"), l.Attrs{"type": "button"}, icon(iconCheck), string(filter),
			l.On("click", func(context.Context, l.Event) {
				v.filter = filter
				v.refresh()
			}))
		v.chips[filter] = chip
		chips.Add(chip)
	}

	v.clear = iconButton(iconClear, "Clear completed", func() { v.try(list.ClearDone()) })
	v.refresh()

	root := l.CM("main",
		l.T("header", l.T("h1", "To-do"), v.clear),
		chips,
		l.T("ul", l.Class("items"), v.shown),
		l.C("button", l.Class("fab"), l.Attrs{"type": "button", "aria-label": "Add task"}, icon(iconAdd),
			l.On("click", func(context.Context, l.Event) { v.openSheet("New task", "", v.add) })),
		v.snackbar,
		v.sheet,
	)

	// Mounted once the web view has connected, unmounted when it's gone
	root.SetMount(func(ctx context.Context) {
		v.ctx = ctx

		cancel := list.OnChange(func() {
			l.Do(ctx, func(context.Context) { v.refresh() })
		})
		root.SetUnmount(func(context.Context) { cancel() })

		v.refresh()
	})

	page := l.NewPage()
	page.DOM().HTML().Add(l.Attrs{"lang": "en"})
	page.DOM().Title().Add("To-do")
	page.DOM().Head().Add(
		l.T("meta", l.Attrs{"name": "viewport", "content": "width=device-width, initial-scale=1, viewport-fit=cover"}),
		l.T("link", l.Attrs{"rel": "stylesheet", "href": "/assets/android.css"}),
	)
	page.DOM().Body().Add(root)

	return page
}

// view is what changes on one page. It's only used by the page's session, so it doesn't need a lock.
type view struct {
	// The page's session
	ctx    context.Context
	list   *todo.List
	filter todo.Filter
	// By item ID. Rows are kept, so that HLive only sends what changed.
	rows  map[int]*row
	shown *l.NodeBox[*l.NodeGroup]
	chips map[todo.Filter]*l.Component
	clear *l.Component
	// These two are empty when there's nothing to show
	sheet    *l.NodeBox[*l.NodeGroup]
	snackbar *l.NodeBox[*l.NodeGroup]
	// How many snackbars there have been
	snackbars int
}

// refresh makes the page show what's in the list.
func (v *view) refresh() {
	shown := l.G()

	for _, item := range v.list.Items(v.filter) {
		r, found := v.rows[item.ID]
		if !found {
			r = v.newRow(item.ID)
			v.rows[item.ID] = r
		}

		r.show(item)
		shown.Add(r.el)
	}

	v.shown.Set(shown)

	if _, done := v.list.Counts(); done == 0 {
		v.clear.Add(l.Attrs{"disabled": ""})
	} else {
		v.clear.Add(l.AttrsOff{"disabled"})
	}

	for filter, chip := range v.chips {
		chip.Add(l.Attrs{"aria-pressed": strconv.FormatBool(filter == v.filter)})
	}
}

// add puts an item on the list, and makes sure that it can be seen. What's new isn't done.
func (v *view) add(title string) error {
	if err := v.list.Add(title); err != nil {
		return err
	}

	if v.filter == todo.Done {
		v.filter = todo.All
		v.refresh()
	}

	return nil
}

// try shows the user what went wrong, if anything did.
func (v *view) try(err error) {
	if err != nil {
		v.showSnackbar("Sorry, "+err.Error(), nil)
	}
}

// openSheet asks for a title, in a sheet at the bottom of the screen, and passes it to save.
func (v *view) openSheet(heading, title string, save func(title string) error) {
	closeSheet := func(context.Context, l.Event) { v.sheet.Set(l.G()) }
	problem := l.NewLockBox("")

	input := l.C("input", l.Attrs{
		"id": "sheet-title", "type": "text", "value": title, "placeholder": " ", "autocomplete": "off", "enterkeyhint": "done",
	}, hlivekit.Focus())
	input.Add(
		l.OnOnce("focus", func(context.Context, l.Event) { hlivekit.FocusRemove(input) }),
		l.On("input", func(_ context.Context, e l.Event) { title = e.Value }),
	)

	form := l.C("form", l.Class("sheet"), l.Attrs{"role": "dialog", "aria-modal": "true", "aria-label": heading}, l.PreventDefault(),
		l.On("submit", func(ctx context.Context, e l.Event) {
			if err := save(title); err != nil {
				problem.Set("Sorry, " + err.Error())

				return
			}

			closeSheet(ctx, e)
		}),
		l.T("h2", heading),
		l.T("div", l.Class("field"), input, l.T("label", l.Attrs{"for": "sheet-title"}, "Title")),
		l.T("p", l.Class("problem"), l.Attrs{"role": "alert"}, problem),
		l.T("div", l.Class("actions"),
			// Also what the back button does
			l.C("button", l.Class("text-button"), l.Attrs{"type": "button"}, "Cancel", hlivewails.Back(), l.On("click", closeSheet)),
			l.T("button", l.Class("filled-button"), l.Attrs{"type": "submit"}, "Save"),
		),
	)

	v.sheet.Set(l.G(l.C("div", l.Class("scrim"), l.On("click", closeSheet)), form))
}

// showSnackbar shows a message for a while, and an undo button if there's an undo function.
func (v *view) showSnackbar(message string, undo func() error) {
	v.snackbars++
	number := v.snackbars

	hide := func() {
		// There could be a newer one by now
		if v.snackbars == number {
			v.snackbar.Set(l.G())
		}
	}

	bar := l.T("div", l.Class("snackbar"), l.Attrs{"role": "status"}, l.T("span", message))
	if undo != nil {
		bar.Add(l.C("button", l.Attrs{"type": "button"}, "Undo", l.On("click", func(context.Context, l.Event) {
			hide()
			v.try(undo())
		})))
	}

	v.snackbar.Set(l.G(bar))

	time.AfterFunc(snackbarTime, func() {
		l.Do(v.ctx, func(context.Context) { hide() })
	})
}

// row is one item. Touching the title renames it.
type row struct {
	el    *l.Component
	check *l.Component
	title *l.LockBox[string]
}

func (v *view) newRow(id int) *row {
	r := &row{title: l.NewLockBox("")}

	r.check = l.C("button", l.Class("check"), l.Attrs{"type": "button", "role": "checkbox"}, l.T("span", icon(iconCheck)),
		l.On("click", func(context.Context, l.Event) { v.try(v.list.Toggle(id)) }))

	title := l.C("button", l.Class("title"), l.Attrs{"type": "button"}, r.title, l.On("click", func(context.Context, l.Event) {
		v.openSheet("Rename task", r.title.Get(), func(title string) error { return v.list.Rename(id, title) })
	}))

	remove := iconButton(iconDelete, "Delete", func() {
		removed, err := v.list.Remove(id)
		if err != nil {
			v.try(err)

			return
		}

		v.showSnackbar("Task deleted", func() error { return v.list.Restore(removed) })
	})

	r.el = l.C("li", r.check, title, remove)

	return r
}

func (r *row) show(item todo.Item) {
	r.title.Set(item.Title)
	r.el.Add(l.ClassBool{"done": item.Done})
	r.check.Add(l.Attrs{"aria-checked": strconv.FormatBool(item.Done), "aria-label": item.Title})
}

func icon(path string) l.HTML { return l.HTML(iconViewBox24 + path + iconViewBoxEnd) }

func iconButton(path, label string, click func()) *l.Component {
	return l.C("button", l.Class("icon-button"), l.Attrs{"type": "button", "aria-label": label}, icon(path),
		l.On("click", func(context.Context, l.Event) { click() }))
}
