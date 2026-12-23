package systemtests_test

import (
	"context"
	"fmt"
	"math/rand/v2"
	"strings"
	"sync"
	"testing"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivekit"
	"github.com/SamHennessy/hlive/hlivetest"
	"github.com/playwright-community/playwright-go"
)

func eval(t *testing.T, page playwright.Page, js string) any {
	t.Helper()

	got, err := page.Evaluate(js)
	if err != nil {
		t.Fatal(err)
	}

	return got
}

// A row that was there last time must still be the same element
const replaced = `(() => {
	const last = window.rows || {}, bad = [];
	window.rows = {};
	document.querySelectorAll("#list > *").forEach(e => {
		const name = e.dataset.name;
		if (last[name] && last[name] !== e) { bad.push(name) }
		window.rows[name] = e;
	});
	return bad.join(" ");
})()`

const rowNames = `[...document.querySelectorAll("#list > *")].map(e => e.dataset.name).join(" ")`

// Not ClickAndWait, as that only works for page renders
func clickAndWaitForRows(t *testing.T, page playwright.Page, selector, want string) {
	t.Helper()

	hlivetest.Click(t, page, selector)
	waitForRows(t, page, want)
}

func waitForRows(t *testing.T, page playwright.Page, want string) {
	t.Helper()

	_, err := page.WaitForFunction(fmt.Sprintf("%s === %q", rowNames, want), nil,
		playwright.PageWaitForFunctionOptions{Timeout: playwright.Float(5000)})
	if err != nil {
		t.Fatalf("want rows %q, got %q: %v", want, eval(t, page, rowNames), err)
	}
}

func keyedRow(name string) *l.ComponentMountable {
	return l.CM("div", l.Attrs{"data-name": name}, l.C("input", l.Attrs{"id": "in-" + name}), " "+name)
}

// Every change is also made to a copy of the list, and the browser must end up the same. Elements are marked, so that we
// know if one has been swapped for another.
func TestKeyedList_Random(t *testing.T) {
	t.Parallel()

	for name, render := range map[string]func(ctx context.Context, list *l.Component){
		"page":      func(context.Context, *l.Component) {},
		"component": func(ctx context.Context, list *l.Component) { l.RenderComponent(ctx, list) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			r := rand.New(rand.NewPCG(1, 2))
			box := l.Box(l.G())
			changed := make(chan struct{}, 1)

			var (
				mu   sync.Mutex
				rows []*l.ComponentMountable
				want []string
				next int
			)

			change := func() {
				mu.Lock()
				defer mu.Unlock()

				for i := r.IntN(4); i > 0; i-- {
					next++
					at := r.IntN(len(rows) + 1)
					name := fmt.Sprint("n", next)
					rows = append(rows[:at:at], append([]*l.ComponentMountable{keyedRow(name)}, rows[at:]...)...)
					want = append(want[:at:at], append([]string{name}, want[at:]...)...)
				}

				for i := r.IntN(4); i > 0 && len(rows) > 0; i-- {
					at := r.IntN(len(rows))
					rows = append(rows[:at:at], rows[at+1:]...)
					want = append(want[:at:at], want[at+1:]...)
				}

				if r.IntN(2) == 0 {
					r.Shuffle(len(rows), func(i, j int) {
						rows[i], rows[j] = rows[j], rows[i]
						want[i], want[j] = want[j], want[i]
					})
				}

				g := l.G()
				for _, row := range rows {
					g.Add(row)
				}

				box.Set(g)
			}

			change()

			h := setup(t, func() *l.Page {
				page := l.NewPage()
				list := l.C("div", l.Attrs{"id": "list"}, box)
				btn := l.C("button", l.Attrs{"id": "btn"}, l.On("click", func(ctx context.Context, _ l.Event) {
					change()
					changed <- struct{}{}
					render(ctx, list)
				}))
				btn.AutoRender = name == "page"
				page.DOM().Body().Add(btn, list)

				return page
			})
			defer h.teardown()

			for i := 0; i < 40; i++ {
				hlivetest.Click(t, h.pwpage, "#btn")
				<-changed

				mu.Lock()
				names := strings.Join(want, " ")
				mu.Unlock()

				waitForRows(t, h.pwpage, names)
				hlivetest.DiffFatal(t, "", eval(t, h.pwpage, replaced))
			}
		})
	}
}

func TestKeyedList_KeepsBrowserState(t *testing.T) {
	t.Parallel()

	// Older browsers don't have moveBefore
	for name, before := range map[string]string{"moveBefore": "", "insertBefore": "delete Element.prototype.moveBefore"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			h := setup(t, func() *l.Page {
				a, b, c := keyedRow("a"), keyedRow("b"), keyedRow("c")
				box := l.Box(l.G(a, b, c))
				page := l.NewPage()
				page.DOM().Body().Add(
					l.C("div", l.Attrs{"id": "list"}, box),
					// Not a click as that would take the focus
					l.C("button", l.Attrs{"id": "btn"}, l.On("order", func(context.Context, l.Event) {
						box.Set(l.G(keyedRow("new"), c, b, a))
					})),
				)

				return page
			})
			defer h.teardown()

			if _, err := h.pwpage.WaitForFunction(`hlive.conn && hlive.conn.readyState === 1 && !!document.querySelector("#list > [hid]")`, nil); err != nil {
				t.Fatal(err)
			}

			eval(t, h.pwpage, `() => {`+before+`;
				for (const n of ["a", "b", "c"]) {
					const el = document.getElementById("in-" + n);
					el.value = "typed " + n;
				}
			}`)

			eval(t, h.pwpage, `() => { const el = document.getElementById("in-a"); el.focus(); el.setSelectionRange(2, 4);
				document.getElementById("btn").dispatchEvent(new Event("order")) }`)

			if _, err := h.pwpage.WaitForFunction(rowNames+` === "new c b a"`, nil); err != nil {
				t.Fatal(err, eval(t, h.pwpage, rowNames))
			}

			hlivetest.Diff(t, "|typed c|typed b|typed a",
				eval(t, h.pwpage, `[...document.querySelectorAll("#list input")].map(e => e.value).join("|")`))
			hlivetest.Diff(t, "in-a 2 4",
				eval(t, h.pwpage, `(e => e.id + " " + e.selectionStart + " " + e.selectionEnd)(document.activeElement)`))
		})
	}
}

// The deletes used to be in the wrong order when only the list was rendered
func TestKeyedList_RemoveFromEndRenderComponent(t *testing.T) {
	t.Parallel()

	h := setup(t, func() *l.Page {
		list := l.C("div", l.Attrs{"id": "list"})
		box := l.Box(l.G(l.T("i", l.Attrs{"data-name": "a"}), l.T("i", l.Attrs{"data-name": "b"}),
			l.T("i", l.Attrs{"data-name": "c"}), l.T("i", l.Attrs{"data-name": "d"})))
		list.Add(box)

		btn := l.C("button", l.Attrs{"id": "btn"}, l.On("click", func(ctx context.Context, _ l.Event) {
			box.Set(l.G(l.T("i", l.Attrs{"data-name": "a"})))
			l.RenderComponent(ctx, list)
		}))
		btn.AutoRender = false

		page := l.NewPage()
		page.DOM().Body().Add(btn, list)

		return page
	})
	defer h.teardown()

	clickAndWaitForRows(t, h.pwpage, "#btn", "a")
}

func TestKeyedList_ComponentList(t *testing.T) {
	t.Parallel()

	h := setup(t, func() *l.Page {
		list := hlivekit.List("div", l.Attrs{"id": "list"})
		page := l.NewPage()

		for _, name := range []string{"a", "b", "c", "d"} {
			row := keyedRow(name)
			row.Add(l.C("button", l.Attrs{"id": "del-" + name}, l.On("click", func(context.Context, l.Event) {
				list.RemoveItems(row)
			})))
			list.AddItem(row)
		}

		page.DOM().Body().Add(list)

		return page
	})
	defer h.teardown()

	for _, step := range []struct{ click, want string }{{"b", "a c d"}, {"d", "a c"}, {"a", "c"}, {"c", ""}} {
		clickAndWaitForRows(t, h.pwpage, "#del-"+step.click, step.want)
	}
}
