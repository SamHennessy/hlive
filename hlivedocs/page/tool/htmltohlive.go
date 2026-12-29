package tool

import (
	"context"

	l "github.com/SamHennessy/hlive"
	docpage "github.com/SamHennessy/hlive/hlivedocs/page"
	"github.com/SamHennessy/hlive/hlivedocs/src/htmltohlive"
)

func HTMLtoHLive() *l.Page {
	page := l.NewPage()

	output := l.NewLockBox("")

	input := l.C("textarea", l.Class("code-input"), l.Attrs{"placeholder": "Enter your HTML code here..."},
		l.On("input", func(_ context.Context, e l.Event) {
			out, err := htmltohlive.Run(e.Value)
			if err != nil {
				output.Set(err.Error())
			} else {
				output.Set(out)
			}
		}),
	)

	docpage.DocPage(page, "HLive - HTML to HLive", "HTML to HLive", "/htmltohlive",
		"Paste in some HTML, and get the HLive code that makes it.",
		l.T("section", l.Class("content-section"),
			l.T("div", l.Class("tool-panels"),
				l.T("div",
					l.T("h3", "HTML"),
					input,
				),
				l.T("div",
					l.T("h3", "HLive Page"),
					l.T("div", l.Class("code-block go-code"),
						l.T("code", output),
					),
				),
			),
		),
	)

	return page
}
