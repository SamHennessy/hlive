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
