package hlivekit_test

import (
	"testing"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivekit"
)

// A Teardown that takes the item off the list must not stop the others from being torn down
func TestComponentList_RemoveAllItemsTeardownRemovesItem(t *testing.T) {
	t.Parallel()

	const count = 3

	list := hlivekit.NewComponentList("div")
	calls := 0

	for range count {
		item := l.CM("div")
		item.AddTeardown(func() {
			calls++

			list.ComponentListSimple.RemoveItems(item)
		})
		list.AddItem(item)
	}

	list.RemoveAllItems()

	if calls != count {
		t.Errorf("want %d teardowns, got %d", count, calls)
	}
}
