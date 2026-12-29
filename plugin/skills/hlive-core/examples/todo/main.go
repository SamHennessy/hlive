// A to-do list that everyone who opens the page shares. It's one file, to show the patterns most apps need:
//
//   - data that's kept apart from the page, and shared by every user
//   - a field that's emptied once it's used
//   - list rows that are kept between renders
//   - a checkbox that follows the data
//   - one element swapped for another, and given the focus
//   - a page that shows a change made on someone else's page
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"

	l "github.com/SamHennessy/hlive"
	. "github.com/SamHennessy/hlive/hhtml" //nolint:revive,staticcheck // hhtml is made for a dot import
	"github.com/SamHennessy/hlive/hlivekit"
)

func main() {
	addr := flag.String("addr", "localhost:3000", "address to listen on")
	flag.Parse()

	// Made once, so every page has the same list
	list := &store{listeners: make(map[int]func())}

	// The function is called for each user, and makes a page of their own
	http.Handle("/", l.NewPageServer(func() *l.Page { return todoPage(list) }))

	log.Println("listening on http://" + *addr)
	log.Fatal(http.ListenAndServe(*addr, nil)) //nolint:gosec // an example, with no timeouts
}

//
// The data. It doesn't use HLive, so it can be tested without a browser.
//

type item struct {
	id    int
	title string
	done  bool
}

// store is used by every user's page, and each has a goroutine of its own, so it needs a lock.
type store struct {
	mu        sync.Mutex
	items     []item
	lastID    int
	listeners map[int]func()
	lastKey   int
}

func (s *store) all() []item {
	s.mu.Lock()
	defer s.mu.Unlock()

	return slices.Clone(s.items)
}

// change edits the list, then tells every page that it has changed.
func (s *store) change(edit func(items []item) []item) {
	s.mu.Lock()
	s.items = edit(s.items)

	listeners := make([]func(), 0, len(s.listeners))
	for _, listener := range s.listeners {
		listeners = append(listeners, listener)
	}
	s.mu.Unlock()

	// The lock isn't held, so a listener can read the list
	for _, listener := range listeners {
		listener()
	}
}

func (s *store) add(title string) {
	title = strings.TrimSpace(title)
	if title == "" {
		return
	}

	s.change(func(items []item) []item {
		s.lastID++

		return append(items, item{id: s.lastID, title: title})
	})
}

func (s *store) update(id int, edit func(it *item)) {
	s.change(func(items []item) []item {
		for i := range items {
			if items[i].id == id {
				edit(&items[i])
			}
		}

		return items
	})
}

func (s *store) remove(match func(it item) bool) {
	s.change(func(items []item) []item { return slices.DeleteFunc(items, match) })
}

// onChange calls listener after every change, whoever made it. Call what it returns to stop.
func (s *store) onChange(listener func()) func() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.lastKey++
	key := s.lastKey
	s.listeners[key] = listener

	return func() {
		s.mu.Lock()
		defer s.mu.Unlock()

		delete(s.listeners, key)
	}
}

//
// The page
//

// view is what changes on one user's page. Only that page's session uses it, so it doesn't need a lock.
type view struct {
	list   *store
	filter string // "all", "active", or "done"
	// By item ID. A row is kept for as long as its item, see refresh.
	rows    map[int]*row
	shown   *l.NodeBox[*l.NodeGroup]
	left    *l.LockBox[string]
	filters map[string]l.Adder
}

// Event handlers only change the list, or the view. Then refresh makes the page show them, and HLive sends what's different.
func todoPage(list *store) *l.Page {
	v := &view{
		list:    list,
		filter:  "all",
		rows:    make(map[int]*row),
		shown:   l.Box(l.G()),
		left:    l.NewLockBox(""),
		filters: make(map[string]l.Adder),
	}

	filters := Nav()

	for _, name := range []string{"all", "active", "done"} {
		// The binding makes this an l.C, a component. Without one an hhtml builder makes an l.T, a plain tag.
		v.filters[name] = Button(Type("button"), name, l.On("click", func(context.Context, l.Event) {
			v.filter = name
			v.refresh()
		}))
		filters.Add(v.filters[name])
	}

	// l.CM is a component with Mount and Unmount, hhtml has no builder for one
	root := l.CM("main",
		H1("To-do"),
		v.addForm(),
		Ul(v.shown),
		Footer(
			Span(v.left),
			filters,
			Button(Type("button"), "Clear completed", l.On("click", func(context.Context, l.Event) {
				list.remove(func(it item) bool { return it.done })
			})),
		),
	)

	// Mount is called once the browser has connected, and Unmount when the user has gone.
	root.SetMount(func(ctx context.Context) {
		cancel := list.onChange(func() {
			// This is called by whoever changed the list, maybe from another user's page. Do is how to change this one: it
			// runs the function as part of this page's session, then renders.
			l.Do(ctx, func(context.Context) { v.refresh() })
		})
		root.SetUnmount(func(context.Context) { cancel() })
	})

	// The page is made twice, for the HTML and then for the WebSocket, so show the list in both
	v.refresh()

	page := l.NewPage()
	page.DOM().Title().Add("To-do")
	page.DOM().Head().Add(Style(l.HTML(css)))
	page.DOM().Body().Add(root)

	return page
}

// refresh makes the page show what's in the list.
func (v *view) refresh() {
	// A new group each time, of the rows to show, in order
	shown := l.G()
	left := 0

	for _, it := range v.list.all() {
		if !it.done {
			left++
		}

		if (v.filter == "active" && it.done) || (v.filter == "done" && !it.done) {
			continue
		}

		// Rows are components, which HLive matches by their ID. Keeping them means that only what changed is sent, and a row
		// keeps its focus. Making new ones each time would send every row again.
		r, found := v.rows[it.id]
		if !found {
			r = v.newRow(it.id)
			v.rows[it.id] = r
		}

		r.show(it)
		shown.Add(r.el)
	}

	v.shown.Set(shown)

	if left == 1 {
		v.left.Set("1 item left")
	} else {
		v.left.Set(fmt.Sprintf("%d items left", left))
	}

	for name, button := range v.filters {
		// Add replaces an attribute that's already there
		button.Add(l.Attrs{"aria-pressed": strconv.FormatBool(name == v.filter)})
	}
}

func (v *view) addForm() l.Adder {
	title := ""

	// The input event keeps the server's copy up to date, there's no need to read the field later
	input := Input(Type("text"), Placeholder("What needs to be done?"), Autofocus(""),
		l.On("input", func(_ context.Context, e l.Event) { title = e.Value }))

	// Enter in a field submits its form. PreventDefault stops the browser from loading a new page.
	return Form(input, l.PreventDefault(), l.On("submit", func(context.Context, l.Event) {
		v.list.add(title)
		title = ""
		// The server's copy of the field was always "", so setting that alone would send nothing. ResetField makes the
		// browser show it.
		input.Add(Value(""), hlivekit.ResetField())
	}))
}

// row is one item. Its parts are kept, to be changed when the item is.
type row struct {
	el    l.Adder
	check l.Adder
	title *l.LockBox[string]
	label l.Adder
	// Holds the label, or the field to rename it
	body *l.NodeBox[l.Adder]
}

func (v *view) newRow(id int) *row {
	r := &row{title: l.NewLockBox("")}

	// A change event's e.Selected is the new state, but asking the list to flip it works for a stale page too
	r.check = Input(Type("checkbox"), l.On("change", func(context.Context, l.Event) {
		v.list.update(id, func(it *item) { it.done = !it.done })
	}))

	// A LockBox in the tree shows its value as text, which is always escaped
	r.label = Span(r.title, l.On("dblclick", func(context.Context, l.Event) {
		r.body.Set(v.renameField(id, r))
	}))

	// A box can hold a node. Set it to show something else in the same place.
	r.body = l.Box(r.label)

	// Li has no binding of its own, so the builder would make a plain tag. A row has to be a component, so use l.C.
	r.el = l.C("li", r.check, r.body,
		Button(Type("button"), "Delete", l.On("click", func(context.Context, l.Event) {
			v.list.remove(func(it item) bool { return it.id == id })
			delete(v.rows, id)
		})),
	)

	return r
}

func (r *row) show(it item) {
	r.title.Set(it.title)
	r.el.Add(l.ClassBool{"done": it.done})

	// An attribute with no value, like checked or disabled, is on when it's there. Take it away with AttrsOff.
	if it.done {
		r.check.Add(Checked(""))
	} else {
		r.check.Add(l.AttrsOff{"checked"})
	}
}

// renameField is saved by Enter, or by leaving it. Escape puts the title back.
func (v *view) renameField(id int, r *row) l.Adder {
	title := r.title.Get()
	finish := func() { r.body.Set(r.label) }
	save := func() {
		if strings.TrimSpace(title) != "" {
			v.list.update(id, func(it *item) { it.title = strings.TrimSpace(title) })
		}

		finish()
	}

	var field l.Adder

	field = Input(Type("text"), Value(title),
		// Focus gives it the focus when it's shown. Take it off again, or it would be given the focus on every render.
		hlivekit.Focus(),
		l.OnOnce("focus", func(context.Context, l.Event) { hlivekit.FocusRemove(field) }),
		l.On("input", func(_ context.Context, e l.Event) { title = e.Value }),
		// Once the field is off the page its bindings are gone, so this isn't called for a blur caused by finish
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

const css = `
body { font-family: system-ui, sans-serif; max-width: 32rem; margin: 2rem auto; padding: 0 1rem; }
ul { list-style: none; padding: 0; }
li { display: flex; gap: .5rem; align-items: center; padding: .25rem 0; }
li span, li input[type=text] { flex: 1; }
li.done span { text-decoration: line-through; color: gray; }
form input { width: 100%; box-sizing: border-box; padding: .5rem; }
footer { display: flex; gap: 1rem; align-items: center; }
button[aria-pressed=true] { font-weight: bold; }
`
