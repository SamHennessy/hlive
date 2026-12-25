package hlivekit

import (
	"fmt"
	"reflect"
	"sync"

	l "github.com/SamHennessy/hlive"
)

// ComponentListSimple is a version of ComponentList that doesn't have the Teardown logic
type ComponentListSimple struct {
	*l.Component

	items []l.UniqueTagger
	mu    sync.RWMutex
}

// NewComponentListSimple creates a ComponentListSimple value
func NewComponentListSimple(name string, elements ...any) *ComponentListSimple {
	list := &ComponentListSimple{
		Component: l.C(name),
	}

	list.Add(elements...)

	return list
}

// GetNodes returns the list of items.
func (list *ComponentListSimple) GetNodes() *l.NodeGroup {
	list.mu.RLock()
	defer list.mu.RUnlock()

	return l.G(list.items)
}

// Add an element to this ComponentListSimple.
//
// You can add Groups, UniqueTagger, EventBinding, or None Node Elements
func (list *ComponentListSimple) Add(elements ...any) {
	for i := range elements {
		switch v := elements[i].(type) {
		case *l.NodeGroup:
			list.Add(v.Get()...)
		case *l.ElementGroup:
			list.Add(v.Get()...)
		case l.UniqueTagger:
			list.items = append(list.items, v)
		default:
			if l.IsNonNodeElement(v) {
				list.Component.Add(v)
			} else {
				l.LoggerDev.Warn("invalid element type", "callers", l.CallerStackStr(), "element", fmt.Sprintf("%#v", v))
			}
		}
	}
}

func (list *ComponentListSimple) AddItems(items ...l.UniqueTagger) {
	list.mu.Lock()
	list.items = append(list.items, items...)
	list.mu.Unlock()
}

func (list *ComponentListSimple) RemoveItems(items ...l.UniqueTagger) {
	list.mu.Lock()
	defer list.mu.Unlock()

	var newList []l.UniqueTagger

	for i := range list.items {
		hit := false

		for j := range items {
			if isSameItem(items[j], list.items[i]) {
				hit = true

				break
			}
		}

		if !hit {
			newList = append(newList, list.items[i])
		}
	}

	list.items = newList
}

// isSameItem compares items by their ID. An item doesn't have one until it's been rendered, so until then it's only the same
// if it's the same value.
func isSameItem(a, b l.UniqueTagger) bool {
	if a.GetID() != "" || b.GetID() != "" {
		return a.GetID() == b.GetID()
	}

	// Comparing some types would panic, a struct that has a slice in it for example
	return reflect.TypeOf(a) == reflect.TypeOf(b) && reflect.ValueOf(a).Comparable() && a == b
}

func (list *ComponentListSimple) RemoveAllItems() {
	list.mu.Lock()
	list.items = nil
	list.mu.Unlock()
}
