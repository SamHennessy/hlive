package demo

import (
	"context"
	"strconv"
	"time"

	l "github.com/SamHennessy/hlive"
	. "github.com/SamHennessy/hlive/hhtml"
	docpage "github.com/SamHennessy/hlive/hlivedocs/page"
	"github.com/SamHennessy/hlive/hlivedocs/src/colorgen"
	"github.com/SamHennessy/hlive/hlivekit"
)

type counter struct {
	sub   *hlivekit.PubSub
	count *l.LockBox[int]
}

func newCounter() *counter {
	return &counter{
		sub:   hlivekit.NewPubSub(),
		count: l.NewLockBox(0),
	}
}

func (c *counter) register(fn func(count int)) {
	c.sub.SubscribeFunc(func(message hlivekit.QueueMessage) {
		fn(message.Value.(int))
	}, "inc")
}

func (c *counter) inc() {
	c.count.Lock(func(v int) int {
		v++
		return v
	})

	c.sub.Publish("inc", c.count.Get())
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

		btn.SetMount(func(ctx context.Context) {
			count.register(func(count int) {
				btn.Add(l.Style{"background-color": clickerColor(count)})
				l.RenderComponent(ctx, btn)
			})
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

		page.DOM().Head().Add(
			Meta(
				Charset("UTF-8"),
			),
			Meta(
				Content("width=device-width, initial-scale=1.0"),
			),
			Title(
				"HLive - 10,000 Clickers",
			),
			Link(
				Href("/assets/reset.css"), Rel("stylesheet"),
			),
			Link(
				Href("/assets/content.css"), Rel("stylesheet"),
			),
		)

		page.DOM().Body().Add(
			Div(
				Class("container"),
				docpage.DocHeader("10,000 Clickers"),
				docpage.Sidebar("/demos/clickers"),
				Main(
					Class("main"),
					Div(
						Class("content"),
						Div(
							Class("page-header"),
							H1(
								Class("page-title"),
								"10,000 Clickers",
							),
							P(
								Class("page-subtitle"),
								"10,000 independent, stateful buttons updating live over a single WebSocket — proof that HLive's diffing engine scales without breaking a sweat. "+
									"The counts live on the server, so they persist across page reloads and stay in sync across every open tab and browser. "+
									"Try opening two tabs side by side and clicking in one — watch the other update instantly.",
							),
						),
						Section(
							Class("content-section"),
							Div(
								Class("api-method"),
								clickerBox,
							),
						),
					),
				),
			),
			docpage.PageInteractivityScript(),
		)

		return page
	}

	ps := l.NewPageServer(f)
	// Kill the page session 1 second after the tab is closed
	ps.Sessions.DisconnectTimeout = time.Second
	// All of the buttons are sent as messages, and they're much smaller when compressed
	ps.Upgrader.EnableCompression = true

	return ps
}
