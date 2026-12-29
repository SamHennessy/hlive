package hliveobserver

import (
	"strconv"

	l "github.com/SamHennessy/hlive"
)

// systemTab doesn't change while the program is running, so it's all in the first render.
func systemTab(v *view) l.Adder {
	build := v.o.build

	pairs := func(title string, list [][2]string) l.Adder {
		body := l.T("tbody")
		for _, pair := range list {
			body.Add(l.T("tr", l.T("td", pair[0]), l.T("td", pair[1])))
		}

		return card(title, l.T("div", l.Class("scroll"), l.T("table", body)))
	}

	return l.T("div",
		card("Program", facts(
			"Go", build.goVersion, "Module", build.module, "Version", build.version, "Platform", build.platform,
			"CPUs", strconv.Itoa(build.cpus), "GOMAXPROCS", strconv.Itoa(build.maxProcs),
		)),
		pairs("Build settings", build.settings),
		pairs("Dependencies", build.deps),
	)
}
