<!-- Generated from the hlivedocs pages by `make docs` in hlivedocs. Don't edit. -->

# Background Work

Do something slow, and show its progress, while the page keeps working.

## Background Work

Event handlers for a page run one at a time, so a slow one would stop the page from responding. This example uses hlive.Async to do the slow work in the background, and to update the page with the result or an error when it's done.

While it's working it uses hlive.Do to update the progress bar. Click the counter at the same time to see that the page is still responding.

### Live Demo

[Open live demo in a new tab ↗](https://hlive.thefam.uk/examples/background-work/live)

### Source

```go
package examples

import (
	"context"
	"errors"
	"strconv"
	"time"

	l "github.com/SamHennessy/hlive"
	. "github.com/SamHennessy/hlive/hhtml"
)

const reportSteps = 10

// BackgroundWorkDemo is a live, interactive instance of the Background Work
// example, served for the "Live Demo" iframe.
func BackgroundWorkDemo() *l.Page {
	var (
		status   = l.Box("Not started")
		progress = l.NewLockBox("0")
		clicks   = l.Box(0)
		// Only used on the session loop, so it doesn't need a lock
		running bool
	)

	start := func(fail bool) l.EventHandler {
		return func(ctx context.Context, _ l.Event) {
			// The user can click again while the work is running
			if running {
				return
			}

			running = true

			progress.Set("0")
			status.Set("Working...")

			l.Async(ctx,
				// Runs in the background, so the page keeps working
				func(ctx context.Context) (string, error) {
					return buildReport(ctx, fail, func(step int) {
						// We're not on the session loop here, so use Do to change the page
						l.Do(ctx, func(context.Context) {
							progress.Set(strconv.Itoa(step))
						})
					})
				},
				// Runs on the session loop when the work has finished
				func(_ context.Context, report string, err error) {
					running = false

					if err != nil {
						status.Set("Failed: " + err.Error())

						return
					}

					status.Set(report)
				},
			)
		}
	}

	page := l.NewPage()
	describeDemo(page, "background-work")
	page.DOM().Head().Add(Link(Rel("stylesheet"), Href("https://cdn.simplecss.org/simple.min.css")))

	page.DOM().Body().Add(
		Header(
			H1("Background Work"),
			P("Do something slow without holding up the page."),
		),
		Main(
			P(
				Button(Id("start"), "Build Report", l.On("click", start(false))), " ",
				Button(Id("fail"), "Build Report With an Error", l.On("click", start(true))),
			),
			P(
				Progress(Max(strconv.Itoa(reportSteps)), l.AttrsLockBox{"value": progress}), " ",
				Span(Id("status"), status),
			),
			P("The page still works while you wait:"),
			Button(Id("clicks"), "Clicks: ", clicks, l.On("click", func(context.Context, l.Event) {
				clicks.Lock(func(v int) int { return v + 1 })
			})),
		),
	)

	return page
}

// buildReport is a stand in for a slow database query, or a call to another service.
func buildReport(ctx context.Context, fail bool, onStep func(step int)) (string, error) {
	for step := 1; step <= reportSteps; step++ {
		select {
		case <-ctx.Done():
			// The user has gone, there's no need to finish
			return "", ctx.Err()
		case <-time.After(400 * time.Millisecond):
		}

		if fail && step == reportSteps/2 {
			return "", errors.New("lost connection to the database")
		}

		onStep(step)
	}

	return "Your report is ready", nil
}
```
