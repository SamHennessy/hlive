package page

import l "github.com/SamHennessy/hlive"

func Concepts() *l.Page {
	page := l.NewPage()

	DocPage(page, "HLive - Concepts", "Concepts", "/concepts",
		l.T("div", l.Class("page-header"),
			l.T("h1", l.Class("page-title"), "Concepts"),
			l.T("p", l.Class("page-subtitle"), "The vocabulary and mental model behind HLive's server-side virtual DOM."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "tag"},
			l.T("h2", "Tag"),
			l.T("p",
				"A static HTML tag. A Tag has a name (e.g., a ", l.T("code", l.Class("inline-code"), "<p></p>"), "'s name is ",
				l.T("code", l.Class("inline-code"), "p"), "). A Tag can have zero or more Attributes. A Tag can have child Tags nested "+
					"inside it. A Tag may be Void, which means it doesn't have a closing tag (e.g., ", l.T("code", l.Class("inline-code"), "<hr>"),
				"). Void tags can't have child Tags.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "attribute"},
			l.T("h2", "Attribute"),
			l.T("p",
				"An Attribute has a name and a value (e.g., ", l.T("code", l.Class("inline-code"), `href="https://example.com"`),
				" or ", l.T("code", l.Class("inline-code"), `disabled=""`), ").",
			),

			l.T("h3", l.Attrs{"id": "css-classes"}, "CSS Classes"),
			l.T("p",
				"The HLive implementation of Tag has an optional special way to work with the ", l.T("code", l.Class("inline-code"), "class"),
				" attribute. These types are all designed to make toggling CSS classes on and off easy.",
			),
			l.T("p",
				"HLive's ", l.T("code", l.Class("inline-code"), "ClassBool"), " is a ", l.T("code", l.Class("inline-code"), "map[string]bool"),
				" type. The key is a CSS class, and the value enables the class for rendering if true. This allows you to turn a class on "+
					"and off (e.g. ", l.T("code", l.Class("inline-code"), `l.ClassBool{"foo": true, "bar": true, "fizz": true}`), "). The order "+
					"of the class names in a single ", l.T("code", l.Class("inline-code"), "ClassBool"), " is NOT respected. If the order of class "+
					"names is significant, you can add them as separate ", l.T("code", l.Class("inline-code"), "ClassBool"), " elements, and the "+
					"order will be respected. You can add new ", l.T("code", l.Class("inline-code"), "ClassBool"), " elements with the same class "+
					"name, and the original ", l.T("code", l.Class("inline-code"), "ClassBool"), " element will be updated.",
			),
			l.T("p",
				"Even better is ", l.T("code", l.Class("inline-code"), "Class"), ", a string type that converts into a ", l.T("code", l.Class("inline-code"), "ClassBool"),
				" (e.g. ", l.T("code", l.Class("inline-code"), `l.Class("foo bar fizz")`), "). The order of the class names is respected. Each class "+
					"can still be turned off individually using a ", l.T("code", l.Class("inline-code"), "ClassBool"), " of the ", l.T("code", l.Class("inline-code"), "ClassOff"),
				" string type.",
			),
			l.T("p",
				l.T("code", l.Class("inline-code"), "ClassList"), " and ", l.T("code", l.Class("inline-code"), "ClassListOff"),
				" are string slices that will enable or disable, respectively, CSS classes (e.g. ", l.T("code", l.Class("inline-code"), `l.ClassList{"foo", "bar", "fizz"}`), ").",
			),

			l.T("h3", l.Attrs{"id": "style-attribute"}, "Style Attribute"),
			l.T("p", "The HLive implementation of Tag has an optional special way to work with the ", l.T("code", l.Class("inline-code"), "style"), " attribute."),
			l.T("p",
				"HLive's ", inlineCode("Style"), " is a ", inlineCode("map[string]string"), " type. The key is the CSS style rule, and the value is "+
					"the value of the rule (e.g. ", inlineCode(`l.Style{"display": "none"}`), "). To remove rules, add a ", inlineCode("StyleOff"),
				" with their names (e.g. ", inlineCode(`l.StyleOff{"display"}`), ").",
			),
			l.T("p",
				"If a value will change, you can use a ", inlineCode("StyleLockBox"), ". It's a ", inlineCode("map[string]*l.LockBox[string]"),
				", so you only need to set the ", inlineCode("LockBox"), " to update the style.",
			),
			l.T("p",
				"The order of the style rules in a single ", l.T("code", l.Class("inline-code"), "Style"), " is NOT respected. If the order of "+
					"rules is significant, you can add them as separate ", l.T("code", l.Class("inline-code"), "Style"), " elements, and the order "+
					"will be respected.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "tag-children"},
			l.T("h2", "Tag Children"),
			l.T("p", l.T("code", l.Class("inline-code"), "Tag"), " has ", l.T("code", l.Class("inline-code"), "func GetNodes() *l.NodeGroup"), ". This returns the children a ", l.T("code", l.Class("inline-code"), "Tag"), " has."),
			l.T("p",
				"This function is called many times, and not always when it's time to render. Calls to ", l.T("code", l.Class("inline-code"), "GetNodes"),
				" must be ", l.T("a", l.Attrs{"href": "https://en.wikipedia.org/wiki/Deterministic_algorithm", "target": "_blank", "rel": "noopener noreferrer"}, "deterministic"),
				". If you've not made a change to the ", l.T("code", l.Class("inline-code"), "Tag"), ", the output is expected to be the same.",
			),
			l.T("p", "This function should not get or change data. For example, no calls to a remote API or database should happen in this function."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "components"},
			l.T("h2", "Components"),
			l.T("p", "A ", l.T("code", l.Class("inline-code"), "Component"), " wraps a ", l.T("code", l.Class("inline-code"), "Tag"), ". It adds the ability to bind events that primarily happen in the browser to itself."),

			l.T("h3", l.Attrs{"id": "eventbinding"}, "EventBinding"),
			l.T("p", "An ", l.T("code", l.Class("inline-code"), "EventBinding"), " is a combination of an ", l.T("code", l.Class("inline-code"), "EventType"), " (e.g., click, focus, mouseenter), with a ", l.T("code", l.Class("inline-code"), "Component"), " and an ", l.T("code", l.Class("inline-code"), "EventHandler"), "."),

			l.T("h3", l.Attrs{"id": "eventhandler"}, "EventHandler"),
			l.T("p", "The ", l.T("code", l.Class("inline-code"), "EventHandler"), " is a ", l.T("code", l.Class("inline-code"), "func(ctx context.Context, e Event)"), " type."),
			l.T("p",
				"These handlers are where you can fetch data from remote APIs or databases. If that could be slow, use ",
				l.T("a", l.Attrs{"href": "#async"}, "Async"), " so that the page keeps working while you wait.",
			),
			l.T("p", "Depending on the ", l.T("code", l.Class("inline-code"), "EventType"), " you'll have data in the ", l.T("code", l.Class("inline-code"), "Event"), " parameter."),
			l.T("ul",
				l.T("li", l.T("strong", "Fields: "), inlineCode("Value"), ", ", inlineCode("Values"), ", ", inlineCode("Selected"), ", and ", inlineCode("File"), "."),
				l.T("li",
					l.T("strong", "Keyboard: "), inlineCode("Key"), " is what was typed (e.g. ", inlineCode("a"), "), and ", inlineCode("Code"),
					" is the physical key (e.g. ", inlineCode("KeyA"), "). ", inlineCode("Repeat"), " is true if the key is being held down.",
				),
				l.T("li",
					l.T("strong", "Mouse: "), inlineCode("Mouse"), " has the button, the position in the window and in the component, and if it "+
						"was a mouse, pen, or touch. It's set for click, pointer, wheel, and drag events, and is ", inlineCode("nil"), " for the rest.",
				),
				l.T("li",
					l.T("strong", "Keyboard and mouse: "), inlineCode("ShiftKey"), ", ", inlineCode("AltKey"), ", ", inlineCode("CtrlKey"), ", and ",
					inlineCode("MetaKey"), " (Command on a Mac), to support things like shift-click.",
				),
			),
			highlightBlock("go", `l.C("canvas", l.On("click", func(_ context.Context, e l.Event) {
	if e.ShiftKey {
		removePoint(e.Mouse.OffsetX, e.Mouse.OffsetY)

		return
	}

	addPoint(e.Mouse.OffsetX, e.Mouse.OffsetY)
}))`),
			l.T("p",
				"Every event is a message to the server, and normally a render. Avoid events that can happen many times a second, like ",
				inlineCode("pointermove"), ", ", inlineCode("wheel"), ", and ", inlineCode("scroll"), ". Use CSS, or your own JavaScript, for "+
					"things like dragging.",
			),

			conceptEventsInBrowser(),

			l.T("h3", l.Attrs{"id": "share-data"}, "Share Data, Not Components"),
			l.T("p",
				"Create new components each time your page function is called. If you keep one in a package variable, or anywhere else outside "+
					"of that function, the same component is on every user's page. It's easy to do by accident, with a header or a menu for example.",
			),
			l.T("ul",
				l.T("li", "Everyone sees what's put in it, but an event only renders the page that it came from."),
				l.T("li", "Handlers for different users can run at the same time, so its data needs a lock."),
				l.T("li", "An ", inlineCode("l.OnOnce"), " is only called once in total, not once for each user."),
			),
			l.T("p",
				"To show the same thing to everyone, share the data and make a component for each page. Then use ",
				l.T("a", l.Attrs{"href": "/hlivekit/pubsub#between-sessions"}, "PubSub"), " to tell the other pages when it changes:",
			),
			highlightBlock("go", `// Shared by every page
var visitors = l.Box(0)

func home() *l.Page {
	page := l.NewPage()
	// Made for this page
	page.DOM().Body().Add(l.C("div", "Visitors: ", visitors))

	return page
}`),
			l.T("p",
				"HLive logs a \"component is on more than one page\" warning when this happens.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "node"},
			l.T("h2", "Node"),
			l.T("p",
				"A Node is something that can be rendered into an HTML tag. For example, a string, ", l.T("code", l.Class("inline-code"), "Tag"),
				", or ", l.T("code", l.Class("inline-code"), "Component"), ". An ", l.T("code", l.Class("inline-code"), "Attribute"),
				" is not a Node, as it can't be rendered to a complete HTML tag.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "element"},
			l.T("h2", "Element"),
			l.T("p",
				"An Element is anything associated with a ", l.T("code", l.Class("inline-code"), "Tag"), " or ", l.T("code", l.Class("inline-code"), "Component"),
				". This means that, in addition to Nodes, ", l.T("code", l.Class("inline-code"), "Attribute"), " and ", l.T("code", l.Class("inline-code"), "EventBinding"),
				" are also Elements.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "groups"},
			l.T("h2", "Groups"),
			l.T("p",
				"A group is several things that you can use as one, without adding a tag around them. Use ", inlineCode("l.G"), " for Nodes:",
			),
			highlightBlock("go", `rows := l.G(l.T("li", "One"), l.T("li", "Two"))
list := l.T("ul", rows)

// Also added to the list
rows.Add(l.T("li", "Three"))`),
			l.T("p",
				"Use ", inlineCode("l.E"), " for any Elements, so it can also have Attributes and EventBindings. It's a good way to share behaviour. "+
					"It's only read when you add it to something, so anything you add to the group later is ignored.",
			),
			highlightBlock("go", `func tooltip(text string, onHover l.EventHandler) *l.ElementGroup {
	return l.E(l.Attrs{"title": text}, l.On("mouseenter", onHover))
}

btn := l.C("button", tooltip("Save your changes", loadPreview), "Save")`),
			l.T("p",
				"In both of them, an ", inlineCode("l.Box"), " can still be updated after the group has been added.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "page"},
			l.T("h2", "Page"),
			l.T("p", "A ", l.T("code", l.Class("inline-code"), "Page"), " is the root element in HLive. There's one for each connected user. If someone has your page open in two browser tabs, that's two pages that don't know about each other. To give them the same data, see ", l.T("a", l.Attrs{"href": "#share-data"}, "Share Data, Not Components"), "."),
			l.T("p", l.T("code", l.Class("inline-code"), "Page"), " has HTML5 boilerplate pre-defined. This boilerplate also includes HLive's JavaScript."),

			l.T("h3", l.Attrs{"id": "html-vs-websocket"}, "HTML vs WebSocket"),
			l.T("p", "When a user requests a page, there are two requests. The first is the initial request that generates the page's HTML. The second is to establish a WebSocket connection."),
			l.T("p",
				"HLive considers the initial HTML to be the Server Side Rendering phase (SSR). This SSR request will not be used when processing "+
					"WebSocket requests. This render is a good candidate for use in a CDN.",
			),
			l.T("p", "When an HLive SSR page is loaded in a browser, the HLive JavaScript library will kick into action."),
			l.T("p",
				"The first thing the JavaScript will do is establish a WebSocket connection to the server. This connection is made using the "+
					"same URL with ", l.T("code", l.Class("inline-code"), "?hlive=1"), " added to it. Due to typical load balancing strategies, the "+
					"server that HLive establishes a WebSocket connection to may not be the one that generated the SSR page. That's fine, see ",
				l.T("a", l.Attrs{"href": "#multiple-servers"}, "More Than One Server"), ".",
			),

			l.T("h3", l.Attrs{"id": "forms-and-post"}, "Forms and POST Requests"),
			l.T("p",
				"The WebSocket request is a GET, so it doesn't have any form data. If you use the data from a POST in your page, to show an error "+
					"for example, it's in the HTML but disappears as soon as the browser connects.",
			),
			l.T("p",
				"Use an event handler for your forms instead, with ", inlineCode("l.PreventDefault()"), " to stop the browser from submitting "+
					"them. See the ", l.T("a", l.Attrs{"href": "/examples/to-do-list"}, "To Do List example"), ". If you do need a POST, to set a "+
					"login cookie for example, redirect afterwards and put an error code in the URL. The WebSocket request has the same URL "+
					"parameters, so it can show the same error.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "pagesession"},
			l.T("h2", "PageSession"),
			l.T("p", "When the JavaScript establishes the WebSocket connection, the backend will create a new session and send down the session id to the browser."),
			l.T("p", "A ", l.T("code", l.Class("inline-code"), "PageSession"), " represents a single instance of a ", l.T("code", l.Class("inline-code"), "Page"), ". There will be a single WebSocket connection to a ", l.T("code", l.Class("inline-code"), "PageSession"), " at a time. If it drops, the browser ", l.T("a", l.Attrs{"href": "#reconnecting"}, "reconnects"), " to the same one."),
		),

		conceptSessionLoop(),

		conceptReconnect(),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "pageserver"},
			l.T("h2", "PageServer"),
			l.T("p",
				"The ", l.T("code", l.Class("inline-code"), "PageServer"), " is what handles incoming HTTP requests. It's an ", l.T("code", l.Class("inline-code"), "http.Handler"),
				", so it can be used in your router of choice. When ", l.T("code", l.Class("inline-code"), "PageServer"), " receives a request, if the "+
					"request has the ", l.T("code", l.Class("inline-code"), "hlive=1"), " query parameter, it will start the WebSocket flow. It will "+
					"create a new instance of your ", l.T("code", l.Class("inline-code"), "Page"), ", then make a new ", l.T("code", l.Class("inline-code"), "PageSession"),
				". Finally, it will pass the request to ", l.T("code", l.Class("inline-code"), "Page"), "'s ", l.T("code", l.Class("inline-code"), "ServeWS"), " function.",
			),
			l.T("p", "If not, then it will create a new ", l.T("code", l.Class("inline-code"), "Page"), ", generate a complete SSR page render, return that, and discard that ", l.T("code", l.Class("inline-code"), "Page"), "."),

			l.T("h3", l.Attrs{"id": "max-message-size"}, "Maximum Message Size"),
			l.T("p",
				"A browser can send messages of up to 32 MB. If it sends a larger one it's disconnected, and a warning is logged. A file upload is "+
					"a single message, so this also limits the size of those. Set ", inlineCode("MaxMessageSize"), " to change the limit, or to 0 "+
					"to remove it:",
			),
			highlightBlock("go", `ps := l.NewPageServer(home)
ps.MaxMessageSize = 100 * 1024 * 1024 // 100 MB

http.Handle("/", ps)`),
			l.T("p",
				"The limit is for each message, and a session can have many of them waiting for a slow event handler. On a public site, use the "+
					"smallest limit that works for you. If your page has a file upload, check the file's size before you start it, so that you "+
					"can show the user a message instead of disconnecting them. The ",
				l.T("a", l.Attrs{"href": "/examples/file-upload"}, "File Upload example"), " does this.",
			),
			l.T("p",
				"To make what's sent to the browser smaller, see ", l.T("a", l.Attrs{"href": "#compression"}, "Compression"), ".",
			),
		),

		conceptRequest(),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "middleware"},
			l.T("h2", "Middleware"),
			l.T("p",
				"It's possible to wrap ", l.T("code", l.Class("inline-code"), "PageServer"), " in middleware. You can add data to the context as "+
					"normal. The context will be passed to your ", l.T("code", l.Class("inline-code"), "Component"), "'s ", l.T("code", l.Class("inline-code"), "Mount"),
				" function if it has one.",
			),
			l.T("p",
				"When a browser ", l.T("a", l.Attrs{"href": "#reconnecting"}, "reconnects"), ", that request goes through your middleware too, "+
					"but the session keeps the context it started with.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "pagesessionstore"},
			l.T("h2", "PageSessionStore"),
			l.T("p",
				"To manage all of its ", l.T("code", l.Class("inline-code"), "PageSession"), "s, ", l.T("code", l.Class("inline-code"), "PageServer"),
				" uses a ", l.T("code", l.Class("inline-code"), "PageSessionStore"), ". By default, each page gets its own ", l.T("code", l.Class("inline-code"), "PageSessionStore"),
				", but it's recommended that you have a single ", l.T("code", l.Class("inline-code"), "PageSessionStore"), " that's shared by all your ",
				l.T("code", l.Class("inline-code"), "Page"), "s on a server.",
			),
			l.T("p",
				l.T("code", l.Class("inline-code"), "PageSessionStore"), " can control the number of active ", l.T("code", l.Class("inline-code"), "PageSession"),
				"s you have at one time. This control can prevent your servers from becoming overloaded. Once the ", l.T("code", l.Class("inline-code"), "PageSession"),
				" limit is reached, ", l.T("code", l.Class("inline-code"), "PageSessionStore"), " will make incoming WebSocket requests wait for an "+
					"existing connection to disconnect.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "http-vs-websocket-render"},
			l.T("h2", "HTTP vs WebSocket Render"),
			l.T("p", l.T("code", l.Class("inline-code"), "Mount"), " is not called on SSR requests but is called on WebSocket requests."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "tree-and-tree-copy"},
			l.T("h2", "Tree and Tree Copy"),
			l.T("p", "Tree describes a Node and all its child Nodes."),
			l.T("p", "Tree copy is a critical process that takes your ", l.T("code", l.Class("inline-code"), "Page"), "'s Tree and makes a simplified clone of it. Once done, the only elements in the cloned Tree are ", l.T("code", l.Class("inline-code"), "Tag"), "s and ", l.T("code", l.Class("inline-code"), "Attribute"), "s."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "websocket-render-and-tree-diffing"},
			l.T("h2", "WebSocket Render and Tree Diffing"),
			l.T("p",
				"When it's time to do a WebSocket render, no HTML is rendered. ", l.T("sup", "(1)"), " What happens is a new Tree Copy is created "+
					"from the ", l.T("code", l.Class("inline-code"), "Page"), ". This Tree is compared to the Tree that should be in the browser. "+
					"The differences are calculated, and instructions are sent to the browser on updating its DOM with the new Tree.",
			),
			l.T("div", l.Class("note-box"),
				l.T("p", l.T("strong", "(1) "), "except Attributes, but that's just a convenient data format."),
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "first-websocket-render"},
			l.T("h2", "First WebSocket Render"),
			l.T("p",
				"When a WebSocket connection is successfully established, we need to do 2 ", l.T("code", l.Class("inline-code"), "Page"), " renders. "+
					"The first is to duplicate what should be in the browser. This render will create a Tree Copy as if it were going to be an SSR "+
					"render. This Tree is then set as the \"current\" Tree. Then a WebSocket Tree Copy is made. The HTML already has "+
					"the IDs and event bindings, so they don't need to be sent. Each ", l.T("code", l.Class("inline-code"), "Component"), " in the Tree that "+
					"implements ", l.T("code", l.Class("inline-code"), "Mounter"), " will be called with the context, meaning the Tree may also have "+
					"more detail based on any data fetched. This render will then be diffed against the \"current\" Tree, and the diff instructions "+
					"sent to the browser like normal.",
			),
			l.T("p",
				"If the first of those renders isn't the same as the page the browser has, all of it is sent again. See ",
				l.T("a", l.Attrs{"href": "#same-html"}, "Render the Same HTML Each Time"), ".",
			),
			l.T("p", "For an initial, successful ", l.T("code", l.Class("inline-code"), "Page"), " load, there will be 3 renders: 2 HTML renders and a WebSocket render."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "autorender-and-manual-render"},
			l.T("h2", "AutoRender and Manual Render"),
			l.T("p", "By default, HLive's ", l.T("code", l.Class("inline-code"), "Component"), " will do a render every time an ", l.T("code", l.Class("inline-code"), "EventBinding"), " is triggered."),
			l.T("p", "This behaviour can be turned off on a ", l.T("code", l.Class("inline-code"), "Component"), " by setting ", l.T("code", l.Class("inline-code"), "AutoRender"), " to ", l.T("code", l.Class("inline-code"), "false"), "."),
			l.T("p",
				"If you set ", l.T("code", l.Class("inline-code"), "AutoRender"), " to ", l.T("code", l.Class("inline-code"), "false"), " you can manually "+
					"trigger a WebSocket render by calling ", l.T("code", l.Class("inline-code"), "hlive.Render(ctx context.Context)"), " with the "+
					"context passed to your handler. See ", l.T("a", l.Attrs{"href": "#when-a-render-happens"}, "When a Render Happens"),
				" for what to expect when calling it from somewhere else.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "local-render-concept"},
			l.T("h2", "Local Render"),
			l.T("p",
				"If you want to render only a single ", l.T("code", l.Class("inline-code"), "Component"), " and not the whole page, you can call ",
				l.T("code", l.Class("inline-code"), "hlive.RenderComponent(ctx context.Context, comp Componenter)"), ". You will also want to set any "+
					"relevant ", l.T("code", l.Class("inline-code"), "Component"), "s to ", l.T("code", l.Class("inline-code"), "AutoRender"), " ",
				l.T("code", l.Class("inline-code"), "false"), ".",
			),
			l.T("p",
				"This is faster on a large page, but it's easy to forget something else that needed to change. See ",
				l.T("a", l.Attrs{"href": "#performance"}, "Performance"), " for when it's worth it.",
			),
		),

		conceptAsyncAndDo(),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "differ"},
			l.T("h2", "Differ"),
			l.T("p",
				l.T("code", l.Class("inline-code"), "Differ"), " is HLive's tree-diffing engine. Its entry point, ",
				l.T("code", l.Class("inline-code"), "Trees(selector, path string, oldNode, newNode any) ([]Diff, error)"),
				", walks an \"old\" tree (what the browser currently has) and a \"new\" tree (the latest render) in lockstep and "+
					"returns a flat list of ", l.T("code", l.Class("inline-code"), "Diff"), " values describing how to turn one into the other.",
			),
			l.T("p",
				"Each ", l.T("code", l.Class("inline-code"), "Diff"), " has a ", l.T("code", l.Class("inline-code"), "Root"),
				" (", l.T("code", l.Class("inline-code"), `"doc"`), " for the whole page, or a component's element ID for a scoped diff), a ",
				l.T("code", l.Class("inline-code"), "Path"), " of child indexes locating the node under that root, a ",
				l.T("code", l.Class("inline-code"), "Type"), " (", l.T("code", l.Class("inline-code"), "DiffCreate"), ", ",
				l.T("code", l.Class("inline-code"), "DiffUpdate"), ", ", l.T("code", l.Class("inline-code"), "DiffDelete"), ", or ",
				l.T("code", l.Class("inline-code"), "DiffMove"), "), and a payload describing what changed: a ", l.T("code", l.Class("inline-code"), "Tag"), ", ", l.T("code", l.Class("inline-code"), "Text"),
				", ", l.T("code", l.Class("inline-code"), "Attribute"), ", or ", l.T("code", l.Class("inline-code"), "HTML"), " value. A move has an ", inlineCode("Index"), " instead, the node's new "+
					"position among its siblings.",
			),
			l.T("p",
				"Where both sides have the same kind of node, the comparison goes type-specific: strings and ", l.T("code", l.Class("inline-code"), "HTML"),
				" values are compared directly, tags are diffed attribute-by-attribute and then recursed into child-by-child, and a tag carrying an "+
					"ID attribute resets the diff's root to that component so its descendants are addressed relative to the component, not the page. "+
					"This is what lets a component's subtree be patched independently of the rest of the page.",
			),
			l.T("p",
				"The resulting ", l.T("code", l.Class("inline-code"), "[]Diff"), " is serialized to a wire message and sent down the WebSocket, "+
					"where HLive's client-side JavaScript applies each instruction directly to the real DOM.",
			),

			l.T("h3", l.Attrs{"id": "lists"}, "Lists"),
			l.T("p",
				"How the children of a tag are compared depends on what they are:",
			),
			l.T("ul",
				l.T("li",
					l.T("strong", "Components "), "are matched by their ID. If you add, remove, or reorder them, only those changes are sent. A "+
						"component that moves keeps its element in the browser, along with its focus and anything that's been typed into it.",
				),
				l.T("li",
					l.T("strong", "Everything else "), "is matched by its position. If you add a plain tag to the start of a list, every one after "+
						"it looks like it has changed, and will be updated. Typed text stays in the same position, so it can end up in the wrong row.",
				),
			),
			l.T("p",
				"So if a list can change, make its rows components. A component is given its ID when it's first rendered, so you need to keep it "+
					"and use it again. If you create new ones for each render they'll have new IDs, and can only be matched by position.",
			),
			highlightBlock("go", `// Good: each row is made once and kept
row := l.C("tr", l.T("td", name))
rows = append([]any{row}, rows...)
table.Set(l.G(rows...))

// Not as good: every row is a new component each time
table.Set(l.G(makeRows(names)...))`),
			l.T("p",
				"A ", l.T("a", l.Attrs{"href": "/hlivekit/component-list"}, "ComponentList"), " does this for you. To see it working, try the ",
				l.T("a", l.Attrs{"href": "/examples/sortable-list"}, "Sortable List example"), ".",
			),
		),

		conceptPerformance(),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "render-concept"},
			l.T("h2", "Render"),
			l.T("p",
				l.T("code", l.Class("inline-code"), "Renderer"), " is the piece that turns a tree of Nodes into HTML bytes. Its ",
				l.T("code", l.Class("inline-code"), "HTML(w io.Writer, el any) error"), " method writes the opening tag, renders each "+
					"Attribute (HTML-escaping values by default), recurses into the tag's children unless it's Void, and writes the closing "+
					"tag. It has no diffing logic of its own — it only knows how to serialize whatever Node tree it's handed.",
			),
			l.T("p",
				"The walk that builds that tree lives one layer up, in a ", l.T("code", l.Class("inline-code"), "Pipeline"), " of ",
				l.T("code", l.Class("inline-code"), "PipelineProcessor"), " stages. ", l.T("code", l.Class("inline-code"), "Page"),
				" keeps two pipelines: an SSR pipeline that ends by calling ", l.T("code", l.Class("inline-code"), "Renderer"),
				" to produce the HTML response for a plain HTTP request, and a diff pipeline that produces an in-memory tree (no HTML "+
					"writing at all) for the ", l.T("code", l.Class("inline-code"), "Differ"), " to compare against what the browser already has.",
			),
			l.T("p",
				"The package-level ", l.T("code", l.Class("inline-code"), "Render(ctx)"), " and ", l.T("code", l.Class("inline-code"), "RenderComponent(ctx, comp)"),
				" functions are thin wrappers: they pull a render function out of the context and call it. ", l.T("code", l.Class("inline-code"), "Page"),
				" installs those functions when a WebSocket connection is established, so calling either from inside an event handler runs the "+
					"diff pipeline, diffs the result, and pushes the resulting Diffs down the WebSocket — for the whole page, or scoped to a "+
					"single component. Called from anywhere else, they leave the render for the ",
				l.T("a", l.Attrs{"href": "#session-loop"}, "session loop"), " to do.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "html-type"},
			l.T("h2", "HTML Type"),
			l.T("p",
				"HLive's ", l.T("code", l.Class("inline-code"), "HTML"), " type is a special ", l.T("code", l.Class("inline-code"), "string"),
				" type that will render what you've set, unescaped. One rule is that the HTML in ", l.T("code", l.Class("inline-code"), "HTML"),
				" must have a single root node.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "javascript"},
			l.T("h2", "JavaScript"),
			l.T("p", "The goal of HLive is to not require the developer to write any JavaScript. As such, we have unique solutions for things like giving fields focus."),
			l.T("p", "If you do need some, a ", l.T("a", l.Attrs{"href": "/plugins"}, "plugin"), " is the best way to add it."),
			l.T("p",
				"HLive's own JavaScript is part of the page's HTML, and not a separate file. The page can connect without waiting for another "+
					"request, and the script is always the right version for the server that sent it. If you have a Content Security Policy, "+
					"it needs to allow inline scripts.",
			),
			l.T("p",
				"Nothing is preventing you from adding your own JavaScript. If JavaScript changes the DOM in the browser, you could cause HLive's "+
					"diffing to stop working. This is also ", l.T("a", l.Attrs{
					"href":   "https://reactjs.org/docs/integrating-with-other-libraries.html#integrating-with-dom-manipulation-plugins",
					"target": "_blank", "rel": "noopener noreferrer",
				}, "true in libraries like ReactJS"), ".",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "virtual-dom-browser-dom"},
			l.T("h2", "Virtual DOM, Browser DOM"),
			l.T("p", "HLive is blind to the actual state of the browser's DOM. It assumes that it's what it has set it to."),
			l.T("p",
				"This includes what the user has entered in a field. If you set a field to the value that the server already has, nothing is sent, "+
					"even if the user has changed it. To clear or reset a field, use ",
				l.T("a", l.Attrs{"href": "/hlivekit/reset-field"}, "Reset Field"), ".",
			),
		),

		conceptInitialSync(),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "lifecycle"},
			l.T("h2", "Lifecycle"),
			l.T("p",
				"A ", l.T("code", l.Class("inline-code"), "Component"), " can opt into two small interfaces: ", l.T("code", l.Class("inline-code"), "Mounter"),
				", with ", l.T("code", l.Class("inline-code"), "Mount(ctx context.Context)"), ", and ", l.T("code", l.Class("inline-code"), "Unmounter"),
				", with ", l.T("code", l.Class("inline-code"), "Unmount(ctx context.Context)"), ". A ", l.T("code", l.Class("inline-code"), "ComponentMountable"),
				" (created with ", l.T("code", l.Class("inline-code"), "l.CM"), ") gives you both, wired up through ", l.T("code", l.Class("inline-code"), "SetMount"),
				" and ", l.T("code", l.Class("inline-code"), "SetUnmount"), ".",
			),
			l.T("p",
				"These hooks are only triggered by the diff pipeline, never by the plain SSR pipeline. ", inlineCode("Mount"), " is called the "+
					"first time a component is seen in that pipeline, which is also when it's given its element ID. It isn't called again for as "+
					"long as the component stays on the page, no matter how many renders follow.",
			),
			l.T("p",
				"This is why a fresh page load does three renders in total, as described under ", l.T("a", l.Attrs{"href": "#first-websocket-render"}, "First WebSocket Render"),
				": the initial HTTP response is one SSR render with no ", l.T("code", l.Class("inline-code"), "Mount"), " calls. When the "+
					"WebSocket then connects, ", l.T("code", l.Class("inline-code"), "Page"), " does a second SSR render (discarding the HTML) "+
					"just to record a baseline of what the browser already has, then a diff-pipeline render — the third render — where every "+
					"component's ", l.T("code", l.Class("inline-code"), "Mount"), " actually fires for the first time.",
			),
			l.T("h3", l.Attrs{"id": "unmount"}, "When a Component is Unmounted"),
			l.T("p", inlineCode("Unmount"), " is called once for each ", inlineCode("Mount"), ":"),
			l.T("ul",
				l.T("li",
					l.T("strong", "When the component leaves the page: "), "straight after the render that removed it. Moving it to another part "+
						"of the page in a single render doesn't count.",
				),
				l.T("li",
					l.T("strong", "When the session ends: "), "for every component that's still on the page. See ",
					l.T("a", l.Attrs{"href": "#ending-a-session"}, "Ending a Session"), " for the full order.",
				),
			),
			l.T("p",
				"The context that was passed to ", inlineCode("Mount"), " is cancelled first, so a goroutine you started there can watch ",
				inlineCode("ctx.Done()"), " to know when to stop. The context passed to ", inlineCode("Unmount"), " isn't cancelled, so you can "+
					"use it to save something. Children are unmounted before their parents. A panic is logged, and the other components are "+
					"still unmounted.",
			),
			l.T("p",
				"A component's event bindings are dropped when it leaves the page. If an event was already on its way from the browser, it's ignored.",
			),

			l.T("h3", l.Attrs{"id": "mounting-again"}, "Mounting Again"),
			l.T("p",
				"You can remove a component and add it back later. It keeps its element ID and content, and ", inlineCode("Mount"), " is called "+
					"again. Make sure that your ", inlineCode("Mount"), " replaces content instead of only adding to it, or it will be there twice:",
			),
			highlightBlock("go", `rows := hlivekit.List("tbody")

table := l.CM("table", rows)
table.SetMount(func(ctx context.Context) {
	// Start again, we may have been mounted before
	rows.RemoveAllItems()

	for _, name := range fetchNames(ctx) {
		rows.AddItem(l.CM("tr", l.T("td", name)))
	}
})`),
			l.T("p", "If you only want to hide a component for a while, use CSS. It will stay mounted."),

			conceptMountOrder(),

			conceptPageHooks(),
		),

		l.T("div", l.Class("pagination"),
			l.T("a", l.Attrs{"href": "/how-it-works"}, "← How It Works"),
			l.T("a", l.Attrs{"href": "/plugins"}, "Plugins →"),
		),
	)

	return page
}
