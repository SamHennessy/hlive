package hlivekit_test

import (
	"context"
	"testing"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivekit"
	"github.com/SamHennessy/hlive/hlivetest"
)

func TestFocus(t *testing.T) {
	t.Parallel()

	// A button, an input, on button click give input focus
	pageFn := func() *l.Page {
		page := l.NewPage()

		input := l.T("input", l.Attrs{"id": "in_f"})

		page.DOM().Body().Add(
			input,
			l.C("button", l.Attrs{"id": "btn_f"}, l.On("click", func(_ context.Context, _ l.Event) {
				input.Add(hlivekit.Focus())
			})),
		)

		return page
	}

	h := setup(t, pageFn)
	defer h.teardown()

	response, err := h.pwpage.Locator("#in_f").Evaluate("(el) => el === document.activeElement", nil)
	if err != nil {
		t.Fatal(err)
	}

	hasFocus, ok := response.(bool)
	if !ok {
		t.Fatal("focus eval response not a bool")
	}

	if hasFocus {
		t.Fatal("input already has focus")
	}

	done := hlivetest.AckWatcher(t, h.pwpage, "#btn_f")

	if err := h.pwpage.Locator("#btn_f").Click(); err != nil {
		t.Fatal(err)
	}

	if err := <-done; err != nil {
		t.Fatal(err)
	}

	response, err = h.pwpage.Locator("#in_f").Evaluate("(el) => el === document.activeElement", nil)
	if err != nil {
		t.Fatal(err)
	}

	hasFocus, ok = response.(bool)
	if !ok {
		t.Fatal("focus eval response not a bool")
	}

	if !hasFocus {
		t.Fatal("input doesn't have focus")
	}
}

// The browser only looks at what a message changed, so it has to find an attribute that's inside a new element, one that's
// added to an old element, and stop using one that's been removed.
func TestFocus_OnlyWhatChanged(t *testing.T) {
	t.Parallel()

	pageFn := func() *l.Page {
		page := l.NewPage()

		old := l.T("input", l.Attrs{"id": "old"})
		box := l.T("div")
		step := 0

		page.DOM().Body().Add(
			box, old,
			l.C("button", l.Attrs{"id": "next"}, "Next", l.On("click", func(context.Context, l.Event) {
				step++

				switch step {
				case 1:
					box.Add(l.T("p", l.T("input", l.Attrs{"id": "new"}, hlivekit.Focus())))
				case 2:
					old.Add(hlivekit.Focus())
				case 3:
					hlivekit.FocusRemove(old)
				}
			})),
		)

		return page
	}

	h := setup(t, pageFn)
	defer h.teardown()

	// When more than one has the attribute, it's the last one in the document that ends up with the focus
	for _, want := range []string{"new", "old", "new"} {
		hlivetest.ClickAndWait(t, h.pwpage, "#next")

		got, err := h.pwpage.Evaluate("document.activeElement.id")
		if err != nil {
			t.Fatal(err)
		}

		hlivetest.Diff(t, want, got)
	}
}
