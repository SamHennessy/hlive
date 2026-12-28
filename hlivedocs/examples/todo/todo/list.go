// Package todo is a to-do list, and nothing else. It doesn't know about HLive, web browsers, or phones.
//
// Every app in this example is a different user interface for this package. If a rule is the same whichever app you're
// using, such as "an item needs a title", it belongs here.
package todo

import (
	"errors"
	"slices"
	"strings"
	"sync"
)

var (
	ErrNoTitle  = errors.New("an item needs a title")
	ErrNotFound = errors.New("that item is no longer on the list")
)

// Item is one thing to do.
type Item struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

// Filter picks which items to show.
type Filter string

const (
	All    Filter = "All"
	Active Filter = "Active"
	Done   Filter = "Done"
)

// Filters are in the order to show them.
func Filters() []Filter { return []Filter{All, Active, Done} }

func (f Filter) matches(item Item) bool {
	return f == All || item.Done == (f == Done)
}

// Removed is an item that was taken off the list, and where it was. It's what Restore needs to put it back.
type Removed struct {
	Item  Item
	index int
}

// List is a to-do list. It's safe to use from more than one goroutine, so it can be shared by every page that shows it.
//
// If a change can't be saved it isn't made, so what's on screen is always what's in the file.
type List struct {
	mu        sync.Mutex
	path      string
	items     []Item
	lastID    int
	listeners map[int]func()
	lastKey   int
}

// Add puts a new item at the end of the list.
func (l *List) Add(title string) error {
	title, err := cleanTitle(title)
	if err != nil {
		return err
	}

	return l.change(func(items []Item) ([]Item, error) {
		// Not reused, even if saving fails
		l.lastID++

		return append(items, Item{ID: l.lastID, Title: title}), nil
	})
}

// Toggle marks an item as done, or as not done if it was.
func (l *List) Toggle(id int) error {
	return l.changeItem(id, func(item *Item) { item.Done = !item.Done })
}

// Rename changes the title of an item.
func (l *List) Rename(id int, title string) error {
	title, err := cleanTitle(title)
	if err != nil {
		return err
	}

	return l.changeItem(id, func(item *Item) { item.Title = title })
}

// Remove takes an item off the list. Pass what it returns to Restore to undo it.
func (l *List) Remove(id int) (Removed, error) {
	var removed Removed

	err := l.change(func(items []Item) ([]Item, error) {
		i := indexOf(items, id)
		if i < 0 {
			return nil, ErrNotFound
		}

		removed = Removed{Item: items[i], index: i}

		return slices.Delete(items, i, i+1), nil
	})

	return removed, err
}

// Restore puts back an item, where it was. It does nothing if the item is already on the list.
func (l *List) Restore(removed Removed) error {
	return l.change(func(items []Item) ([]Item, error) {
		if indexOf(items, removed.Item.ID) >= 0 {
			return items, nil
		}

		// The list may have become shorter
		return slices.Insert(items, min(removed.index, len(items)), removed.Item), nil
	})
}

// ClearDone removes every item that's done.
func (l *List) ClearDone() error {
	return l.change(func(items []Item) ([]Item, error) {
		return slices.DeleteFunc(items, func(item Item) bool { return item.Done }), nil
	})
}

// Items returns a copy of the items that match the filter.
func (l *List) Items(filter Filter) []Item {
	l.mu.Lock()
	defer l.mu.Unlock()

	var found []Item

	for _, item := range l.items {
		if filter.matches(item) {
			found = append(found, item)
		}
	}

	return found
}

// Counts returns how many items are still to do, and how many are done.
func (l *List) Counts() (active, done int) {
	l.mu.Lock()
	defer l.mu.Unlock()

	for _, item := range l.items {
		if item.Done {
			done++
		} else {
			active++
		}
	}

	return active, done
}

// OnChange calls listener after each change to the list, whoever made it. Call cancel to stop.
func (l *List) OnChange(listener func()) (cancel func()) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.listeners == nil {
		l.listeners = make(map[int]func())
	}

	l.lastKey++
	key := l.lastKey
	l.listeners[key] = listener

	return func() {
		l.mu.Lock()
		defer l.mu.Unlock()

		delete(l.listeners, key)
	}
}

// change saves what edit returns, and then tells the listeners. Edit is given a copy, that it can change.
func (l *List) change(edit func(items []Item) ([]Item, error)) error {
	listeners, err := l.save(edit)
	if err != nil {
		return err
	}

	// The lock isn't held, so a listener can read the list
	for _, listener := range listeners {
		listener()
	}

	return nil
}

func (l *List) save(edit func(items []Item) ([]Item, error)) ([]func(), error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	items, err := edit(slices.Clone(l.items))
	if err != nil {
		return nil, err
	}

	if err := writeFile(l.path, items); err != nil {
		return nil, err
	}

	l.items = items

	listeners := make([]func(), 0, len(l.listeners))
	for _, listener := range l.listeners {
		listeners = append(listeners, listener)
	}

	return listeners, nil
}

func (l *List) changeItem(id int, edit func(item *Item)) error {
	return l.change(func(items []Item) ([]Item, error) {
		i := indexOf(items, id)
		if i < 0 {
			return nil, ErrNotFound
		}

		edit(&items[i])

		return items, nil
	})
}

func indexOf(items []Item, id int) int {
	return slices.IndexFunc(items, func(item Item) bool { return item.ID == id })
}

// cleanTitle makes a title one line, without spaces around it.
func cleanTitle(title string) (string, error) {
	title = strings.Join(strings.Fields(title), " ")
	if title == "" {
		return "", ErrNoTitle
	}

	return title, nil
}
