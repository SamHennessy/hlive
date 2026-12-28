package main

import (
	"context"
	"fmt"
	"strconv"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivedocs/examples/todo/todo"
	"github.com/SamHennessy/hlive/hlivekit"
)

// Page is the to-do list for a web browser. It's made for a mouse and a keyboard, and gets narrower for a phone.
//
// Event handlers only change the list. The list then tells every page that's showing it, including this one, to refresh.
func Page(list *todo.List) *l.Page {
	v := &view{
		list:    list,
		filter:  todo.All,
		rows:    make(map[int]*row),
		shown:   l.Box(l.G()),
		filters: make(map[todo.Filter]*l.Component),
		left:    l.NewLockBox(""),
		message: l.NewLockBox(""),
		clear:   l.C("button", l.Class("link"), l.Attrs{"type": "button"}, "Clear completed"),
	}
	v.clear.Add(l.On("click", func(context.Context, l.Event) { v.try(list.ClearDone()) }))

	filters := l.T("nav", l.Attrs{"aria-label": "Filter"})

	for _, filter := range todo.Filters() {
		button := l.C("button", l.Attrs{"type": "button"}, string(filter), l.On("click", func(context.Context, l.Event) {
			v.filter = filter
			v.refresh()
		}))
		v.filters[filter] = button
		filters.Add(button)
	}

	v.refresh()

	root := l.CM("main", l.Class("card"),
		l.T("h1", "To-do"),
		v.addForm(),
		l.T("p", l.Class("message"), l.Attrs{"role": "alert"}, v.message),
		l.T("ul", l.Class("items"), v.shown),
		l.T("footer",
			l.T("span", l.Class("left"), v.left),
			filters,
			v.clear,
		),
	)

	// Mounted once the browser has connected, unmounted when it's gone
	root.SetMount(func(ctx context.Context) {
		cancel := list.OnChange(func() {
			// The change could be from someone else's page, Do is how to change this one
			l.Do(ctx, func(context.Context) { v.refresh() })
		})
		root.SetUnmount(func(context.Context) { cancel() })

		v.refresh()
	})

	page := l.NewPage()
	page.DOM().HTML().Add(l.Attrs{"lang": "en"})
	page.DOM().Title().Add("To-do")
	page.DOM().Head().Add(
		l.T("meta", l.Attrs{"name": "viewport", "content": "width=device-width, initial-scale=1"}),
		l.T("link", l.Attrs{"rel": "stylesheet", "href": "/assets/web.css"}),
	)
	page.DOM().Body().Add(root)

	return page
}

// view is what changes on one page. It's only used by the page's session, so it doesn't need a lock.
type view struct {
	list   *todo.List
	filter todo.Filter
	// By item ID. Rows are kept, so that HLive only sends what changed and a row keeps its focus.
	rows    map[int]*row
	shown   *l.NodeBox[*l.NodeGroup]
	filters map[todo.Filter]*l.Component
	left    *l.LockBox[string]
	message *l.LockBox[string]
	clear   *l.Component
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

	active, done := v.list.Counts()

	noun := "items"
	if active == 1 {
		noun = "item"
	}

	v.left.Set(fmt.Sprintf("%d %s left", active, noun))
	v.clear.Add(l.ClassBool{"hidden": done == 0})

	for filter, button := range v.filters {
		button.Add(l.Attrs{"aria-pressed": strconv.FormatBool(filter == v.filter)})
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
		v.message.Set("Sorry, " + err.Error() + ".")
	} else {
		v.message.Set("")
	}
}

func (v *view) addForm() *l.Component {
	title := ""

	input := l.C("input", l.Class("new"), l.Attrs{
		"type": "text", "placeholder": "What needs to be done?", "aria-label": "New item", "autocomplete": "off", "autofocus": "",
	})
	input.Add(l.On("input", func(_ context.Context, e l.Event) { title = e.Value }))

	return l.C("form", input, l.PreventDefault(), l.On("submit", func(context.Context, l.Event) {
		err := v.add(title)
		v.try(err)

		if err == nil {
			title = ""
			input.Add(l.Attrs{"value": ""}, hlivekit.ResetField())
		}
	}))
}

// row is one item. The title is a button that turns into a field, to rename it.
type row struct {
	el    *l.Component
	check *l.Component
	label *l.LockBox[string]
	title *l.Component
	// Holds the title or the field
	main *l.NodeBox[l.Adder]
}

func (v *view) newRow(id int) *row {
	r := &row{label: l.NewLockBox("")}

	r.check = l.C("input", l.Attrs{"type": "checkbox"}, l.On("change", func(context.Context, l.Event) {
		v.try(v.list.Toggle(id))
	}))

	r.title = l.C("button", l.Class("title"), l.Attrs{"type": "button", "title": "Rename"}, r.label,
		l.On("click", func(context.Context, l.Event) { r.main.Set(v.renameField(id, r)) }))

	r.main = l.Box[l.Adder](r.title)

	remove := l.C("button", l.Class("remove"), l.Attrs{"type": "button", "title": "Delete"}, "×",
		l.On("click", func(context.Context, l.Event) {
			_, err := v.list.Remove(id)
			v.try(err)
		}))

	r.el = l.C("li", r.check, r.main, remove)

	return r
}

func (r *row) show(item todo.Item) {
	r.label.Set(item.Title)
	r.el.Add(l.ClassBool{"done": item.Done})
	r.check.Add(l.Attrs{"aria-label": item.Title})

	if item.Done {
		r.check.Add(l.Attrs{"checked": ""})
	} else {
		r.check.Add(l.AttrsOff{"checked"})
	}
}

// renameField is saved by Enter, or by leaving it. Escape puts the title back.
func (v *view) renameField(id int, r *row) *l.Component {
	title := r.label.Get()
	finish := func() { r.main.Set(r.title) }
	save := func() {
		if title != r.label.Get() {
			v.try(v.list.Rename(id, title))
		}

		finish()
	}

	field := l.C("input", l.Class("title"), l.Attrs{"type": "text", "value": title, "aria-label": "Rename"}, hlivekit.Focus())
	field.Add(
		l.OnOnce("focus", func(context.Context, l.Event) { hlivekit.FocusRemove(field) }),
		l.On("input", func(_ context.Context, e l.Event) { title = e.Value }),
		l.On("blur", func(context.Context, l.Event) { save() }),
		l.On("keydown", func(_ context.Context, e l.Event) {
			switch e.Key {
			case "Enter":
				save()
			case "Escape":
				finish()
			}
		}),
	)

	return field
}
