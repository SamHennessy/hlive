package demo

import (
	"context"
	"maps"
	"slices"
	"strconv"
	"sync"
	"time"

	l "github.com/SamHennessy/hlive"
	. "github.com/SamHennessy/hlive/hhtml"
	docpage "github.com/SamHennessy/hlive/hlivedocs/page"
	"github.com/SamHennessy/hlive/hlivedocs/sessions"
	"github.com/SamHennessy/hlive/hlivedocs/src/colorgen"
)

// counter is one button's count, which every page shows. It tells each of them when it changes.
type counter struct {
	count *l.LockBox[int]

	mu sync.Mutex
	// listeners has one for each page that's open. A page has to remove its own when it ends, or the page can never be
	// freed.
	listeners map[uint64]func(count int)
	nextID    uint64
}

func newCounter() *counter {
	return &counter{
		count:     l.NewLockBox(0),
		listeners: map[uint64]func(int){},
	}
}

// register calls fn when the count changes, until the function that it returns is called.
func (c *counter) register(fn func(count int)) func() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.nextID++
	id := c.nextID
	c.listeners[id] = fn

	return func() {
		c.mu.Lock()
		defer c.mu.Unlock()

		delete(c.listeners, id)
	}
}

func (c *counter) inc() {
	c.count.Lock(func(v int) int {
		v++

		return v
	})

	count := c.count.Get()

	// Not locked while calling them, as they render, which can register more
	c.mu.Lock()
	listeners := slices.Collect(maps.Values(c.listeners))
	c.mu.Unlock()

	for _, fn := range listeners {
		fn(count)
	}
}

func clickerColor(count int) string {
	if count == 0 {
		return "#ffffff"
	}

	return colorgen.GenerateColor(count)
}

func clickers(counts []*counter) []*l.ComponentMountable {
	g := make([]*l.ComponentMountable, 0, len(counts))

	for _, count := range counts {
		btn := l.CM("button", l.Class("btn-clicker"),
			l.Style{"background-color": clickerColor(count.count.Get())},
			count.count,
			l.On("click", func(_ context.Context, _ l.Event) {
				count.inc()
			}),
			l.On("mouseEnter", func(ctx context.Context, e l.Event) {
				e.Binding.Component.(l.Adder).Add(l.Class("btn-clicker-active"))
				l.RenderComponent(ctx, e.Binding.Component)
			}),
			l.On("mouseLeave", func(ctx context.Context, e l.Event) {
				e.Binding.Component.(l.Adder).Add(l.ClassOff("btn-clicker-active"))
				l.RenderComponent(ctx, e.Binding.Component)
			}),
		)
		btn.AutoRender = false

		var unregister func()

		btn.SetMount(func(ctx context.Context) {
			unregister = count.register(func(count int) {
				btn.Add(l.Style{"background-color": clickerColor(count)})
				l.RenderComponent(ctx, btn)
			})
		})

		// Called when the page session has ended. Without this the counter would keep the page for as long as the server runs.
		btn.SetUnmount(func(context.Context) {
			unregister()
		})

		g = append(g, btn)
	}

	return g
}

func Clickers() *l.PageServer {
	size := 10_000
	counts := make([]*counter, size)
	for i := range size {
		counts[i] = newCounter()
	}

	return clickerServer(counts)
}

// clickerServer serves a page with a button for each counter.
func clickerServer(counts []*counter) *l.PageServer {

	f := func() *l.Page {
		page := l.NewPage()

		loadingCount := l.NewLockBox(0)
		loading := l.C("h2", "Loading... ", loadingCount)
		loading.AutoRender = false

		run := l.NewLockBox(true)
		clickerBox := l.CM("div", loading)
		clickerBox.AutoRender = false
		clickerBox.SetMount(func(ctx context.Context) {
			go func() {
				l.RenderComponent(ctx, clickerBox)

				clickerCol := Div(Class("column-clicker"))

				clickerBox.Add(
					Div(Class("row-clicker"),
						Div(Class("column-clicker"), "100"),
						clickerCol,
					),
				)

				list := clickers(counts)
				for i := 0; i < len(list) && run.Get(); i++ {
					clickerCol.Add(list[i])
					if i > 0 && i%100 == 0 {
						clickerCol = Div(Class("column-clicker"))

						clickerBox.Add(
							Div(Class("row-clicker"),
								Div(Class("column-clicker"), strconv.Itoa(i+100)),
								clickerCol,
							),
						)
					}
					if i > 0 && i%500 == 0 {
						l.RenderComponent(ctx, clickerBox)
					}

					if i > 0 && i%100 == 0 {
						go func() {
							loadingCount.Set(i)
							l.RenderComponent(ctx, loading)
						}()
					}

				}
				l.RenderComponent(ctx, clickerBox)

				loadingCount.Set(len(list))
				l.RenderComponent(ctx, loading)
				go func() {
					time.Sleep(time.Millisecond * 100)
					loading.Add(l.Style{"display": "none"})
					l.RenderComponent(ctx, loading)
				}()
			}()
		})

		// Unmount
		// Called when the page session has ended, as this is never removed from the page
		clickerBox.SetUnmount(func(ctx context.Context) {
			run.Set(false)
		})

		docpage.DocPage(page, "HLive - 10,000 Clickers", "10,000 Clickers", "/demos/clickers",
			"10,000 independent, stateful buttons updating live over a single WebSocket — proof that HLive's diffing engine scales without breaking a sweat. "+
				"The counts live on the server, so they persist across page reloads and stay in sync across every open tab and browser. "+
				"Try opening two tabs side by side and clicking in one — watch the other update instantly.",
			Section(
				Class("content-section"),
				Div(
					Class("api-method"),
					clickerBox,
				),
			),
		)

		return page
	}

	ps := l.NewPageServer(f)
	// Kill the page session 1 second after the tab is closed
	ps.Sessions.DisconnectTimeout = time.Second
	sessions.Track("clickers", ps.Sessions)
	// All of the buttons are sent as messages, and they're much smaller when compressed
	ps.Upgrader.EnableCompression = true

	return ps
}
