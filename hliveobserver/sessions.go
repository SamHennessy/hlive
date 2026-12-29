package hliveobserver

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	l "github.com/SamHennessy/hlive"
)

const (
	maxSessionRows = 100
	// A session that's been busy for this long is marked
	stuckAfter = time.Second
	// As is one with this fraction of its queue waiting
	backedUp = 4
)

// sessionItem is a session, and which store it's from.
type sessionItem struct {
	l.SessionSnapshot

	store int
	self  bool
	limit int
}

func (s sessionItem) busy(now time.Time) time.Duration {
	if s.BusySince.IsZero() {
		return 0
	}

	return max(now.Sub(s.BusySince), 0)
}

// sessionColumns are what can be sorted by. The store's name, and the button, are added around them.
var sessionColumns = []struct {
	name    string
	compare func(a, b sessionItem) int
	value   func(s sessionItem, now time.Time) string
}{
	{
		"Session",
		func(a, b sessionItem) int { return cmp.Compare(a.Number, b.Number) },
		func(s sessionItem, _ time.Time) string {
			name := fmt.Sprintf("#%d %s", s.Number, s.LogID)
			if s.self {
				name += " (this one)"
			}

			return name
		},
	},
	{
		"Path",
		func(a, b sessionItem) int { return strings.Compare(a.Path, b.Path) },
		func(s sessionItem, _ time.Time) string { return s.Path },
	},
	{
		"State",
		func(a, b sessionItem) int { return cmp.Compare(a.State, b.State) },
		func(s sessionItem, _ time.Time) string { return s.State.String() },
	},
	{
		"Age",
		func(a, b sessionItem) int { return b.ConnectedAt.Compare(a.ConnectedAt) },
		func(s sessionItem, now time.Time) string { return since(now, s.ConnectedAt) },
	},
	{
		"Idle",
		func(a, b sessionItem) int { return b.LastActive.Compare(a.LastActive) },
		func(s sessionItem, now time.Time) string { return since(now, s.LastActive) },
	},
	{
		"Waiting",
		func(a, b sessionItem) int { return cmp.Compare(a.Waiting, b.Waiting) },
		func(s sessionItem, _ time.Time) string { return fmt.Sprintf("%d of %d", s.Waiting, s.limit) },
	},
	{
		"Running",
		func(a, b sessionItem) int { return b.BusySince.Compare(a.BusySince) },
		func(s sessionItem, now time.Time) string {
			if s.BusySince.IsZero() {
				return ""
			}

			return strings.TrimSpace(shortFunction(s.Handler) + " " + formatDuration(s.busy(now)))
		},
	},
	{
		"Events",
		func(a, b sessionItem) int { return cmp.Compare(a.Events, b.Events) },
		func(s sessionItem, _ time.Time) string { return strconv.FormatUint(s.Events, base10) },
	},
	{
		"Renders",
		func(a, b sessionItem) int { return cmp.Compare(a.Renders, b.Renders) },
		func(s sessionItem, _ time.Time) string { return strconv.FormatUint(s.Renders, base10) },
	},
	{
		"Last event",
		func(a, b sessionItem) int { return cmp.Compare(a.LastEvent, b.LastEvent) },
		func(s sessionItem, _ time.Time) string { return formatDuration(s.LastEvent) },
	},
	{
		"Last render",
		func(a, b sessionItem) int { return cmp.Compare(a.LastRender, b.LastRender) },
		func(s sessionItem, _ time.Time) string { return formatDuration(s.LastRender) },
	},
	{
		"Components",
		func(a, b sessionItem) int { return cmp.Compare(a.Components, b.Components) },
		func(s sessionItem, _ time.Time) string { return strconv.Itoa(s.Components) },
	},
	{
		"Sent",
		func(a, b sessionItem) int { return cmp.Compare(a.BytesSent, b.BytesSent) },
		func(s sessionItem, _ time.Time) string { return formatBytes(s.BytesSent) },
	},
	{
		"Received",
		func(a, b sessionItem) int { return cmp.Compare(a.BytesReceived, b.BytesReceived) },
		func(s sessionItem, _ time.Time) string { return formatBytes(s.BytesReceived) },
	},
	{
		"Outbox",
		func(a, b sessionItem) int { return cmp.Compare(a.OutboxBytes, b.OutboxBytes) },
		func(s sessionItem, _ time.Time) string { return formatBytes(uint64(max(s.OutboxBytes, 0))) },
	},
}

func since(now, then time.Time) string {
	if then.IsZero() {
		return ""
	}

	return formatAge(now.Sub(then))
}

// shortFunction takes the package's path off a function's name.
func shortFunction(name string) string {
	return name[strings.LastIndexByte(name, '/')+1:]
}

type sessionsView struct {
	*view

	rows    keyedRows[uint64]
	summary *l.LockBox[string]
	headers []*l.LockBox[string]
	query   string
	// Empty for all of them
	store string
	// The column being sorted by
	sort       int
	descending bool
	// The session whose end button has been clicked once, waiting to be confirmed
	armed uint64
}

func sessionsTab(v *view) l.Adder {
	sv := &sessionsView{view: v, summary: l.NewLockBox("–")}
	sv.rows.compact = true

	headings := []any{}
	controls := l.T("div", l.Class("filters"), search("Search sessions", func(value string) {
		sv.query = value
		sv.update()
	}))

	if len(v.o.stores) > 1 {
		headings = append(headings, "App")

		options := make([][2]string, 0, len(v.o.stores)+1)
		options = append(options, [2]string{"", "All apps"})
		for _, store := range v.o.stores {
			options = append(options, [2]string{store.Name, store.Name})
		}

		controls.Add(choose("App", options, func(value string) {
			sv.store = value
			sv.update()
		}))
	}

	for i, column := range sessionColumns {
		label := l.NewLockBox(column.name)
		sv.headers = append(sv.headers, label)
		headings = append(headings, button(label, func() { sv.sortBy(i) }, l.Class("sort")))
	}

	if v.o.config.Actions {
		headings = append(headings, "")
	}

	sv.showSort()
	v.onRefresh(sv.update)

	content := l.T("div", controls, l.T("p", l.Class("muted"), sv.summary), sv.rows.table(headings...))

	if v.o.config.Actions {
		content.Add(l.T("p", l.Class("muted"), "Ending a session makes its browser load the page again. "+
			"A handler that's running isn't stopped."))
	}

	return content
}

// sortBy is what clicking a heading does.
func (sv *sessionsView) sortBy(column int) {
	if column == sv.sort {
		sv.descending = !sv.descending
	} else {
		// Show the largest, or latest, first. Except for the number.
		sv.descending = column != 0
		sv.sort = column
	}

	sv.showSort()
	sv.update()
}

// showSort marks the heading of the column that's being sorted by.
func (sv *sessionsView) showSort() {
	for i, label := range sv.headers {
		name := sessionColumns[i].name

		switch {
		case i != sv.sort:
		case sv.descending:
			name += " ▼"
		default:
			name += " ▲"
		}

		label.Set(name)
	}
}

// items are the sessions that match the search, in order, and how many there are altogether.
func (sv *sessionsView) items() ([]sessionItem, int) {
	var (
		items []sessionItem
		total int
	)

	own := sv.page.GetSessionID()
	query := strings.ToLower(strings.TrimSpace(sv.query))

	for i, store := range sv.o.stores {
		snap := store.Store.Snapshot()
		total += len(snap.Sessions)

		if sv.store != "" && sv.store != store.Name {
			continue
		}

		for _, sess := range snap.Sessions {
			if !contains(query, sess.LogID, sess.Path, "#"+strconv.FormatUint(sess.Number, base10), sess.State.String(), sess.Handler) {
				continue
			}

			items = append(items, sessionItem{
				store:           i,
				self:            store.Store == sv.o.own && sess.LogID != "" && strings.HasPrefix(own, sess.LogID),
				limit:           snap.InboxLimit,
				SessionSnapshot: sess,
			})
		}
	}

	compare := sessionColumns[sv.sort].compare

	slices.SortStableFunc(items, func(a, b sessionItem) int {
		if sv.descending {
			return compare(b, a)
		}

		return compare(a, b)
	})

	return items, total
}

func (sv *sessionsView) update() {
	items, total := sv.items()
	shown := items[:min(len(items), maxSessionRows)]

	sv.summary.Set(fmt.Sprintf("Showing %d of %d sessions", len(shown), total))

	keys := make([]uint64, len(shown))
	for i := range shown {
		keys[i] = shown[i].Number
	}

	now := time.Now()

	sv.rows.update(keys, func(number uint64) *row {
		return sv.newRow(shown[slices.Index(keys, number)])
	}, func(i int, r *row) {
		item := shown[i]

		var values []string
		if len(sv.o.stores) > 1 {
			values = append(values, sv.o.stores[item.store].Name)
		}

		for _, column := range sessionColumns {
			values = append(values, column.value(item, now))
		}

		r.set(values...)
		r.tr.Add(l.ClassBool{
			"warn": item.busy(now) > stuckAfter || item.Waiting > item.limit/backedUp,
			"away": item.State == l.SessionDisconnected,
		})
	})
}

func (sv *sessionsView) newRow(item sessionItem) *row {
	size := len(sessionColumns)
	if len(sv.o.stores) > 1 {
		size++
	}

	if !sv.o.config.Actions {
		return newRow(size)
	}

	if item.self {
		return newRow(size, l.T("td"))
	}

	label := l.NewLockBox("End")
	end := l.C("button", attrs("type", "button", "class", "danger"), label)

	end.Add(l.On("click", func(context.Context, l.Event) {
		sv.end(item.store, item.Number, label)
	}))

	return newRow(size, l.T("td", end))
}

// end ends a session on the second click.
func (sv *sessionsView) end(store int, number uint64, label *l.LockBox[string]) {
	if !sv.o.config.Actions {
		return
	}

	if sv.armed != number {
		sv.armed = number
		label.Set("Confirm end")
		sv.notice.Set(fmt.Sprintf("Click again to end session #%d. Its browser will load the page again.", number))

		return
	}

	sv.armed = 0

	if sv.o.stores[store].Store.End(number) {
		sv.log("ended a session", "app", sv.o.stores[store].Name, "number", number)
		sv.notice.Set(fmt.Sprintf("Ended session #%d.", number))
	} else {
		sv.notice.Set(fmt.Sprintf("Session #%d has already ended.", number))
	}

	sv.update()
}
