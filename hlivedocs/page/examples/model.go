package examples

// example describes one runnable HLive example program: enough metadata to
// render its own page, list it in the sidebar and overview, and step
// through the set via pagination.
type example struct {
	slug        string // URL slug, e.g. "diff-apply"
	title       string // display title, e.g. "Diff Apply"
	group       string // "Simple" or "Advanced", for the overview page
	subtitle    string // one-line page subtitle
	description []string
	demoHeight  string // CSS height for the live demo iframe, e.g. "320px"
	demoNote    string // if set, the demo can't run in an iframe: show this note and a new-tab link instead
	source      string // the example's Go source, embedded from src/
}

func (e example) href() string {
	return "/examples/" + e.slug
}

func (e example) liveHref() string {
	return e.href() + "/live"
}

// allExamples lists every example in reading/pagination order.
func allExamples() []example {
	return []example{
		{
			slug:        "click",
			title:       "Click",
			group:       "Simple",
			subtitle:    "Click a button and watch a counter update in place.",
			description: []string{"Click a button and see a counter update."},
			demoHeight:  "480px",
			source:      clickSource,
		},
		{
			slug:        "hover",
			title:       "Hover",
			group:       "Simple",
			subtitle:    "Hover over an element and see another element change.",
			description: []string{"Hover over an element and see another element change."},
			demoHeight:  "510px",
			source:      hoverSource,
		},
		{
			slug:     "diff-apply",
			title:    "Diff Apply",
			group:    "Simple",
			subtitle: "Trigger server-side logic when a DOM change finishes applying in the browser.",
			description: []string{
				"Trigger a Diff Apply event when a DOM change is applied in the browser. Use it to trigger server side logic.",
			},
			demoHeight: "480px",
			source:     callbackSource,
		},
		{
			slug:     "animation",
			title:    "Animation",
			group:    "Advanced",
			subtitle: "Chain Diff Apply callbacks into a continuously running animation.",
			description: []string{
				"Create a continuously changing animation by chaining Diff Apply callbacks.",
			},
			demoHeight: "630px",
			source:     animationSource,
		},
		{
			slug:     "clock",
			title:    "Clock",
			group:    "Advanced",
			subtitle: "Push DOM changes from the server without any user interaction.",
			description: []string{
				"Push browser DOM changes from the server without the need for a user to interact with the page.",
				"The ticker runs in its own goroutine, so it uses hlive.Do to change the page. That runs the change on the session loop, where it can't overlap an event handler, and then renders the page.",
			},
			demoHeight: "390px",
			source:     clockSource,
		},
		{
			slug:     "background-work",
			title:    "Background Work",
			group:    "Advanced",
			subtitle: "Do something slow, and show its progress, while the page keeps working.",
			description: []string{
				"Event handlers for a page run one at a time, so a slow one would stop the page from responding. This example uses hlive.Async to do the slow work in the background, and to update the page with the result or an error when it's done.",
				"While it's working it uses hlive.Do to update the progress bar. Click the counter at the same time to see that the page is still responding.",
			},
			demoHeight: "570px",
			source:     backgroundWorkSource,
		},
		{
			slug:     "sortable-list",
			title:    "Sortable List",
			group:    "Advanced",
			subtitle: "Add, remove, and reorder rows without losing what's been typed into them.",
			description: []string{
				"Each row is a component that's kept between renders. HLive finds it by its ID, so when the order changes the row is moved in the browser instead of being changed into a different one.",
				"Type a note in a few rows and then use the buttons. To see that you don't lose focus either, turn on the timer and keep typing.",
			},
			demoHeight: "760px",
			source:     sortableListSource,
		},
		{
			slug:     "file-upload",
			title:    "File Upload",
			group:    "Advanced",
			subtitle: "Inspect a file before uploading it, then trigger the upload from the server.",
			description: []string{
				"Use a file input to get information about a file before uploading it. Then trigger a file upload from the server when you're ready.",
				"The file is uploaded via WebSocket as a binary (not base64 encoded) object.",
				"The size is checked before the upload starts, so that a file that's too large gets a message. The page server's MaxMessageSize is there to enforce it, by disconnecting a browser that sends more anyway.",
			},
			demoHeight: "975px",
			source:     fileUploadSource,
		},
		{
			slug:     "initial-sync",
			title:    "Initial Sync",
			group:    "Advanced",
			subtitle: "Recover form field values a browser refuses to clear on page reload.",
			description: []string{
				"Some browsers, such as Firefox, will not clear data from form fields when the page is reloaded. To the user there is data in the field, and if they submit a form they expect that data to be recognised.",
				"Initial sync is a client side process that will send this data to the server after a page refresh. You can check for this behavior in your event handlers.",
				"This example also shows how to get multiple values from inputs that support that.",
			},
			demoNote: "This example relies on the browser preserving form field values across a real page reload, " +
				"which doesn't happen the same way inside an iframe.",
			source: initialSyncSource,
		},
		{
			slug:     "local-render",
			title:    "Local Render",
			group:    "Advanced",
			subtitle: "Render a single component instead of the whole page after an event.",
			description: []string{
				"By default, all Components are rendered after each Event Binding that a user triggers.",
				"You can disable this by turning Auto Render off for a component. You can then render that manually, but this will rerender the whole page.",
				"If you only want to re-render a single component, and its children, you can do that instead. It's easy to introduce subtle bugs when using this feature.",
			},
			demoHeight: "570px",
			source:     localRenderSource,
		},
		{
			slug:     "session",
			title:    "Session",
			group:    "Advanced",
			subtitle: "Implement a user session with middleware and cookies.",
			description: []string{
				"An example of how to implement a user session using middleware and cookies. It also shows how to pass data from middleware to Components.",
				"Using middleware in HLive is just like any Go app.",
			},
			demoHeight: "480px",
			source:     sessionSource,
		},
		{
			slug:        "to-do-list",
			title:       "To Do List",
			group:       "Advanced",
			subtitle:    "A simple to-do list app.",
			description: []string{"A simple To Do list app."},
			demoHeight:  "630px",
			source:      todoSource,
		},
		{
			slug:     "url-parameters",
			title:    "URL Parameters",
			group:    "Advanced",
			subtitle: "Pass URL query parameters through to a Component.",
			description: []string{
				"Passing URL params to Components is not straightforward in HLive. Here is an example of how to do it.",
				"This is due to HLive having a two-step process of loading a page, and Components are primarily designed to get data from Events.",
			},
			demoNote: "This example reads query parameters from its own address bar, which isn't reachable " +
				"when the page is embedded in an iframe.",
			source: urlParamsSource,
		},
		{
			slug:     "preempt",
			title:    "Preempt",
			group:    "Advanced",
			subtitle: "Update the browser optimistically before the server responds.",
			description: []string{
				"Preempt lets the browser update optimistically before the server responds, instead of waiting on the round trip.",
				"Both buttons take two seconds to update their count, to simulate a slow operation. They use hlive.Async so that the rest of the page isn't held up. On the first button, hlivekit.PreemptDisableOn disables the button in the browser immediately on click, before the event even reaches the server, and it's enabled again when the work is done. The second button has no such binding, so it stays clickable, and every extra click starts the work again.",
				"Click both buttons a few times to see the difference.",
			},
			demoHeight: "510px",
			source:     preemptSource,
		},
		{
			slug:     "pubsub",
			title:    "PubSub",
			group:    "Advanced",
			subtitle: "Decouple form components from each other with a shared publish/subscribe bus.",
			description: []string{
				"This example uses hlivekit.PubSub to decouple a form's pieces from each other. Two input components (name and email) each validate themselves and publish input_valid or input_invalid messages, an error-summary component subscribes to those messages to show a combined list of problems, and the form publishes a form_validate message on submit to make every input re-check itself before allowing form_submit.",
				"None of the components hold a reference to any other component — they only know about the shared PubSub instance and the message names they care about.",
			},
			demoHeight: "840px",
			source:     pubsubSource,
		},
	}
}

func exampleBySlug(slug string) example {
	for _, ex := range allExamples() {
		if ex.slug == slug {
			return ex
		}
	}

	panic("examples: unknown slug " + slug)
}
