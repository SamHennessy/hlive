package hlive //nolint:testpackage // for things that are private

import (
	"context"
	"testing"
)

// A page finds an event binding using its components, instead of having a map of every binding
func TestPageComponents_Binding(t *testing.T) {
	t.Parallel()

	handler := func(context.Context, Event) {}
	custom := On("click", handler)
	custom.ID = "my-own-id"

	usual := C("button", On("click", handler), On("focus", handler))
	other := C("button", custom)
	removed := C("button", On("click", handler))
	box := Box[any](removed)

	page := NewPage()
	page.DOM().Body().Add(usual, other, box)

	if _, err := page.renderWS(t.Context()); err != nil {
		t.Fatal(err)
	}

	for _, comp := range []*Component{usual, other, removed} {
		for _, binding := range comp.GetEventBindings() {
			if got := page.findBinding(binding.ID); got != binding {
				t.Errorf("%s: got %v", binding.ID, got)
			}
		}
	}

	if got := page.findBinding("5-99"); got != nil {
		t.Errorf("found a binding that doesn't exist: %v", got)
	}

	// As for a binding that's only used once, it's gone before the next render
	first := usual.GetEventBindings()[0]
	page.removeBinding(first.ID)

	if page.findBinding(first.ID) != nil {
		t.Error("found a binding that was removed")
	}

	if second := usual.GetEventBindings()[1]; page.findBinding(second.ID) != second {
		t.Error("removing one binding lost another")
	}

	// A component that's no longer on the page
	box.Set(nil)
	page.components.startRender()

	if _, err := page.renderWS(t.Context()); err != nil {
		t.Fatal(err)
	}

	page.components.removed()

	if id := removed.GetEventBindings()[0].ID; page.findBinding(id) != nil {
		t.Error("found the binding of a component that was removed")
	}
}
