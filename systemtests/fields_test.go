package systemtests_test

import (
	"context"
	"testing"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivekit"
	"github.com/SamHennessy/hlive/hlivetest"
)

// fieldTest is something that the user does to a field, followed by a change made by the server
type fieldTest struct {
	name string
	// Field, and what the server does to it
	field func() (*l.Component, func())
	// JavaScript, el is the field
	user string
	// JavaScript that has to be true at the end
	want string
}

// resetInput does change and then a reset
func resetInput(attrs l.Attrs, change ...any) func() (*l.Component, func()) {
	return func() (*l.Component, func()) {
		c := l.C("input", attrs, l.On("input", func(context.Context, l.Event) {}))

		return c, func() { c.Add(change, hlivekit.ResetField()) }
	}
}

// options has three of them, the first is selected
func options(attrs l.Attrs, change func(sel *l.Component, a, c *l.Tag)) func() (*l.Component, func()) {
	return func() (*l.Component, func()) {
		a := l.T("option", l.Attrs{"value": "a", "selected": ""}, "a")
		c := l.T("option", l.Attrs{"value": "c"}, "c")
		sel := l.C("select", attrs, l.On("change", func(context.Context, l.Event) {}), a, l.T("option", l.Attrs{"value": "b"}, "b"), c)

		return sel, func() { change(sel, a, c) }
	}
}

func runFieldTests(t *testing.T, tests []fieldTest) {
	t.Helper()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			n := newNetwork(t, l.NewPageServer(func() *l.Page {
				field, change := tt.field()
				field.Add(l.Attrs{"id": "field"})

				count := l.Box(0)
				page := l.NewPage()
				page.DOM().Body().Add(
					field,
					l.T("p", l.Attrs{"id": "count"}, count),
					l.C("button", l.Attrs{"id": "change"}, "Change", l.On("click", func(context.Context, l.Event) {
						change()
						count.Lock(func(v int) int { return v + 1 })
					})),
				)

				return page
			}))
			page := openPage(t, n.URL)

			// More than once, as a field is different once it's been changed
			for _, count := range []string{"1", "2"} {
				eval(t, page, `(() => { const el = document.querySelector("#field"); `+tt.user+` })()`)
				hlivetest.Click(t, page, "#change")
				waitForJS(t, page, hasText("#count", count))

				if ok, _ := eval(t, page, `(() => { const el = document.querySelector("#field"); return `+tt.want+` })()`).(bool); !ok {
					t.Errorf("change %s: not true: %s", count, tt.want)
				}
			}
		})
	}
}

// The attributes are only defaults, once the user has changed a field the browser doesn't use them
func TestFields_ServerChangesAttribute(t *testing.T) {
	t.Parallel()

	// Changes to the other one each time
	toggle := func(attrs l.Attrs, start bool) func() (*l.Component, func()) {
		return func() (*l.Component, func()) {
			checked := start
			c := l.C("input", attrs, l.On("change", func(context.Context, l.Event) {}))
			set := func() {
				if checked {
					c.Add(l.Attrs{"checked": ""})
				} else {
					c.Add(l.AttrsOff{"checked"})
				}
			}
			set()

			return c, func() {
				checked = !checked

				set()
			}
		}
	}

	runFieldTests(t, []fieldTest{
		{"checkbox", toggle(l.Attrs{"type": "checkbox"}, false), `el.click(); el.click()`, `el.checked === el.hasAttribute("checked")`},
		{"checkbox on", toggle(l.Attrs{"type": "checkbox"}, true), `el.click(); el.click()`, `el.checked === el.hasAttribute("checked")`},
		{"select", options(nil, func(_ *l.Component, a, c *l.Tag) {
			a.Add(l.AttrsOff{"selected"})
			c.Add(l.Attrs{"selected": ""})
		}), `if (!el.done) { el.value = "c"; el.value = "b"; el.done = true }`, `el.value === "c"`},
		{
			"select multiple", options(l.Attrs{"multiple": ""}, func(_ *l.Component, a, c *l.Tag) {
				a.Add(l.AttrsOff{"selected"})
				c.Add(l.Attrs{"selected": ""})
			}), `if (!el.done) { [...el.options].forEach((o) => { o.selected = !o.selected; o.selected = !o.selected }); el.done = true }`,
			`[...el.selectedOptions].map((o) => o.value).join() === "c"`,
		},
	})
}

func TestFields_Reset(t *testing.T) {
	t.Parallel()

	const typed = `el.focus(); el.value = "typed"; el.dispatchEvent(new Event("input"))`

	runFieldTests(t, []fieldTest{
		{"text", resetInput(l.Attrs{"type": "text"}), typed, `el.value === ""`},
		{"text value", resetInput(l.Attrs{"type": "text", "value": "a"}, l.Attrs{"value": "a"}), typed, `el.value === "a"`},
		{"text changed value", resetInput(l.Attrs{"type": "text", "value": "a"}, l.Attrs{"value": "b"}), typed, `el.value === "b"`},
		{"checkbox", resetInput(l.Attrs{"type": "checkbox"}, l.AttrsOff{"checked"}), `el.click()`, `!el.checked`},
		{"checkbox on", resetInput(l.Attrs{"type": "checkbox", "checked": ""}, l.Attrs{"checked": ""}), `el.click()`, `el.checked`},
		{"textarea", func() (*l.Component, func()) {
			c := l.C("textarea", l.On("input", func(context.Context, l.Event) {}), "text")

			return c, func() { c.Add(hlivekit.ResetField()) }
		}, typed, `el.value === "text"`},
		{"select", options(nil, func(sel *l.Component, _, _ *l.Tag) {
			sel.Add(hlivekit.ResetField())
		}), `el.value = "b"; el.dispatchEvent(new Event("change"))`, `el.value === "a"`},
		{"select multiple", options(l.Attrs{"multiple": ""}, func(sel *l.Component, _, _ *l.Tag) {
			sel.Add(hlivekit.ResetField())
		}), `el.options[0].selected = false; el.options[1].selected = true`, `[...el.selectedOptions].map((o) => o.value).join() === "a"`},
	})
}

// A reset is done once, later renders must not remove what the user enters
func TestFields_ResetOnlyOnce(t *testing.T) {
	t.Parallel()

	runFieldTests(t, []fieldTest{{"text", func() (*l.Component, func()) {
		c := l.C("input", l.On("input", func(context.Context, l.Event) {}))
		first := true

		return c, func() {
			if first {
				c.Add(hlivekit.ResetField())
			}

			first = false
		}
	}, `el.had = (el.had || 0) + 1; el.value = "typed"`, `el.value === (el.had === 1 ? "" : "typed")`}})
}
