package hlivekit_test

import (
	"context"
	"io"
	"slices"
	"testing"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivekit"
)

// Can't be compared using ==
type uncomparableRow struct {
	*l.ComponentMountable

	tags []string
}

func listItems(list *hlivekit.ComponentListSimple) []l.UniqueTagger {
	items, _ := list.GetNodes().Get()[0].([]l.UniqueTagger)

	return items
}

func TestComponentListSimple_RemoveItems(t *testing.T) {
	t.Parallel()

	for name, rendered := range map[string]bool{"before a render": false, "after a render": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			a, b, c := l.C("li", "a"), l.C("li", "b"), l.C("li", "c")
			list := hlivekit.NewComponentListSimple("ul", a, b, c)

			if rendered {
				page := l.NewPage()
				page.DOM().Body().Add(list)

				if _, err := page.RunDiffPipeline(context.Background(), io.Discard); err != nil {
					t.Fatal(err)
				}

				if b.GetID() == "" {
					t.Fatal("expected the item to have an ID")
				}
			}

			// Not in the list, and doesn't have an ID
			list.RemoveItems(l.C("li", "b"))

			if got := listItems(list); !slices.Equal(got, []l.UniqueTagger{a, b, c}) {
				t.Fatalf("removed an item that's not in the list: %v", got)
			}

			list.RemoveItems(b)

			if got := listItems(list); !slices.Equal(got, []l.UniqueTagger{a, c}) {
				t.Fatalf("expected only b to be removed: %v", got)
			}
		})
	}
}

func TestComponentList_RemoveItemsBeforeRender(t *testing.T) {
	t.Parallel()

	a, b := l.CM("li", "a"), l.CM("li", "b")
	list := hlivekit.List("ul", a, b)

	list.RemoveItems(a)

	if got := listItems(list.ComponentListSimple); !slices.Equal(got, []l.UniqueTagger{b}) {
		t.Fatalf("expected only a to be removed: %v", got)
	}
}

func TestComponentListSimple_RemoveItemsUncomparable(t *testing.T) {
	t.Parallel()

	a := uncomparableRow{ComponentMountable: l.CM("li"), tags: []string{"a"}}
	b := uncomparableRow{ComponentMountable: l.CM("li"), tags: []string{"b"}}
	list := hlivekit.NewComponentListSimple("ul", a, b)

	// We can't tell which one it is, so leave them alone
	list.RemoveItems(a)

	if got := len(listItems(list)); got != 2 {
		t.Fatalf("expected both to be kept, got %d", got)
	}
}
