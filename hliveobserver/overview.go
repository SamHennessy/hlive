package hliveobserver

import (
	"fmt"
	"runtime"
	"strconv"
	"strings"
	"time"

	l "github.com/SamHennessy/hlive"
)

const (
	sparkWidth  = 240
	sparkHeight = 48
	// Room for the line at the top and bottom
	sparkPad = 3
)

// spark is a small chart of the history of one value, with the latest value above it. The elements are never replaced,
// only their attributes, as HLive couldn't make a new SVG element.
type spark struct {
	value  *l.LockBox[string]
	span   *l.LockBox[string]
	line   *l.Tag
	svg    *l.Tag
	format func(float64) string
}

func newSpark(format func(float64) string) *spark {
	return &spark{
		value:  l.NewLockBox("–"),
		span:   l.NewLockBox("–"),
		line:   l.T("polyline", l.Attrs{"points": ""}),
		format: format,
	}
}

func (s *spark) card(title string) l.Adder {
	s.svg = l.T("svg",
		attrs("viewBox", fmt.Sprintf("0 0 %d %d", sparkWidth, sparkHeight), "preserveAspectRatio", "none",
			"class", "spark", "role", "img", "aria-label", title+" history", "data-labels", ""),
		s.line,
	)

	return l.T("section", l.Class("card stat"),
		l.T("h2", title), l.T("p", l.Class("big"), s.value), s.svg, l.T("p", l.Class("muted"), s.span),
	)
}

func (s *spark) set(values []float64) {
	low, high := values[0], values[0]
	labels := make([]string, len(values))

	for i, value := range values {
		low, high = min(low, value), max(high, value)
		labels[i] = s.format(value)
	}

	points := make([]string, len(values))

	for i, value := range values {
		// The newest is at the right, and the older ones move left as more arrive
		x := float64(sparkWidth) - float64(len(values)-1-i)*float64(sparkWidth)/(historyLength-1)
		y := float64(sparkHeight) / 2 //nolint:mnd // when it's flat

		if high > low {
			y = sparkHeight - sparkPad - (value-low)/(high-low)*(sparkHeight-2*sparkPad)
		}

		points[i] = fmt.Sprintf("%.1f,%.1f", x, y)
	}

	s.value.Set(labels[len(labels)-1])
	s.span.Set("Low " + s.format(low) + " · High " + s.format(high))
	s.line.Add(l.Attrs{"points": strings.Join(points, " ")})
	s.svg.Add(l.Attrs{"data-labels": strings.Join(labels, "|")})
}

// memoryBar shows how the memory that Go has from the operating system is used.
type memoryBar struct {
	segments [4]*l.Tag
	values   [4]*l.LockBox[string]
}

var memoryNames = [4]string{"Heap in use", "Heap idle", "Stacks", "Other"}

func (m *memoryBar) card() l.Adder {
	bar := l.T("div", l.Class("membar"), l.Attrs{"aria-hidden": "true"})
	legend := l.T("ul", l.Class("legend"))

	for i, name := range memoryNames {
		m.segments[i] = l.T("span", l.Class("s"+strconv.Itoa(i+1)), l.Style{"flex-grow": "0"})
		m.values[i] = l.NewLockBox("–")

		bar.Add(m.segments[i])
		legend.Add(l.T("li", l.T("i", l.Class("s"+strconv.Itoa(i+1))), name+" ", l.T("b", m.values[i])))
	}

	return card("Memory", bar, legend)
}

func (m *memoryBar) set(p runtimePoint) {
	other := p.sys - min(p.sys, p.heapInuse+p.heapIdle+p.stackInuse)

	for i, size := range [4]uint64{p.heapInuse, p.heapIdle, p.stackInuse, other} {
		m.segments[i].Add(l.Style{"flex-grow": strconv.FormatUint(size, base10)})
		m.values[i].Set(formatBytes(size))
	}
}

const base10 = 10

func overviewTab(v *view) l.Adder {
	heap := newSpark(func(f float64) string { return formatBytes(uint64(f)) })
	goroutines := newSpark(func(f float64) string { return strconv.Itoa(int(f)) })
	pause := newSpark(func(f float64) string { return formatDuration(time.Duration(f)) })
	sessions := newSpark(func(f float64) string { return strconv.Itoa(int(f)) })
	requests := newSpark(func(f float64) string { return fmt.Sprintf("%.1f/s", f) })

	sparks := l.T("div", l.Class("grid"),
		heap.card("Heap allocated"), goroutines.card("Goroutines"), pause.card("Last GC pause"), sessions.card("Sessions"),
	)

	if v.o.config.Traffic != nil {
		sparks.Add(requests.card("HTTP requests"))
	}

	memory := &memoryBar{}

	uptime, total, objects, gcs, gcCPU := l.NewLockBox("–"), l.NewLockBox("–"), l.NewLockBox("–"), l.NewLockBox("–"),
		l.NewLockBox("–")

	runtimeCard := card("Runtime", facts(
		"Watching for", uptime, "Allocated in total", total, "Heap objects", objects, "Garbage collections", gcs,
		"CPU used by GC", gcCPU,
	))

	v.onRefresh(func() {
		points := v.o.sampler.points()
		series := func(value func(p runtimePoint) float64) []float64 {
			out := make([]float64, len(points))
			for i := range points {
				out[i] = value(points[i])
			}

			return out
		}

		heap.set(series(func(p runtimePoint) float64 { return float64(p.heapAlloc) }))
		goroutines.set(series(func(p runtimePoint) float64 { return float64(p.goroutines) }))
		pause.set(series(func(p runtimePoint) float64 { return float64(p.gcPause) }))
		sessions.set(series(func(p runtimePoint) float64 { return float64(p.sessions) }))
		requests.set(series(func(p runtimePoint) float64 { return p.perSecond }))

		latest := points[len(points)-1]
		memory.set(latest)
		uptime.Set(formatAge(time.Since(v.o.sampler.started)))
		total.Set(formatBytes(latest.totalAlloc))
		objects.Set(strconv.FormatUint(latest.heapObjects, base10))
		gcs.Set(strconv.FormatUint(uint64(latest.numGC), base10))
		gcCPU.Set(fmt.Sprintf("%.2f%%", latest.gcCPU*100)) //nolint:mnd // percent
	})

	content := l.T("div", sparks, l.T("div", l.Class("grid wide"), memory.card(), runtimeCard), storesCard(v))

	if v.o.config.Actions {
		content.Add(l.T("p", button("Run garbage collection", func() {
			before := v.o.sampler.sample().heapAlloc

			runtime.GC()

			after := v.o.sampler.sample().heapAlloc

			v.log("ran the garbage collector")
			v.notice.Set("Garbage collected. The heap went from " + formatBytes(before) + " to " + formatBytes(after) + ".")
			v.refresh()
		})))
	}

	return content
}

// storesCard has a row of totals for each store.
func storesCard(v *view) l.Adder {
	rows := &keyedRows[int]{}
	table := rows.table("App", "Sessions", "Waiting for room", "Started", "Ended", "Timed out", "Resumed", "Panics", "Events",
		"Renders")

	v.onRefresh(func() {
		keys := make([]int, len(v.o.stores))
		for i := range keys {
			keys[i] = i
		}

		rows.update(keys, func(int) *row { return newRow(10) }, func(i int, r *row) { //nolint:mnd // columns
			snap := v.o.stores[i].Store.Snapshot()
			number := func(n uint64) string { return strconv.FormatUint(n, base10) }

			r.set(v.o.stores[i].Name, fmt.Sprintf("%d of %d", snap.Count, snap.Limit), strconv.Itoa(snap.Waiting),
				number(snap.Started), number(snap.Ended), number(snap.TimedOut), number(snap.Resumed), number(snap.Panics),
				number(snap.Events), number(snap.Renders))
		})
	})

	if len(v.o.stores) == 0 {
		return card("Sessions", l.T("p", l.Class("muted"), "No session stores were given to the observer."))
	}

	return card("Totals", table)
}
