// A data grid that you can page through, to see how long the browser takes to show each page.
//
//	go run ./demo/datagrid
package main

import (
	"context"
	_ "embed"
	"flag"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivekit"
)

//go:embed measure.js
var measureJS string

const pageCount = 50

const css = `
body { font: 14px system-ui, sans-serif; margin: 24px; }
nav a { margin-right: 16px; } nav a.on { font-weight: bold; }
.bar { margin: 16px 0; display: flex; gap: 8px; align-items: center; }
#results { min-height: 90px; white-space: pre; font: 13px ui-monospace, monospace; background: #f3f3f3; color: #111; padding: 12px; }
table { border-collapse: collapse; margin-top: 16px; }
td, th { border: 1px solid #ccc; padding: 4px 8px; text-align: left; white-space: nowrap; }
`

// How the grid is made decides what changes in the browser for each page.
var modes = []struct{ path, name string }{
	{"/text", "Plain cells"},
	{"/rows", "Clickable rows"},
	{"/cells", "Clickable cells"},
	{"/reuse", "Clickable cells, reused"},
}

func main() {
	addr := flag.String("addr", "localhost:3100", "address to listen on")
	rows := flag.Int("rows", 100, "rows on each page")
	cols := flag.Int("cols", 10, "columns")
	label := flag.String("label", "current code", "shown in the heading")
	compress := flag.Bool("compress", false, "compress pages and messages")
	flag.Parse()

	mux := http.NewServeMux()
	mux.Handle("/", http.RedirectHandler(modes[0].path, http.StatusFound))

	for _, mode := range modes {
		server := l.NewPageServer(func() *l.Page {
			return gridPage(mode.path, *label, *rows, *cols)
		})
		server.Compress = *compress

		mux.Handle(mode.path, server)
	}

	log.Printf("data grid (%s): http://%s", *label, *addr)

	// Only for the headers, as a WebSocket stays open
	server := &http.Server{Addr: *addr, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(server.ListenAndServe())
}

func gridPage(mode, label string, rows, cols int) *l.Page {
	page := l.NewPage()
	page.DOM().Title().Add("HLive data grid - " + label)
	page.DOM().Head().Add(l.T("style", l.HTML(css)), l.T("script", l.HTML(measureJS)))

	current := 0
	position := l.NewLockBox("")
	selected := l.NewLockBox("nothing")

	var body *l.NodeGroup

	// Only for reused cells, these are the values of the cells
	var boxes []*l.LockBox[string]
	if mode == "/reuse" {
		body, boxes = reusedRows(rows, cols, selected)
	}

	show := func(n int) {
		current = (n + pageCount) % pageCount
		position.Set(fmt.Sprintf("Page %d of %d", current+1, pageCount))

		if mode != "/reuse" {
			body = gridRows(mode, current, rows, cols, selected)

			return
		}

		for i, box := range boxes {
			box.Set(cellValue(current*rows+i/cols, i%cols))
		}
	}
	show(0)

	head := l.T("tr")
	for c := range cols {
		head.Add(l.T("th", columnName(c)))
	}

	nav := l.T("nav")
	for _, m := range modes {
		nav.Add(l.T("a", l.Attrs{"href": m.path}, l.ClassBool{"on": m.path == mode}, m.name))
	}

	page.DOM().Body().Add(
		l.T("h1", "Data grid: "+label),
		nav,
		l.T("div", l.Class("bar"),
			l.C("button", l.Attrs{"id": "prev"}, "Previous", l.On("click", func(context.Context, l.Event) { show(current - 1) })),
			l.C("button", l.Attrs{"id": "next"}, "Next", l.On("click", func(context.Context, l.Event) { show(current + 1) })),
			// Not a component, measure.js handles it
			l.T("button", l.Attrs{"id": "auto"}, "Time 20 pages"),
			l.T("span", l.Attrs{"id": "position"}, position),
			l.T("span", "Clicked: ", selected),
		),
		// Filled in by measure.js. The server never changes it, so it's left alone.
		l.T("div", l.Attrs{"id": "results"}),
		l.T("table", l.T("thead", head), hlivekit.CGN("tbody", func() *l.NodeGroup { return body })),
	)

	return page
}

func gridRows(mode string, page, rows, cols int, selected *l.LockBox[string]) *l.NodeGroup {
	group := l.G()

	for r := range rows {
		record := page*rows + r

		cells := l.G()

		for c := range cols {
			value := cellValue(record, c)
			if mode == "/cells" {
				cells.Add(l.C("td", value, l.On("click", func(context.Context, l.Event) { selected.Set(value) })))
			} else {
				cells.Add(l.T("td", value))
			}
		}

		if mode == "/rows" {
			group.Add(l.C("tr", cells, l.On("click", func(context.Context, l.Event) {
				selected.Set("record " + strconv.Itoa(record+1))
			})))
		} else {
			group.Add(l.T("tr", cells))
		}
	}

	return group
}

// reusedRows makes the cells once. They keep their IDs and event bindings, so only the text changes for each page.
func reusedRows(rows, cols int, selected *l.LockBox[string]) (*l.NodeGroup, []*l.LockBox[string]) {
	group := l.G()
	boxes := make([]*l.LockBox[string], 0, rows*cols)

	for range rows {
		row := l.T("tr")

		for range cols {
			box := l.NewLockBox("")
			boxes = append(boxes, box)
			row.Add(l.C("td", box, l.On("click", func(context.Context, l.Event) { selected.Set(box.Get()) })))
		}

		group.Add(row)
	}

	return group, boxes
}

var columns = []string{"ID", "Name", "Email", "Company", "City", "Plan", "Status", "Orders", "Balance", "Joined"}

func columnName(c int) string {
	if c < len(columns) {
		return columns[c]
	}

	return "Field " + strconv.Itoa(c+1)
}

func pick(n int, from ...string) string { return from[n%len(from)] }

// cellValue is always the same for a record. As with real data, some columns often have the same value on the next page.
func cellValue(record, c int) string {
	// Mixes up the values, so that they don't line up with the pages
	mix := (record*7919 + c*104729) % 10007

	switch c {
	case 0:
		return strconv.Itoa(record + 1)
	case 1:
		return pick(mix, "Ada", "Grace", "Alan", "Edsger", "Barbara", "Ken", "Rob") + " " + strconv.Itoa(mix)
	case 2:
		return "user" + strconv.Itoa(record+1) + "@example.com"
	case 3:
		return pick(mix, "Acme", "Globex", "Initech", "Umbrella", "Hooli")
	case 4:
		return pick(mix, "Atlanta", "London", "Tokyo", "Berlin", "Lagos", "Lima")
	case 5:
		return pick(mix, "Free", "Team", "Enterprise")
	case 6:
		return pick(mix, "Active", "Invited", "Suspended")
	case 7:
		return strconv.Itoa(mix % 500)
	case 8:
		return fmt.Sprintf("$%d.%02d", mix, mix%100)
	case 9:
		return fmt.Sprintf("20%02d-%02d-%02d", 10+mix%16, 1+mix%12, 1+mix%28)
	default:
		return strconv.Itoa(mix)
	}
}
