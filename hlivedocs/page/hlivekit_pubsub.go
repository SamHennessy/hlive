package page

import l "github.com/SamHennessy/hlive"

func HLiveKitPubSub() *l.Page {
	return hkPage("PubSub", "PubSub", "/hlivekit/pubsub",
		hkPageHeader("PubSub", "A shared publish/subscribe bus for pushing real-time updates to components, sessions, or both."),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "overview"},
			l.T("h2", "Overview"),
			l.T("p",
				l.T("code", l.Class("inline-code"), "hlivekit.PubSub"), " is a topic-based message bus: any number of subscribers register "+
					"interest in named topics, and a single ", l.T("code", l.Class("inline-code"), "Publish"), " call fans a message out to "+
					"every one of them. Install one instance on a page with ", l.T("code", l.Class("inline-code"), "InstallPubSub"), " and any "+
					"component that implements ", l.T("code", l.Class("inline-code"), "PubSubMount(ctx context.Context, pubSub *PubSub)"),
				" is handed that instance the moment it mounts — no reference to the ", l.T("code", l.Class("inline-code"), "PubSub"),
				" needs to be threaded through the component tree by hand.",
			),
			l.T("p",
				"Because subscribers are only tied to topic names, components that publish and components that subscribe never need a "+
					"reference to each other. A form's inputs can each validate themselves and publish ", l.T("code", l.Class("inline-code"), `"input_invalid"`),
				" without knowing an error-summary component even exists — it just happens to be listening.",
			),
			l.T("p",
				"The same mechanism scales past a single page: nothing stops a ", l.T("code", l.Class("inline-code"), "PubSub"), " instance "+
					"from being shared across every session on the server, so one user's action can push an update to every other connected "+
					"session's components in real time.",
			),
			l.T("div", l.Class("note-box"),
				l.T("p",
					l.T("strong", "More than one server: "), inlineCode("PubSub"), " is in memory, so it only reaches users on the same "+
						"server. To reach everyone, send your messages through something that all of your servers share, such as Redis or "+
						"NATS, and have each server publish what it receives.",
				),
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "api"},
			l.T("h2", "API"),
			l.T("ul",
				l.T("li", l.T("code", l.Class("inline-code"), "hlivekit.NewPubSub() *PubSub"), " — create a bus instance."),
				l.T("li", l.T("code", l.Class("inline-code"), "hlivekit.InstallPubSub(pubSub *PubSub) l.Attributer"), " — wire a bus into a page, typically added to ", l.T("code", l.Class("inline-code"), "page.DOM().HTML()"), "."),
				l.T("li", l.T("code", l.Class("inline-code"), "(*PubSub).Publish(topic string, value any)"), " — broadcast ", l.T("code", l.Class("inline-code"), "value"), " to every subscriber of ", l.T("code", l.Class("inline-code"), "topic"), "."),
				l.T("li", l.T("code", l.Class("inline-code"), "(*PubSub).Subscribe(sub QueueSubscriber, topics ...string)"), " — register a subscriber for one or more topics."),
				l.T("li", l.T("code", l.Class("inline-code"), "hlivekit.NewSub(fn func(QueueMessage)) SubscribeFunc"), " — wrap a plain function as a ", l.T("code", l.Class("inline-code"), "QueueSubscriber"), "."),
				l.T("li", "A component opts in by implementing ", l.T("code", l.Class("inline-code"), "PubSubMount(ctx context.Context, pubSub *PubSub)"), " (and, if it also embeds ", l.T("code", l.Class("inline-code"), "l.Teardowner"), ", cleans itself up automatically when removed from a ", l.T("a", l.Attrs{"href": "/hlivekit/component-list"}, "ComponentList"), ")."),
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "between-sessions"},
			l.T("h2", "Updating other sessions"),
			l.T("p",
				inlineCode("Publish"), " calls each subscriber before it returns. On a single page that's simple, everything happens in the "+
					"publisher's event handler. When a bus is shared between sessions, it means that your subscriber is run by another user's "+
					"handler, possibly at the same time as one of your own.",
			),
			l.T("p",
				"Use ", l.T("a", l.Attrs{"href": "/concepts#do"}, inlineCode("hlive.Do")), " with the context from ", inlineCode("PubSubMount"),
				" to run the change on your page's own session loop. It also renders your page, and the publisher doesn't have to wait for it:",
			),
			highlightBlock("go", `func (c *chat) PubSubMount(ctx context.Context, pubSub *hlivekit.PubSub) {
	sub := hlivekit.NewSub(func(m hlivekit.QueueMessage) {
		l.Do(ctx, func(context.Context) {
			c.latest.Set(m.Value.(string))
		})
	})

	pubSub.Subscribe(sub, "chat_message")

	// The bus will outlive this page, so stop listening when the session ends
	context.AfterFunc(ctx, func() { pubSub.Unsubscribe(sub, "chat_message") })
}`),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "use-case"},
			l.T("h2", "Use case"),
			l.T("p",
				"A form where a name input, an email input, and an error-summary component all validate and react independently: each input "+
					"publishes ", l.T("code", l.Class("inline-code"), "input_valid"), "/", l.T("code", l.Class("inline-code"), "input_invalid"),
				" as the user types, the error summary subscribes to both and renders a combined list, and the form itself publishes ",
				l.T("code", l.Class("inline-code"), "form_validate"), " on submit to make every input re-check itself first. See the full ",
				l.T("a", l.Attrs{"href": "/examples/pubsub"}, "PubSub example"), ".",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "code-sample"},
			l.T("h2", "Code sample"),
			l.T("p", "Adapted from the ", l.T("a", l.Attrs{"href": "/examples/pubsub"}, "PubSub example"), ":"),
			highlightBlock("go", `pubSub := hlivekit.NewPubSub()

page := l.NewPage()
page.DOM().HTML().Add(hlivekit.InstallPubSub(pubSub))

type errorSummary struct {
	*l.Component
	message *l.NodeBox[string]
}

// PubSubMount is called automatically once this component mounts.
func (c *errorSummary) PubSubMount(_ context.Context, pubSub *hlivekit.PubSub) {
	pubSub.Subscribe(hlivekit.NewSub(func(m hlivekit.QueueMessage) {
		c.message.Set(m.Value.(string))
	}), "input_invalid")
}

// Elsewhere, an input publishes on the same topic:
nameInput.Add(l.On("input", func(ctx context.Context, e l.Event) {
	if e.Value == "" {
		pubSub.Publish("input_invalid", "Name is required.")
	}
}))`),
		),
	)
}
