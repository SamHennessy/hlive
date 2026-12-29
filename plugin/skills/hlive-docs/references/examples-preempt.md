<!-- Generated from the hlivedocs pages by `make docs` in hlivedocs. Don't edit. -->

# Preempt

Update the browser optimistically before the server responds.

## Preempt

Preempt lets the browser update optimistically before the server responds, instead of waiting on the round trip.

Both buttons take two seconds to update their count, to simulate a slow operation. They use hlive.Async so that the rest of the page isn't held up. On the first button, hlivekit.PreemptDisableOn disables the button in the browser immediately on click, before the event even reaches the server, and it's enabled again when the work is done. The second button has no such binding, so it stays clickable, and every extra click starts the work again.

Click both buttons a few times to see the difference.

### Live Demo

[Open live demo in a new tab ↗](https://hlive.thefam.uk/examples/preempt/live)

### Source

```go
package examples

import (
	"context"
	"time"

	l "github.com/SamHennessy/hlive"
	. "github.com/SamHennessy/hlive/hhtml"
	"github.com/SamHennessy/hlive/hlivekit"
)

// PreemptDemo is a live, interactive instance of the Preempt example, served
// for the "Live Demo" iframe.
func PreemptDemo() *l.Page {
	page := l.NewPage()
	describeDemo(page, "preempt")
	page.DOM().Head().Add(Link(Rel("stylesheet"), Href("https://cdn.simplecss.org/simple.min.css")))

	countWith := l.Box(0)

	// Forced to a Component (rather than the hhtml Button() tag builder)
	// because its click binding is attached after creation.
	btnWith := l.C("button", countWith)

	btnWith.Add(hlivekit.PreemptDisableOn(l.On("click",
		func(ctx context.Context, _ l.Event) {
			l.Async(ctx, slowOperation, func(_ context.Context, add int, err error) {
				// Always enable the button, so the user can try again after an error
				btnWith.Add(l.AttrsOff{"disabled"})

				if err == nil {
					countWith.Lock(func(v int) int { return v + add })
				}
			})
		}),
	))

	countWithout := l.Box(0)

	btnWithout := l.C("button", countWithout)

	btnWithout.Add(l.On("click",
		func(ctx context.Context, _ l.Event) {
			l.Async(ctx, slowOperation, func(_ context.Context, add int, err error) {
				if err == nil {
					countWithout.Lock(func(v int) int { return v + add })
				}
			})
		}),
	)

	page.DOM().Body().Add(
		Header(
			H1("Preempt - Client Side First Code"),
			P("Update the client side DOM before the server side."),
		),
		Main(
			P("Each click starts 2 seconds of work, to simulate a long processing time. "+
				"The first button will be disabled in the browser first to prevent extra clicks. Now click the "+
				"buttons as many times as you can to see the difference"),
			"Clicks With: ",
			btnWith,
			Br(),
			"Clicks Without: ",
			btnWithout,
		),
	)

	return page
}

// slowOperation is a stand in for something like taking a payment. It returns how much to add to the count.
func slowOperation(ctx context.Context) (int, error) {
	select {
	case <-ctx.Done():
		// The user has gone
		return 0, ctx.Err()
	case <-time.After(2 * time.Second):
		return 1, nil
	}
}
```
