package tool

import (
	"context"

	l "github.com/SamHennessy/hlive"
	docpage "github.com/SamHennessy/hlive/hlivedocs/page"
	"github.com/SamHennessy/hlive/hlivedocs/src/htmltohlive"
)

func HTMLtoHLive() *l.Page {
	page := l.NewPage()
	page.DOM().Title().Add("HLive - Documentation")
	page.DOM().Head().Add(l.T("link", l.Attrs{"rel": "stylesheet", "href": "/assets/main.css"}))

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

	page.DOM().Body().Add(
		l.T("div", l.Class("container tool-page"),
			docpage.Header(),

			docpage.Sidebar("/htmltohlive"),

			l.T("main", l.Class("main"),
				l.T("div", l.Class("content"),

					l.T("section", l.Attrs{
						"class": "section",
						"id":    "quickstart",
					},
						l.T("h2",
							"HTML to HLive",
						),
						l.T("p",
							"Enter or paste your HTML into the input and see the equivalent HLive code below.:",
						),
						l.T("div", l.Attrs{"class": "tool-panels"},
							l.T("div", l.Attrs{"class": "input-section"},
								l.T("h3",
									"HTML",
								),
								input,
							),
							l.T("div", l.Attrs{"class": "example-section"},
								l.T("h3",
									"HLive Page",
								),
								l.T("div", l.Attrs{"class": "code-block go-code"},
									l.T("code", output),
								),
							),
						),
						l.T("p",
							"That's it! You're now ready to start building with HLive. Check out the guides section for more detailed examples and use cases.",
						),
					), // quickstart
				),
			),
		),
	)

	return page
}
