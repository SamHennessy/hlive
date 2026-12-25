package hlivekit_test

import (
	"context"
	"testing"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivekit"
)

// Helpers like OnDiffApply return an ElementGroup
func TestComponentList_ElementGroup(t *testing.T) {
	t.Parallel()

	elements := func() []any {
		return []any{l.E(l.Attrs{"id": "x"}, l.CM("li")), hlivekit.OnDiffApply(func(context.Context, l.Event) {})}
	}

	full, simple := hlivekit.NewComponentList("ul", elements()...), hlivekit.NewComponentListSimple("ul", elements()...)

	for name, list := range map[string]interface {
		l.Componenter
		GetAttributeValue(name string) string
	}{"list": full, "simple": simple} {
		if got := list.GetAttributeValue("id"); got != "x" {
			t.Errorf("%s: want the attribute, got %q", name, got)
		}

		if got := len(list.GetEventBindings()); got != 1 {
			t.Errorf("%s: want an event binding, got %d", name, got)
		}

		if got := len(list.GetNodes().Get()); got != 1 {
			t.Errorf("%s: want an item, got %d", name, got)
		}
	}
}
