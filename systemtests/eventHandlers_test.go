package systemtests_test

import (
	"context"
	"testing"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivetest"
)

// Looking for elements that need event handlers is slow, so it must only be done when there could be some. If it's not done
// when it should be, then the element ignores the user.
func TestEventHandlers_OnlySetWhenChanged(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		// Changes box, count is an event handler for new things
		change func(box *l.Component, first, count *l.EventBinding)
		// Element to click on after the change, and how many times that's counted
		click, want string
		isSet       bool
	}{
		{"text", func(box *l.Component, _, _ *l.EventBinding) { box.Add("more text") }, "#box", "1", false},
		{"add attribute", func(box *l.Component, _, _ *l.EventBinding) { box.Add(l.Attrs{"title": "a"}) }, "#box", "1", false},
		{"remove attribute", func(box *l.Component, _, _ *l.EventBinding) { box.Add(l.AttrsOff{"lang"}) }, "#box", "1", false},
		{"add element", func(box *l.Component, _, count *l.EventBinding) {
			box.Add(l.C("b", l.Attrs{"id": "new"}, "new", count))
			// Clicking on the new one also clicks on the box that it's in
		}, "#new", "2", true},
		{"add second handler", func(box *l.Component, _, count *l.EventBinding) { box.Add(count) }, "#box", "2", true},
		{"replace handler", func(box *l.Component, first, count *l.EventBinding) {
			box.RemoveEventBinding(first.ID)
			box.Add(count)
		}, "#box", "1", true},
		// Nothing needs a handler set, the old one is taken off as the change is made
		{"remove handler", func(box *l.Component, first, _ *l.EventBinding) {
			box.RemoveEventBinding(first.ID)
		}, "#box", "0", false},
		// Only what's new is looked at, so the handler has to be found inside it
		{"add element with a handler inside it", func(box *l.Component, _, count *l.EventBinding) {
			box.Add(l.T("p", l.T("span", l.C("b", l.Attrs{"id": "new"}, "new", count))))
		}, "#new", "2", true},
		{"replace element", func(box *l.Component, _, count *l.EventBinding) {
			box.Add(l.C("b", l.Attrs{"id": "new"}, "new", count))
			box.SetName("section")
		}, "#new", "2", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			n := newNetwork(t, l.NewPageServer(func() *l.Page {
				clicks, changes, checks := l.Box(0), l.Box(0), l.Box(0)
				add := func(box *l.NodeBox[int]) l.EventHandler {
					return func(context.Context, l.Event) { box.Lock(func(v int) int { return v + 1 }) }
				}
				first := l.On("click", add(clicks))
				box := l.C("div", l.Attrs{"id": "box", "lang": "en"}, "box", first)

				page := l.NewPage()
				page.DOM().Body().Add(
					box,
					l.T("p", l.Attrs{"id": "clicks"}, clicks),
					l.T("p", l.Attrs{"id": "changes"}, changes),
					l.T("p", l.Attrs{"id": "checks"}, checks),
					l.C("button", l.Attrs{"id": "change"}, "Change", l.On("click", func(ctx context.Context, e l.Event) {
						tt.change(box, first, l.On("click", add(clicks)))
						add(changes)(ctx, e)
					})),
					// Events are handled in order, so once this is done so are the ones before it
					l.C("button", l.Attrs{"id": "check"}, "Check", l.On("click", add(checks))),
				)

				return page
			}))
			page := openPage(t, n.URL)

			eval(t, page, `(() => {
				window.setCount = 0;
				const set = hlive.setEventHandlers;
				hlive.setEventHandlers = () => { window.setCount++; set(); };
			})()`)

			hlivetest.Click(t, page, "#change")
			waitForJS(t, page, hasText("#changes", "1"))

			if isSet, _ := eval(t, page, `window.setCount > 0`).(bool); isSet != tt.isSet {
				t.Errorf("handlers set: got %v, want %v", isSet, tt.isSet)
			}

			hlivetest.Click(t, page, tt.click)
			hlivetest.Click(t, page, "#check")
			waitForJS(t, page, hasText("#checks", "1"))

			if ok, _ := eval(t, page, hasText("#clicks", tt.want)).(bool); !ok {
				t.Errorf("clicks: got %v, want %s", eval(t, page, `document.querySelector("#clicks").textContent`), tt.want)
			}
		})
	}
}
