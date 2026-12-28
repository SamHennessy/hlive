package page

import l "github.com/SamHennessy/hlive"

func HLiveKitComponentList() *l.Page {
	return hkPage("Component List", "Component List", "/hlivekit/component-list",
		hkPageHeader("Component List", "Manage a dynamic collection of components, like the rows of a table."),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "overview"},
			l.T("h2", "Overview"),
			l.T("p",
				l.T("code", l.Class("inline-code"), "hlivekit.ComponentList"), " holds a growing and shrinking set of child components — "+
					"search results, table rows, chat messages, anything added and removed at runtime. It keeps track of them for you, and "+
					"tells them when they're removed. Every "+
					"item you add is required to be an ", l.T("code", l.Class("inline-code"), "l.Teardowner"), " (what you get back from ",
				l.T("code", l.Class("inline-code"), "l.CM"), "), and the list calls ", l.T("code", l.Class("inline-code"), "Teardown"),
				" on an item the moment it's removed. ", l.T("a", l.Attrs{"href": "/hlivekit/pubsub"}, "PubSub"), " needs this to know that an "+
					"item won't be used again, so that it can unsubscribe it.",
			),
			l.T("p",
				"Items are matched by their component ID, so adding or removing one doesn't change any of the others in the browser. See ",
				l.T("a", l.Attrs{"href": "/concepts#lists"}, "Lists"), " for how this works. If the rows are only a view of some data, like a "+
					"page of search results, it can be faster to ",
				l.T("a", l.Attrs{"href": "/concepts#reuse-components"}, "reuse the same components"), " and change what's in them.",
			),
			l.T("p",
				"You don't need a list for ", inlineCode("Unmount"), " to be called, or for event bindings to be cleaned up. The page does that "+
					"for ", l.T("a", l.Attrs{"href": "/concepts#unmount"}, "any component that leaves it"), ". If your items don't use PubSub, or "+
					"a teardown function of their own, there's a lighter-weight ",
				l.T("code", l.Class("inline-code"), "hlivekit.ComponentListSimple"), ", which doesn't call ", inlineCode("Teardown"), ".",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "api"},
			l.T("h2", "API"),
			l.T("ul",
				l.T("li", l.T("code", l.Class("inline-code"), "hlivekit.NewComponentList(name string, elements ...any) *ComponentList"), " — create a list. (Shortcut: ", l.T("code", l.Class("inline-code"), "hlivekit.List"), ".)"),
				l.T("li", l.T("code", l.Class("inline-code"), "(*ComponentList).AddItem(items ...l.Teardowner)"), " — add one or more items to the list."),
				l.T("li", l.T("code", l.Class("inline-code"), "(*ComponentList).RemoveItems(items ...l.Teardowner)"), " — remove specific items and call ", l.T("code", l.Class("inline-code"), "Teardown"), " on each."),
				l.T("li", l.T("code", l.Class("inline-code"), "(*ComponentList).RemoveAllItems()"), " — clear the list, tearing down every item."),
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "use-case"},
			l.T("h2", "Use case"),
			l.T("p",
				"A to-do list where each task is its own component with its own edit/delete buttons and event bindings. Tasks come and go as "+
					"the user adds and deletes them, so each one needs to be an ", l.T("code", l.Class("inline-code"), "l.CM"), " component ("+
					"a ", l.T("code", l.Class("inline-code"), "Teardowner"), "), and ", l.T("code", l.Class("inline-code"), "ComponentList"),
				" makes sure that deleting a task also calls its ", inlineCode("Teardown"), ".",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "code-sample"},
			l.T("h2", "Code sample"),
			l.T("p", "Adapted from the ", l.T("a", l.Attrs{"href": "/examples/to-do-list"}, "To Do List example"), ":"),
			highlightBlock("go", `taskList := hlivekit.NewComponentList("div")

func addTask(label string) {
	// A ComponentMountable satisfies Teardowner, so it can be added to the list.
	task := l.NewComponentMountable("div")

	task.Add(
		Span(label), " ",
		Button("Delete", l.On("click", func(_ context.Context, _ l.Event) {
			// Removes the item and calls its Teardown. After the next
			// render, the page drops its event bindings.
			taskList.RemoveItems(task)
		})),
	)

	taskList.AddItem(task)
}`),
		),
	)
}
