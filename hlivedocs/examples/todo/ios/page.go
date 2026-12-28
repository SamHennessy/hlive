package main

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivedocs/examples/todo/todo"
	"github.com/SamHennessy/hlive/hlivekit"
)

// Page is the to-do list for an iPhone. It has a large title, a segmented control, and an inset grouped list. Items are
// added and renamed in the list itself, and swiped to the left to delete them.
//
// Event handlers only change the list. The list then tells every page that's showing it, including this one, to refresh.
func Page(list *todo.List) *l.Page {
	v := &view{
		list:      list,
		filter:    todo.All,
		rows:      make(map[int]*row),
		shown:     l.Box(l.G()),
		segments:  make(map[todo.Filter]*l.Component),
		completed: l.NewLockBox(""),
		message:   l.NewLockBox(""),
	}

	segmented := l.T("div", l.Class("segmented"), l.Attrs{"role": "group", "aria-label": "Show"})

	for _, filter := range todo.Filters() {
		segment := l.C("button", l.Attrs{"type": "button"}, string(filter), l.On("click", func(context.Context, l.Event) {
			v.filter = filter
			v.refresh()
		}))
		v.segments[filter] = segment
		segmented.Add(segment)
	}

	v.clear = l.C("button", l.Attrs{"type": "button"}, "Clear", l.On("click", func(context.Context, l.Event) {
		v.try(list.ClearDone())
	}))

	v.refresh()

	root := l.CM("main",
		// The small title, which replaces the large one when that's been scrolled away
		l.T("header", l.Attrs{"aria-hidden": "true"}, l.T("span", "To-Do")),
		l.T("h1", "To-Do"),
		segmented,
		l.T("p", l.Class("completed"), l.T("span", v.completed), v.clear),
		l.T("ul", l.Class("group"), v.shown, v.newItemRow()),
		l.T("p", l.Class("message"), l.Attrs{"role": "alert"}, v.message),
	)

	// Mounted once the web view has connected, unmounted when it's gone
	root.SetMount(func(ctx context.Context) {
		cancel := list.OnChange(func() {
			l.Do(ctx, func(context.Context) { v.refresh() })
		})
		root.SetUnmount(func(context.Context) { cancel() })

		v.refresh()
	})

	page := l.NewPage()
	page.DOM().HTML().Add(l.Attrs{"lang": "en"})
	page.DOM().Title().Add("To-Do")
	page.DOM().Head().Add(
		l.T("meta", l.Attrs{"name": "viewport", "content": "width=device-width, initial-scale=1, viewport-fit=cover"}),
		l.T("link", l.Attrs{"rel": "stylesheet", "href": "/assets/ios.css"}),
	)
	page.DOM().Body().Add(root)

	return page
}

// view is what changes on one page. It's only used by the page's session, so it doesn't need a lock.
type view struct {
	list   *todo.List
	filter todo.Filter
	// By item ID. Rows are kept, so that HLive only sends what changed and a row keeps its focus.
	rows      map[int]*row
	shown     *l.NodeBox[*l.NodeGroup]
	segments  map[todo.Filter]*l.Component
	completed *l.LockBox[string]
	clear     *l.Component
	message   *l.LockBox[string]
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

	_, done := v.list.Counts()
	v.completed.Set(fmt.Sprintf("%d Completed", done))
	setDisabled(v.clear, done == 0)

	for filter, segment := range v.segments {
		segment.Add(l.Attrs{"aria-pressed": strconv.FormatBool(filter == v.filter)})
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
	// An iPhone app doesn't complain about an empty item, it only forgets it
	if err == nil || errors.Is(err, todo.ErrNoTitle) {
		v.message.Set("")
	} else {
		v.message.Set("Sorry, " + err.Error() + ".")
	}
}

// newItemRow is always the last row. The keyboard stays up after adding an item, for the next one.
func (v *view) newItemRow() *l.Tag {
	title := ""

	input := l.C("input", l.Class("title"), l.Attrs{
		"type": "text", "placeholder": "New Item", "aria-label": "New item", "autocomplete": "off", "enterkeyhint": "done",
	})

	add := func(context.Context, l.Event) {
		err := v.add(title)
		v.try(err)

		// If it couldn't be saved it stays in the field, to be tried again
		if err != nil && !errors.Is(err, todo.ErrNoTitle) {
			return
		}

		title = ""
		input.Add(l.Attrs{"value": ""}, hlivekit.ResetField())
	}

	input.Add(
		l.On("input", func(_ context.Context, e l.Event) { title = e.Value }),
		// Leaving it also adds the item. After the return key the title is empty, so it isn't added twice.
		l.On("blur", add),
	)

	return l.T("li", l.Class("new"),
		l.C("form", l.Class("content"), l.PreventDefault(), l.On("submit", add),
			l.T("span", l.Class("plus"), l.Attrs{"aria-hidden": "true"}),
			input,
		),
	)
}

// row is one item. It's a scroller with two stops, the item and the delete button, which is how it can be swiped without
// any JavaScript.
type row struct {
	el    *l.Component
	check *l.Component
	title *l.Component
	item  todo.Item
}

func (v *view) newRow(id int) *row {
	r := &row{}

	r.check = l.C("button", l.Class("check"), l.Attrs{"type": "button", "role": "checkbox"},
		l.On("click", func(context.Context, l.Event) { v.try(v.list.Toggle(id)) }))

	r.title = l.C("input", l.Class("title"), l.Attrs{
		"type": "text", "aria-label": "Title", "autocomplete": "off", "enterkeyhint": "done",
	})
	// Sent by the return key, and by leaving the field, if the title is different
	r.title.Add(l.On("change", func(_ context.Context, e l.Event) {
		err := v.list.Rename(id, e.Value)
		v.try(err)

		if err != nil {
			r.title.Add(l.Attrs{"value": r.item.Title}, hlivekit.ResetField())
		}
	}))

	remove := l.C("button", l.Class("delete"), l.Attrs{"type": "button"}, "Delete",
		l.On("click", func(context.Context, l.Event) {
			_, err := v.list.Remove(id)
			v.try(err)
		}))

	r.el = l.C("li", l.T("div", l.Class("content"), r.check, r.title), remove)

	return r
}

func (r *row) show(item todo.Item) {
	r.item = item
	r.el.Add(l.ClassBool{"done": item.Done})
	r.check.Add(l.Attrs{"aria-checked": strconv.FormatBool(item.Done), "aria-label": item.Title})
	r.title.Add(l.Attrs{"value": item.Title})
}

func setDisabled(button *l.Component, disabled bool) {
	if disabled {
		button.Add(l.Attrs{"disabled": ""})
	} else {
		button.Add(l.AttrsOff{"disabled"})
	}
}
