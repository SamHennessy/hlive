package page

import l "github.com/SamHennessy/hlive"

func Plugins() *l.Page {
	page := l.NewPage()

	DocPage(page, "HLive - Plugins", "Plugins", "/plugins",
		l.T("div", l.Class("page-header"),
			l.T("h1", l.Class("page-title"), "Plugins"),
			l.T("p", l.Class("page-subtitle"), "Add your own JavaScript to HLive, and use it from Go as an attribute."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "attribute-plugins"},
			l.T("h2", "Attribute Plugins"),
			l.T("p",
				"Some things can only be done in the browser. A plugin is an attribute that brings the JavaScript it needs. You add it to a tag "+
					"like any other attribute, and the script is only on pages that use it. Most of ",
				l.T("a", l.Attrs{"href": "/hlivekit"}, "HLiveKit"), " is made this way, so check there first.",
			),
			l.T("p", "To make one, implement ", inlineCode("hlive.AttributePluginer"), ". It's an ", inlineCode("Attributer"), " with two more functions:"),
			l.T("ul",
				l.T("li", inlineCode("InitializeSSR(page *Page)"), " is called when the page is made into HTML."),
				l.T("li", inlineCode("Initialize(page *Page)"), " is called when it's rendered for a connected browser."),
			),
			l.T("p",
				"Each is called once for each page, the first time that the attribute's name is seen. If it's on ten buttons, that's still only "+
					"once. You need both, as the attribute could be added after the page has loaded.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "preempt"},
			l.T("h2", "The Preempt Pattern"),
			l.T("p",
				"A click has to go to the server and back before the user sees a change. A preempt makes the change in the browser first, before "+
					"the event is sent. HLiveKit's ", l.T("a", l.Attrs{"href": "/hlivekit/preempt-disable"}, "Preempt Disable"),
				" does this to stop a button from being clicked twice.",
			),
			l.T("p", "This plugin adds a ", inlineCode("busy"), " CSS class to a button as soon as it's clicked:"),
			highlightBlock("go", `const busyJS = `+"`"+`
if (!hlive.beforeSendEvent.has("busy")) {
	hlive.beforeSendEvent.set("busy", (e, msg) => {
		if (e.currentTarget.hasAttribute("data-busy")) {
			e.currentTarget.classList.add("busy");
		}

		return msg;
	});
}`+"`"+`

type busyAttribute struct {
	*l.Attribute

	added bool
}

// Busy adds the busy class in the browser, without waiting for the server.
func Busy() l.Attributer {
	return &busyAttribute{Attribute: l.NewAttribute("data-busy", "")}
}

func (a *busyAttribute) InitializeSSR(page *l.Page) {
	a.added = true
	page.DOM().Head().Add(l.T("script", l.HTML(busyJS)))
}

func (a *busyAttribute) Initialize(page *l.Page) {
	// It could already be in the HTML
	if !a.added {
		page.DOM().Head().Add(l.T("script", l.HTML(busyJS)))
	}
}`),
			l.T("p",
				"HLive doesn't know that the browser has changed. Make the same change in your handler, or it won't have anything to undo later:",
			),
			highlightBlock("go", `btn := l.C("button", Busy(), "Save")

btn.Add(l.On("click", func(ctx context.Context, _ l.Event) {
	// The browser has already done this, now HLive knows about it
	btn.Add(l.Class("busy"))

	l.Async(ctx, save, func(_ context.Context, _ int, err error) {
		btn.Add(l.ClassOff("busy"))
	})
}))`),
			l.T("p",
				"Only do this for things that will always happen. If the server might say no, the user will see it change and then change back.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "javascript-hooks"},
			l.T("h2", "JavaScript Hooks"),
			l.T("p",
				"Each of these is a ", inlineCode("Map"), ". Add your function with ", inlineCode("set"), ", using a name that no other plugin will use.",
			),
			l.T("ul",
				l.T("li",
					inlineCode("beforeSendEvent"), ": ", inlineCode("(event, message)"), ". An event is about to be sent. You must return the message. "+
						"To send more data, set ", inlineCode("message.e"), " to an object of strings. Your handler gets it in ", inlineCode("Event.Extra"), ".",
				),
				l.T("li",
					inlineCode("beforeProcessMessage"), ": ", inlineCode("(line)"), ". Called for each line of a message from the server. Return the line, "+
						"or an empty string to ignore it. See ", l.T("a", l.Attrs{"href": "/debugging#reading-messages"}, "Reading the Messages"), ".",
				),
				l.T("li",
					inlineCode("afterMessage"), ": no parameters. All of a message has been processed, so the page is up to date. It's called often, "+
						"so make it quick.",
				),
				l.T("li",
					inlineCode("beforeRemoveEventHandlers"), " and ", inlineCode("afterRemoveEventHandlers"), ": ", inlineCode("(element)"),
					". An element was removed, or its event bindings changed. They're not called for the elements inside of it.",
				),
			),
			l.T("h3", l.Attrs{"id": "track"}, "Finding Your Elements"),
			l.T("p",
				"Searching the whole page after every message is slow when the page is large. ", inlineCode("hlive.track"), " keeps a list of the "+
					"elements that match a selector, and only looks at what each message changed. This is all of the JavaScript for ",
				l.T("a", l.Attrs{"href": "/hlivekit/scroll"}, "HLiveKit's scroll top"), ":",
			),
			highlightBlock("javascript", `if (!hlive.afterMessage.has("hscrollTop")) {
	const scrolled = hlive.track("[data-scrollTop]");

	hlive.afterMessage.set("hscrollTop", () => {
		scrolled().forEach((el) => {
			el.scrollTop = Number(el.getAttribute("data-scrollTop"));
		});
	});
}`),
			l.T("ul",
				l.T("li",
					"Call ", inlineCode("track"), " once, and the function that it returns once in each ", inlineCode("afterMessage"),
					". It would miss changes if it was only called sometimes.",
				),
				l.T("li",
					"The selector can only be about the element's own attributes, like ", inlineCode("[data-example]"), ". Something like ",
					inlineCode(".open [data-example]"), " won't notice when the parent changes.",
				),
			),
			l.T("p",
				"Your script can read the page, and change things that HLive doesn't know about, like focus and scrolling. If it adds, removes, or "+
					"moves nodes, HLive won't be able to find the right place for its changes.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "on-the-server"},
			l.T("h2", "On the Server"),
			l.T("p", "A plugin is given the ", inlineCode("Page"), ", so it can do more than add a script:"),
			l.T("ul",
				l.T("li",
					l.T("a", l.Attrs{"href": "/concepts#page-hooks"}, "Page hooks"), " run your code when the page connects, for each event, after each "+
						"render, and when the user leaves.",
				),
				l.T("li",
					"The ", l.T("a", l.Attrs{"href": "/concepts#render-concept"}, "pipelines"), " let you look at, or change, each part of the page as "+
						"it's rendered. Add a ", inlineCode("PipelineProcessor"), " to ", inlineCode("page.PipelineSSR()"), " for the HTML, and ",
					inlineCode("page.PipelineDiff()"), " for a connected browser. ", l.T("a", l.Attrs{"href": "/hlivekit/pubsub"}, "PubSub"), " uses this to find "+
						"the components that want messages. It runs for every render, so it can make your page slower.",
				),
			),
		),

		l.T("div", l.Class("pagination"),
			l.T("a", l.Attrs{"href": "/concepts"}, "← Concepts"),
			l.T("a", l.Attrs{"href": "/debugging"}, "Debugging →"),
		),
	)

	return page
}
