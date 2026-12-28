package page

import l "github.com/SamHennessy/hlive"

// conceptEventsInBrowser is the part of Concepts on how the browser handles events before they're sent.
func conceptEventsInBrowser() *l.NodeGroup {
	return l.G(
		l.T("h3", l.Attrs{"id": "event-bubbling"}, "Event Bubbling"),
		l.T("p",
			"In a browser, a click on a button is also a click on everything that the button is inside of. This is called bubbling, and HLive "+
				"doesn't change it. If two of those have a click binding, both handlers are called, starting with the innermost one. They're "+
				"two separate events, each with its own render.",
		),
		l.T("p",
			"It's useful too: a binding on a list will be called for a click on anything in it. Not all events bubble, ",
			inlineCode("focus"), ", ", inlineCode("blur"), ", and ", inlineCode("mouseenter"), " don't.",
		),

		l.T("h3", l.Attrs{"id": "stop-propagation"}, "Stop Propagation"),
		l.T("p",
			"Add ", inlineCode("l.StopPropagation()"), " to stop an event from bubbling any further. For example, a delete button in a row that can "+
				"also be clicked:",
		),
		highlightBlock("go", `l.C("tr", l.On("click", openRow),
	l.T("td", name),
	l.T("td", l.C("button", "Delete", l.StopPropagation(), l.On("click", deleteRow))),
)`),

		l.T("h3", l.Attrs{"id": "prevent-default"}, "Prevent Default"),
		l.T("p",
			"Browsers do things by themselves after an event, like following a link or submitting a form. Add ", inlineCode("l.PreventDefault()"),
			" to stop that:",
		),
		highlightBlock("go", `l.C("form", l.PreventDefault(), l.On("submit", save),
	// ...
)`),
		l.T("p", "For both of these:"),
		l.T("ul",
			l.T("li",
				"It must be on the component that has the event binding. On its own it does nothing, as it's done when HLive handles the event.",
			),
			l.T("li",
				"It's for all of the bindings on that component. If you prevent the default on an input with a ", inlineCode("keydown"),
				" binding, the user can't type in it.",
			),
			l.T("li", "It does nothing until the browser has connected. If someone submits a form before then, the browser submits it as normal."),
			l.T("li",
				"To turn it off again, use ", inlineCode("l.PreventDefaultRemove(form)"), " or ", inlineCode("l.StopPropagationRemove(btn)"), ".",
			),
		),
	)
}

// conceptInitialSync is the Concepts section on fields that have a value before the browser connects.
func conceptInitialSync() *l.Tag {
	return l.T("section", l.Class("content-section"), l.Attrs{"id": "initial-sync"},
		l.T("h2", "Initial Sync"),
		l.T("p",
			"A field can have a value that the server doesn't know about, before the browser has connected. The user may have started typing, or "+
				"the browser may have kept what was there before the page was reloaded, as Firefox does.",
		),
		l.T("p",
			"Once it's connected, the browser sends those values to your event handlers, as if the user had just entered them. It's only done for a "+
				"field with a binding for ", inlineCode("input"), ", ", inlineCode("change"), ", ", inlineCode("keyup"), ", ", inlineCode("keydown"),
			", or ", inlineCode("keypress"), ". Without one of those, the server won't know what's in the field.",
		),
		l.T("p",
			"Use ", inlineCode("IsInitial"), " if your handler needs to know. You should keep the value, but it's not a good time to do something "+
				"that the user would notice:",
		),
		highlightBlock("go", `Input(Type("text"), l.On("input", func(ctx context.Context, e l.Event) {
	search.Set(e.Value)

	if !e.IsInitial {
		showSuggestions(ctx)
	}
}))`),
		l.T("p",
			"It doesn't always mean that there was a change. A ", inlineCode("select"), ", a range with no value set, and a ", inlineCode("textarea"), " that has text are "+
				"always sent. There's an ", l.T("a", l.Attrs{"href": "/examples/initial-sync"}, "Initial Sync example"), " with every type of field.",
		),
	)
}

// conceptMountOrder is the part of Lifecycle on changing the page while it's being rendered.
func conceptMountOrder() *l.NodeGroup {
	return l.G(
		l.T("h3", l.Attrs{"id": "mount-order"}, "Changing Other Parts of the Page"),
		l.T("p",
			inlineCode("Mount"), " is called in the middle of a render, when HLive gets to that component. It hasn't looked at the component's "+
				"content yet, so you can change that and it will be shown. The same is true for anything after it on the page.",
		),
		l.T("p",
			"HLive has already finished with anything before it on the page. If you change that, it won't be shown until the next render, which "+
				"could be when the user next does something. Ask for another render to show it straight away:",
		),
		highlightBlock("go", `total := l.Box("")

table := l.CM("table", rows)
table.SetMount(func(ctx context.Context) {
	orders := fetchOrders(ctx)
	addRows(rows, orders)

	// This is above the table, so we've missed it
	total.Set(fmt.Sprintf("%d orders", len(orders)))
	l.Render(ctx)
})

page.DOM().Body().Add(l.T("h1", total), table)`),
		l.T("p", "It's safe to call ", inlineCode("Render"), " here. It's done after the current one has finished, and doesn't call ", inlineCode("Mount"), " again."),
	)
}

// conceptPageHooks is the part of Lifecycle on hooks for the whole page.
func conceptPageHooks() *l.NodeGroup {
	return l.G(
		l.T("h3", l.Attrs{"id": "page-hooks"}, "Page Hooks"),
		l.T("p",
			"These are for code that's about the whole page and not one component. Add them in your page function. They're only called for a "+
				"connected browser, not when making the HTML.",
		),
		l.T("ul",
			l.T("li", inlineCode("HookBeforeMountAdd"), ": the browser has connected. It's before the first render, so nothing has been mounted."),
			l.T("li", inlineCode("HookMountAdd"), ": the first render has been sent, and the browser is ready for events."),
			l.T("li",
				inlineCode("HookBeforeEventAdd"), ": before each event handler. It can change the context and the event that the handler is given.",
			),
			l.T("li", inlineCode("HookAfterRenderAdd"), ": after each render, with what was changed. That could be nothing."),
			l.T("li", inlineCode("HookCloseAdd"), ": the session has ended, and all of the components have been unmounted. The context isn't cancelled, so "+
				"use this one to save something."),
			l.T("li", inlineCode("HookUnmountAdd"), ": the last to be called. Its context has already been cancelled."),
		),
		highlightBlock("go", `page.HookBeforeEventAdd(func(ctx context.Context, e l.Event) (context.Context, l.Event) {
	// Every handler on the page can use this
	return context.WithValue(ctx, requestIDKey, newRequestID()), e
})`),
		l.T("p", "Hooks are called in the order you added them. They're part of the ", l.T("a", l.Attrs{"href": "#session-loop"}, "session loop"),
			", so a slow one holds up the page."),
	)
}
