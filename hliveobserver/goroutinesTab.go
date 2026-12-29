package hliveobserver

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	l "github.com/SamHennessy/hlive"
)

const maxGoroutineRows = 100

func goroutinesTab(v *view) l.Adder {
	var (
		rows            = &keyedRows[string]{}
		query, category string
		groups          []goroutineGroup
		summary         = l.NewLockBox("–")
		title           = l.NewLockBox("")
		stack           = l.NewLockBox("")
	)

	drawer := l.T("aside", l.Class("drawer"), attrs("aria-label", "Stack trace", "hidden", ""))
	drawer.Add(
		l.T("div", l.Class("drawer-head"),
			l.T("h2", title),
			l.T("button", attrs("type", "button", "data-copy", "stack"), "Copy"),
			button("Close", func() { drawer.Add(l.Attrs{"hidden": ""}) }, l.Attrs{"id": "drawer-close"}),
		),
		l.T("pre", l.Attrs{"id": "stack"}, stack),
	)

	show := func() {
		var (
			matched []goroutineGroup
			total   int
		)

		lower := strings.ToLower(strings.TrimSpace(query))

		for _, group := range groups {
			total += group.count

			if (category == "" || group.category == category) && contains(lower, group.function, group.location, group.stack) {
				matched = append(matched, group)
			}
		}

		shown := matched[:min(len(matched), maxGoroutineRows)]
		summary.Set(fmt.Sprintf("%d goroutines in %d groups, showing %d", total, len(groups), len(shown)))

		keys := make([]string, len(shown))
		for i := range shown {
			keys[i] = shown[i].id
		}

		rows.update(keys, func(id string) *row {
			return newRow(4, l.T("td", button("Stack", func() { //nolint:mnd // columns
				i := slices.IndexFunc(groups, func(g goroutineGroup) bool { return g.id == id })
				if i < 0 {
					return
				}

				title.Set(fmt.Sprintf("%d × %s", groups[i].count, shortFunction(groups[i].function)))
				stack.Set(groups[i].stack)
				drawer.RemoveAttributes("hidden")
			})))
		}, func(i int, r *row) {
			r.set(strconv.Itoa(shown[i].count), shortFunction(shown[i].function), shown[i].location, shown[i].category)
		})
	}

	controls := l.T("div", l.Class("filters"),
		search("Search stacks", func(value string) {
			query = value
			show()
		}),
		choose("Category", [][2]string{
			{"", "All categories"},
			{categoryHLive, categoryHLive},
			{categoryHTTP, categoryHTTP},
			{categoryRuntime, categoryRuntime},
			{categoryOther, categoryOther},
		}, func(value string) {
			category = value
			show()
		}),
	)

	table := rows.table("Count", "Function", "Location", "Category", "")

	v.onRefresh(func() {
		groups, _ = collectGoroutines()
		show()
	})

	return l.T("div", controls, l.T("p", l.Class("muted"), summary), table, drawer)
}
