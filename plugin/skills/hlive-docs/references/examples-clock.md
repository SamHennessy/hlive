<!-- Generated from the hlivedocs pages by `make docs` in hlivedocs. Don't edit. -->

# Clock

Push DOM changes from the server without any user interaction.

## Clock

Push browser DOM changes from the server without the need for a user to interact with the page.

The ticker runs in its own goroutine, so it uses hlive.Do to change the page. That runs the change on the session loop, where it can't overlap an event handler, and then renders the page.

### Live Demo

[Open live demo in a new tab ↗](https://hlive.thefam.uk/examples/clock/live)

### Source

```go
package examples

import (
	"context"
	"log"
	"net/http"
	"time"

	l "github.com/SamHennessy/hlive"
	. "github.com/SamHennessy/hlive/hhtml"
)

// ClockDemo serves a live, interactive instance of the Clock example for the
// "Live Demo" iframe. It needs a custom session disconnect timeout, so it
// builds its own *l.PageServer instead of returning a plain *l.Page.
func ClockDemo() http.Handler {
	ps := l.NewPageServer(clockPage)
	// Kill the page session 1 second after the tab is closed
	ps.Sessions.DisconnectTimeout = time.Second

	return ps
}

func clockPage() *l.Page {
	page := l.NewPage()
	describeDemo(page, "clock")
	page.DOM().Head().Add(Link(Rel("stylesheet"), Href("https://cdn.simplecss.org/simple.min.css")))

	page.DOM().Body().Add(
		Header(
			H1("Clock"),
			P("The time updates are being push from the server every 10ms"),
		),
		Main(
			Pre(newClock()),
		),
	)

	return page
}

func newClock() *clock {
	t := l.NewLockBox("")

	return &clock{
		// Forced to a Component (rather than the hhtml Code() tag builder)
		// because the clock struct embeds *l.Component directly.
		Component: l.C("code", "Server: ", t),
		timeStr:   t,
	}
}

type clock struct {
	*l.Component

	timeStr *l.LockBox[string]
	tick    *time.Ticker
}

func (c *clock) Mount(ctx context.Context) {
	log.Println("DEBU: start tick")

	c.tick = time.NewTicker(10 * time.Millisecond)

	go func() {
		for {
			select {
			case <-ctx.Done():
				log.Println("DEBU: tick loop stop: ctx")

				return
			case t := <-c.tick.C:
				// We're not on the session loop here, so use Do to change the page. It will render when it's done.
				l.Do(ctx, func(context.Context) {
					c.timeStr.Set(t.String())
				})
			}
		}
	}()
}

// Unmount is called when the clock is removed from the page, or after the page session has ended
func (c *clock) Unmount(_ context.Context) {
	log.Println("DEBU: stop tick")

	if c.tick != nil {
		c.tick.Stop()
	}
}
```
