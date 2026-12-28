package demo

import (
	"context"
	"fmt"
	"math/rand/v2"
	"net/http"
	"time"

	l "github.com/SamHennessy/hlive"
	. "github.com/SamHennessy/hlive/hhtml"
	docpage "github.com/SamHennessy/hlive/hlivedocs/page"
)

const (
	latencyCells = 2000
	// The cells are in groups so that a change to one of them doesn't mean looking at all of them
	latencyGroup = 40
	// How many of the last times are in an average, the script uses the same number
	latencyKeep = 20
)

// Latency shows how long a small and a big change to the same page take, as they happen.
func Latency() http.Handler {
	ps := l.NewPageServer(latencyPage)
	// There's nothing large to send us
	ps.MaxMessageSize = 64 * 1024
	// A change to every cell compresses well, and there's nothing secret on it
	ps.Upgrader.EnableCompression = true

	return ps
}

// latencyTimes is the server's times for one kind of change.
type latencyTimes struct {
	last, avg, count *l.LockBox[string]
	times            []time.Duration
	total            int
}

func newLatencyTimes() *latencyTimes {
	return &latencyTimes{
		last:  l.NewLockBox("–"),
		avg:   l.NewLockBox("–"),
		count: l.NewLockBox("0"),
	}
}

func (lt *latencyTimes) add(d time.Duration) {
	lt.total++

	lt.times = append(lt.times, d)
	if len(lt.times) > latencyKeep {
		lt.times = lt.times[1:]
	}

	var sum time.Duration
	for _, t := range lt.times {
		sum += t
	}

	lt.last.Set(latencyFormat(d))
	lt.avg.Set(latencyFormat(sum / time.Duration(len(lt.times))))
	lt.count.Set(fmt.Sprint(lt.total))
}

func latencyFormat(d time.Duration) string {
	if d < time.Millisecond {
		return fmt.Sprintf("%.0f µs", float64(d)/float64(time.Microsecond))
	}

	return fmt.Sprintf("%.2f ms", float64(d)/float64(time.Millisecond))
}

// latencyDemo is one visitor's grid. Event handlers and page hooks for a page never overlap, so it doesn't need a lock.
type latencyDemo struct {
	values []*l.LockBox[int]
	cells  []*l.Tag
	// The cell that the last small change was made to
	marked int
	// The times for the change that's being made, nil when it's not one of ours
	timing     *latencyTimes
	start      time.Time
	small, big *latencyTimes
}

func newLatencyDemo() *latencyDemo {
	d := &latencyDemo{
		values: make([]*l.LockBox[int], latencyCells),
		cells:  make([]*l.Tag, latencyCells),
		marked: -1,
		small:  newLatencyTimes(),
		big:    newLatencyTimes(),
	}

	for i := range d.values {
		d.values[i] = l.NewLockBox(0)
		d.cells[i] = l.T("span", d.values[i])
	}

	return d
}

// changeOne is the small change, one cell gets a new number and is marked.
func (d *latencyDemo) changeOne(_ context.Context, _ l.Event) {
	if d.marked >= 0 {
		d.cells[d.marked].Add(l.ClassOff("lat-marked"))
	}

	d.marked = rand.IntN(latencyCells) //nolint:gosec // It's not a secret

	d.cells[d.marked].Add(l.Class("lat-marked"))
	d.values[d.marked].Lock(latencyNext)

	d.timing = d.small
}

// changeAll is the big change, every cell gets a new number.
func (d *latencyDemo) changeAll(_ context.Context, _ l.Event) {
	for _, value := range d.values {
		value.Lock(latencyNext)
	}

	d.timing = d.big
}

// latencyNext keeps the numbers to two digits, so that the cells don't change size.
func latencyNext(v int) int { return (v + 1) % 100 }

// hooks times a change from when its event arrives until its message has been given to the WebSocket.
func (d *latencyDemo) hooks(page *l.Page) {
	page.HookBeforeEventAdd(func(ctx context.Context, e l.Event) (context.Context, l.Event) {
		d.start = time.Now()

		return ctx, e
	})

	page.HookAfterRenderAdd(func(ctx context.Context, _ []l.Diff, _ chan<- l.MessageWS) {
		if d.timing == nil {
			return
		}

		d.timing.add(time.Since(d.start))
		d.timing = nil

		// Show the time, this render isn't timed
		l.Render(ctx)
	})
}

func (d *latencyDemo) view() l.Adder {
	grid := Div(Class("lat-grid"))

	var group l.Adder
	for i, cell := range d.cells {
		if i%latencyGroup == 0 {
			group = Div()
			grid.Add(group)
		}

		group.Add(cell)
	}

	return Div(Class("lat"),
		Div(Class("lat-panels"),
			d.panel("small", "Small Change", "Change 1 cell", "1 of the 2,000 cells gets a new number.", d.small, d.changeOne),
			d.panel("big", "Big Change", "Change every cell", "All 2,000 cells get a new number.", d.big, d.changeAll),
		),
		grid,
	)
}

// panel is the button and the times for one kind of change. The script fills in the browser's times, they start with a
// dash so that there's a text node for it to change.
func (d *latencyDemo) panel(kind, title, button, about string, times *latencyTimes, handler l.EventHandler) l.Adder {
	return Div(Class("lat-panel"),
		H3(title),
		P(Class("lat-about"), about),
		Div(Class("lat-bar"),
			l.C("button", l.Attrs{"data-latency": kind}, l.On("click", handler), button),
			Label(Input(Type("checkbox"), Id("lat-"+kind+"-repeat")), " Keep going"),
		),
		Table(
			Thead(Tr(Th(), Th("Last"), Th("Average"))),
			Tbody(
				Tr(Th("Server"), Td(times.last), Td(times.avg)),
				Tr(Th("Round trip"), Td(Id("lat-"+kind+"-last"), "–"), Td(Id("lat-"+kind+"-avg"), "–")),
			),
		),
		P(Class("lat-count"), "Changes made: ", times.count),
	)
}

// latencyScript times a click until the page has been updated. It only changes the text of nodes that HLive never
// changes, so HLive can still find its way around the page.
const latencyScript = `
(function () {
    const keep = 20;
    const times = {small: [], big: []};
    let pending = null;

    function format(ms) {
        return ms < 1 ? Math.round(ms * 1000) + " µs" : ms.toFixed(2) + " ms";
    }

    function show(id, ms) {
        const el = document.getElementById(id);
        if (el && el.firstChild) {
            el.firstChild.nodeValue = format(ms);
        }
    }

    // Capture, so that the clock starts before HLive sends the event
    document.addEventListener("click", function (e) {
        const button = e.target.closest && e.target.closest("[data-latency]");
        if (button) {
            pending = {kind: button.dataset.latency, button: button, start: performance.now()};
        }
    }, true);

    hlive.afterMessage.set("latency", function () {
        if (pending === null) {
            return;
        }

        const done = pending;
        pending = null;

        const list = times[done.kind];
        list.push(performance.now() - done.start);
        if (list.length > keep) {
            list.shift();
        }

        show("lat-" + done.kind + "-last", list[list.length - 1]);
        show("lat-" + done.kind + "-avg", list.reduce((a, b) => a + b, 0) / list.length);

        const repeat = document.getElementById("lat-" + done.kind + "-repeat");
        if (repeat && repeat.checked) {
            setTimeout(function () {
                if (repeat.checked && pending === null) {
                    done.button.click();
                }
            }, 250);
        }
    });
})();
`

func latencyPage() *l.Page {
	page := l.NewPage()

	d := newLatencyDemo()
	d.hooks(page)

	docpage.DocPage(page, "HLive - Latency Demo", "Latency", "/demos/latency",
		Div(Class("page-header"),
			H1(Class("page-title"), "Latency"),
			P(Class("page-subtitle"),
				"How long a change takes, measured as you make it. Both buttons change the same page, one changes a single cell and the "+
					"other changes all of them.",
			),
		),
		Section(Class("content-section"), d.view()),
		Section(Class("content-section"), Id("what-is-measured"),
			H2("What's Measured"),
			Ul(
				Li(Strong("Server"), " is from when the click arrives at the server until the message with the changes has been "+
					"handed to the WebSocket. That's the event handler, finding what's different, and writing the message."),
				Li(Strong("Round trip"), " is what you wait for. It's from the click in your browser until the page has been "+
					"updated, so it adds the network both ways, and the browser making the changes. It doesn't include the browser painting."),
			),
			P("The average is of the last ", fmt.Sprint(latencyKeep), " changes. The server's time is sent in a second message, after the "+
				"one that's timed. ", Strong("Keep going"),
				" makes the same change 4 times a second, until you turn it off."),
		),
		Section(Class("content-section"), Id("how-it-works"),
			H2("How It Works"),
			Ul(
				Li(Strong("Each cell's number is in a "), Code("LockBox"), ". The event handler changes the value, and HLive works out what "+
					"to send. See ", A(Href("/concepts#differ"), "Differ"), "."),
				Li(Strong("The server is timed with page hooks."), " One runs before each event, and another after each render. See ",
					A(Href("/concepts#page-hooks"), "Page Hooks"), "."),
				Li(Strong("The browser is timed with a client hook."), " ", Code("afterMessage"), " is called when a message has been "+
					"processed. See ", A(Href("/plugins"), "Plugins"), "."),
			),
		),
	)

	page.DOM().Head().Add(Link(Rel("stylesheet"), Href("/assets/latency.css")))
	page.DOM().Body().Add(l.T("script", l.HTML(latencyScript)))

	return page
}
