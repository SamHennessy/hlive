package hliveobserver

import (
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	l "github.com/SamHennessy/hlive"
)

const (
	maxLogRows     = 200
	maxRequestRows = 50
)

func logsTab(v *view) l.Adder {
	content := l.T("div")
	query := ""
	level := slog.LevelDebug

	controls := l.T("div", l.Class("filters"), search("Search logs and requests", func(value string) {
		query = value
		v.refresh()
	}))
	content.Add(controls)

	if logs := v.o.config.Logs; logs != nil {
		controls.Add(choose("Level", [][2]string{
			{"DEBUG", "All levels"}, {"INFO", "Info and above"}, {"WARN", "Warnings and errors"}, {"ERROR", "Errors"},
		}, func(value string) {
			if err := level.UnmarshalText([]byte(value)); err != nil {
				return
			}

			v.refresh()
		}))

		content.Add(logsCard(v, logs, &level, &query))
	} else {
		content.Add(card("Logs", l.T("p", l.Class("muted"), "No log buffer was given to the observer.")))
	}

	if traffic := v.o.config.Traffic; traffic != nil {
		content.Add(trafficCards(v, traffic, &query))
	} else {
		content.Add(card("Traffic", l.T("p", l.Class("muted"), "No traffic tracker was given to the observer.")))
	}

	return content
}

func logsCard(v *view, logs *LogBuffer, level *slog.Level, query *string) l.Adder {
	rows := &keyedRows[uint64]{}
	summary := l.NewLockBox("–")
	table := rows.table("Time", "Level", "Message", "Attributes")

	v.onRefresh(func() {
		entries := logs.Entries(*level, *query, maxLogRows)
		summary.Set(fmt.Sprintf("Showing %d of %d records", len(entries), logs.Total()))

		keys := make([]uint64, len(entries))
		for i := range entries {
			keys[i] = entries[i].Seq
		}

		byKey := make(map[uint64]LogEntry, len(entries))
		for _, entry := range entries {
			byKey[entry.Seq] = entry
		}

		// An entry never changes, so it's only filled in when it's new
		rows.update(keys, func(seq uint64) *row {
			entry := byKey[seq]
			r := newRow(4) //nolint:mnd // columns
			r.set(entry.Time.Format("15:04:05.000"), entry.Level.String(), entry.Message, entry.Attrs)
			r.tr.Add(l.ClassBool{
				"warn":  entry.Level >= slog.LevelWarn && entry.Level < slog.LevelError,
				"error": entry.Level >= slog.LevelError,
			})

			return r
		}, nil)
	})

	content := l.T("div", l.Class("logs"), l.T("p", l.Class("muted"), summary), table)

	if v.o.config.Actions {
		content.Add(l.T("p", button("Clear logs", func() {
			logs.Clear()
			// The numbering starts again
			rows.rows = nil
			v.log("cleared the logs")
			v.refresh()
		})))
	}

	return card("Logs", content)
}

func trafficCards(v *view, traffic *Traffic, query *string) l.Adder {
	routes := &keyedRows[string]{}
	requests := &keyedRows[uint64]{}
	summary := l.NewLockBox("–")

	routeTable := routes.table("Route", "Requests", "2xx", "3xx", "4xx", "5xx", "Average", "95th percentile")
	requestTable := requests.table("Time", "Method", "Path", "Status", "Duration", "Size")

	v.onRefresh(func() {
		snap := traffic.Snapshot()
		lower := strings.ToLower(strings.TrimSpace(*query))
		number := func(n uint64) string { return strconv.FormatUint(n, base10) }

		summary.Set(fmt.Sprintf("%d requests, %d errors, %.1f a second", snap.Total, snap.Errors, snap.PerSecond))

		var names []string

		byName := map[string]Route{}

		for _, route := range snap.Routes {
			if contains(lower, route.Route) {
				names = append(names, route.Route)
				byName[route.Route] = route
			}
		}

		routes.update(names, func(string) *row { return newRow(8) }, func(i int, r *row) { //nolint:mnd // columns
			route := byName[names[i]]
			r.set(route.Route, number(route.Count), number(route.Status2xx), number(route.Status3xx),
				number(route.Status4xx), number(route.Status5xx), formatDuration(route.Average), formatDuration(route.P95))
		})

		var keys []uint64

		byKey := map[uint64]Request{}

		for _, request := range snap.Recent {
			if len(keys) < maxRequestRows && contains(lower, request.Method, request.Path, strconv.Itoa(request.Status)) {
				keys = append(keys, request.Seq)
				byKey[request.Seq] = request
			}
		}

		requests.update(keys, func(seq uint64) *row {
			request := byKey[seq]
			r := newRow(6) //nolint:mnd // columns
			r.set(request.Time.Format(time.TimeOnly), request.Method, request.Path, strconv.Itoa(request.Status),
				formatDuration(request.Duration), formatBytes(uint64(max(request.Bytes, 0))))

			return r
		}, nil)
	})

	recent := l.T("div", requestTable)

	if v.o.config.Actions {
		recent.Add(l.T("p", button("Clear traffic", func() {
			traffic.Clear()
			requests.rows = nil
			v.log("cleared the traffic")
			v.refresh()
		})))
	}

	return l.T("div", card("Routes", l.T("p", l.Class("muted"), summary), routeTable), card("Recent requests", recent))
}
