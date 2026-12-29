// Package sessions holds the page sessions of the site, in a few groups, so that the observer can show them.
package sessions

import (
	"sync"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hliveobserver"
)

// A group is shared by many pages, so it needs more room than one page does.
const (
	siteLimit = 5000
	demoLimit = 2000
)

var (
	// Docs are the sessions of the documentation pages, including the search and the guides
	Docs = shared(siteLimit)
	// Examples are the sessions of the live examples
	Examples = shared(siteLimit)
	// Demos are the sessions of the demos that don't need settings of their own
	Demos = shared(demoLimit)
)

var (
	mu     sync.Mutex
	stores = []hliveobserver.Sessions{{Name: "docs", Store: Docs}, {Name: "examples", Store: Examples}, {Name: "demos", Store: Demos}}
)

func shared(limit uint32) *l.PageSessionStore {
	store := l.NewPageSessionStore()
	store.SessionLimit = limit

	return store
}

// Track adds the store of a page that has settings of its own. A name that's already there is replaced.
func Track(name string, store *l.PageSessionStore) {
	mu.Lock()
	defer mu.Unlock()

	for i := range stores {
		if stores[i].Name == name {
			stores[i].Store = store

			return
		}
	}

	stores = append(stores, hliveobserver.Sessions{Name: name, Store: store})
}

// All returns every group. Call it after the handlers have been made.
func All() []hliveobserver.Sessions {
	mu.Lock()
	defer mu.Unlock()

	return append([]hliveobserver.Sessions(nil), stores...)
}
