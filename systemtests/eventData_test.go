package systemtests_test

import (
	"context"
	"testing"
	"time"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivetest"
	"github.com/playwright-community/playwright-go"
)

func TestEvents_Data(t *testing.T) {
	t.Parallel()

	events := make(chan l.Event, 100)

	n := newNetwork(t, l.NewPageServer(func() *l.Page {
		on := func(name string) *l.EventBinding {
			return l.On(name, func(_ context.Context, e l.Event) { events <- e })
		}

		page := l.NewPage()
		page.DOM().Body().Add(
			l.C("div", l.Attrs{"id": "box"}, l.Style{"position": "absolute", "left": "100px", "top": "200px", "padding": "20px"},
				on("click"), on("contextmenu"), on("pointermove"),
				// The position is in the box, not this
				l.T("div", l.Style{"width": "100px", "height": "100px"}),
			),
			l.C("input", l.Attrs{"id": "input"}, on("keydown"), on("input")),
		)

		return page
	}))
	page := openPage(t, n.URL)

	// next returns the first event of a type
	next := func(name string) l.Event {
		t.Helper()

		timeout := time.After(5 * time.Second)

		for {
			select {
			case e := <-events:
				if e.Binding.Name == name {
					return e
				}
			case <-timeout:
				t.Fatal("no event:", name)
			}
		}
	}

	checkMouse := func(e l.Event, want l.Mouse) {
		t.Helper()

		if e.Mouse == nil {
			t.Fatal("no mouse data")
		}

		if *e.Mouse != want {
			t.Errorf("want %+v, got %+v", want, *e.Mouse)
		}
	}

	checkKeys := func(e l.Event, shift, alt, ctrl, meta bool) {
		t.Helper()

		if e.ShiftKey != shift || e.AltKey != alt || e.CtrlKey != ctrl || e.MetaKey != meta {
			t.Errorf("shift: %v, alt: %v, ctrl: %v, meta: %v", e.ShiftKey, e.AltKey, e.CtrlKey, e.MetaKey)
		}
	}

	box, field := page.Locator("#box"), page.Locator("#input")
	at := &playwright.Position{X: 30, Y: 40}

	hlivetest.FatalOnErr(t, box.Click(playwright.LocatorClickOptions{Position: at}))

	moved := l.Mouse{Button: -1, ClientX: 130, ClientY: 240, OffsetX: 30, OffsetY: 40, PointerType: "mouse"}
	checkMouse(next("pointermove"), moved)

	clicked := moved
	clicked.Button = l.MouseButtonLeft

	e := next("click")
	checkMouse(e, clicked)
	checkKeys(e, false, false, false, false)

	hlivetest.FatalOnErr(t, box.Click(playwright.LocatorClickOptions{
		Position: at, Modifiers: []playwright.KeyboardModifier{"Shift", "Meta"},
	}))

	e = next("click")
	checkMouse(e, clicked)
	checkKeys(e, true, false, false, true)

	hlivetest.FatalOnErr(t, box.Click(playwright.LocatorClickOptions{Position: at, Button: playwright.MouseButtonRight}))

	if e = next("contextmenu"); e.Mouse == nil || e.Mouse.Button != l.MouseButtonRight {
		t.Errorf("not the right button: %+v", e.Mouse)
	}

	hlivetest.FatalOnErr(t, field.Press("Alt+Control+b"))

	for e = next("keydown"); e.Key != "b"; {
		e = next("keydown")
	}

	checkKeys(e, false, true, true, false)

	if e.Code != "KeyB" || e.Repeat || e.Mouse != nil {
		t.Errorf("code: %q, repeat: %v, mouse: %+v", e.Code, e.Repeat, e.Mouse)
	}

	hlivetest.FatalOnErr(t, field.Focus())

	// Down again without going up is what happens when it's held
	for _, repeat := range []bool{false, true} {
		hlivetest.FatalOnErr(t, page.Keyboard().Down("c"))

		if e = next("keydown"); e.Key != "c" || e.Repeat != repeat {
			t.Errorf("key: %q, want repeat %v, got %v", e.Key, repeat, e.Repeat)
		}
	}

	if e = next("input"); e.Value == "" || e.Mouse != nil || e.Key != "" {
		t.Errorf("value: %q, mouse: %+v, key: %q", e.Value, e.Mouse, e.Key)
	}
}
