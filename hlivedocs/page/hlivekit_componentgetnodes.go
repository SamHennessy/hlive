package page

import l "github.com/SamHennessy/hlive"

func HLiveKitComponentGetNodes() *l.Page {
	return hkPage("Component Get Nodes", "Component Get Nodes", "/hlivekit/component-get-nodes",
		hkPageHeader("Component Get Nodes", "Swap in a custom GetNodes function when a component's children can't be fixed at construction time."),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "overview"},
			l.T("h2", "Overview"),
			l.T("p",
				"Normally a component's children are whatever you ", l.T("code", l.Class("inline-code"), "Add"), " to it. ",
				l.T("code", l.Class("inline-code"), "hlivekit.ComponentGetNodes"), " wraps an ", l.T("code", l.Class("inline-code"), "l.ComponentMountable"),
				" and instead calls a function you supply every time HLive needs that component's children. This is for the rare case where "+
					"the child tree has to be computed fresh from something outside the component's own state.",
			),
			l.T("div", l.Class("note-box"),
				l.T("p",
					l.T("strong", "Careful: "), "the ", l.T("a", l.Attrs{"href": "/concepts#tag-children"}, "Tag Children"),
					" rule still applies — this function is called many times, not just when it's time to render, and must be deterministic.",
				),
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "api"},
			l.T("h2", "API"),
			l.T("ul",
				l.T("li", l.T("code", l.Class("inline-code"), "hlivekit.NewComponentGetNodes(name string, getNodesFunc func() *l.NodeGroup, elements ...any) *ComponentGetNodes"), " — create the component. (Shortcut: ", l.T("code", l.Class("inline-code"), "hlivekit.CGN"), ".)"),
				l.T("li", l.T("code", l.Class("inline-code"), "(*ComponentGetNodes).GetNodes() *l.NodeGroup"), " — calls ", l.T("code", l.Class("inline-code"), "getNodesFunc"), " and returns its result."),
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "use-case"},
			l.T("h2", "Use case"),
			l.T("p",
				"A component that mirrors an external, shared data structure (say, a cache keyed by a request-scoped ID) where the source of "+
					"truth lives outside the component and can change between renders. Recomputing the node tree from that source each time "+
					"is simpler than keeping the component's own children in sync with it by hand.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "code-sample"},
			l.T("h2", "Code sample"),
			highlightBlock("go", `results := hlivekit.NewComponentGetNodes("search-results", func() *l.NodeGroup {
	items := searchIndex.Query(currentQuery.Get())

	nodes := make([]any, 0, len(items))
	for _, item := range items {
		nodes = append(nodes, l.NewTag("li", item.Title))
	}

	return l.Group(l.NewTag("ul", nodes...))
})`),
		),
	)
}
