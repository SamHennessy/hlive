package systemtests_test

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivekit"
	"github.com/SamHennessy/hlive/hlivetest"
	"github.com/playwright-community/playwright-go"
)

// goTo doesn't wait for the browser to connect
func goTo(t *testing.T, url string) playwright.Page {
	t.Helper()

	page := hlivetest.NewBrowserPage()
	t.Cleanup(func() { page.Close() })

	_, err := page.Goto(url)
	hlivetest.FatalOnErr(t, err)

	return page
}

// The user can type before the browser has connected. The server must only be told about a value after Mount has had the
// chance to change it.
func TestConnect_FieldsAreSentAfterMount(t *testing.T) {
	t.Parallel()

	mount := make(chan struct{})

	var (
		mu   sync.Mutex
		sent []string
	)

	n := newNetwork(t, l.NewPageServer(func() *l.Page {
		got := l.Box("")
		input := func(id string) *l.Component {
			return l.C("input", l.Attrs{"id": id, "value": "html"}, l.On("input", func(_ context.Context, e l.Event) {
				mu.Lock()
				defer mu.Unlock()

				sent = append(sent, id+"="+e.Value)
				got.Set(strings.Join(sent, " "))
			}))
		}
		changed := input("changed")
		form := l.CM("form", changed, input("typed"), input("same"))
		form.SetMount(func(context.Context) {
			<-mount
			changed.Add(l.Attrs{"value": "mount"})
		})

		page := l.NewPage()
		page.DOM().Body().Add(form, l.T("p", l.Attrs{"id": "got"}, got))

		return page
	}))
	page := goTo(t, n.URL)

	hlivetest.FatalOnErr(t, page.Locator("#changed").Fill("user"))
	hlivetest.FatalOnErr(t, page.Locator("#typed").Fill("user"))
	// It won't change the value of a field that has focus
	eval(t, page, `document.activeElement.blur()`)
	waitForJS(t, page, `hlive.received > 0`)
	close(mount)

	waitForJS(t, page, hasText("#got", "changed=mount typed=user"))
	waitForJS(t, page, `document.querySelector("#changed").value === "mount" && document.querySelector("#typed").value === "user"`)
}

// Components that are added by Mount must not change which component an event is for.
func TestConnect_MountAddsComponents(t *testing.T) {
	t.Parallel()

	for _, cached := range []bool{false, true} {
		t.Run(fmt.Sprint("cached=", cached), func(t *testing.T) {
			t.Parallel()

			cache := &mapCache{}
			n := newNetwork(t, l.NewPageServer(func() *l.Page {
				clicked := l.Box("")
				button := func(id string) *l.Component {
					return l.C("button", l.Attrs{"id": id}, id, l.On("click", func(context.Context, l.Event) { clicked.Set(id) }))
				}
				// Before and after what's in the HTML
				list := l.Box(l.G(button("one"), button("two")))
				box := l.CM("div", list)
				box.SetMount(func(context.Context) {
					list.Set(l.G(append(append([]any{button("first")}, list.Get().Get()...), button("last"))...))
				})

				options := []l.PageOption{}
				if cached {
					options = append(options, l.PageOptionCache(cache))
				}

				page := l.NewPage(options...)
				page.DOM().Body().Add(box, button("three"), l.T("p", l.Attrs{"id": "clicked"}, clicked))

				return page
			}))
			page := openPage(t, n.URL)

			waitForJS(t, page, `document.querySelectorAll("button").length === 5`)

			for _, id := range []string{"one", "first", "three", "last", "two"} {
				hlivetest.Click(t, page, "#"+id)
				waitForJS(t, page, hasText("#clicked", id))
			}

			if got := fmt.Sprint(eval(t, page, `new Set([...document.querySelectorAll("[hid]")].map((el) => el.getAttribute("hid"))).size
				=== document.querySelectorAll("[hid]").length`)); got != "true" {
				t.Error("an ID is used twice")
			}
		})
	}
}

// Plugins that run after a message still see what was already in the HTML.
func TestConnect_DiffApply(t *testing.T) {
	t.Parallel()

	n := newNetwork(t, l.NewPageServer(func() *l.Page {
		count := l.Box(0)
		page := l.NewPage()
		page.DOM().Body().Add(
			l.C("div", hlivekit.OnDiffApplyOnce(func(context.Context, l.Event) { count.Lock(func(v int) int { return v + 1 }) })),
			l.T("p", l.Attrs{"id": "count"}, count),
			l.C("button", l.Attrs{"id": "done"}, l.On("click", func(context.Context, l.Event) { count.Lock(func(v int) int { return v + 10 }) })),
		)

		return page
	}))
	page := openPage(t, n.URL)

	waitForJS(t, page, hasText("#count", "1"))
	hlivetest.Click(t, page, "#done")
	waitForJS(t, page, hasText("#count", "11"))
}
