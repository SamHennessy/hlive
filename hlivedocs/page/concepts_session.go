package page

import l "github.com/SamHennessy/hlive"

func inlineCode(code string) *l.Tag {
	return l.T("code", l.Class("inline-code"), code)
}

// conceptSessionLoop is the Concepts section on how a session runs event handlers and renders.
func conceptSessionLoop() *l.Tag {
	return l.T("section", l.Class("content-section"), l.Attrs{"id": "session-loop"},
		l.T("h2", "Session Loop"),
		l.T("p",
			"Each connected ", inlineCode("PageSession"), " has its own loop, a single goroutine that runs its event handlers and "+
				"does its rendering. It does one thing at a time:",
		),
		l.T("ul",
			l.T("li", "Handlers run in the order the browser sent the events, and never overlap. A handler sees everything the one before it did."),
			l.T("li", "A slow handler holds up that user's other events and renders. It doesn't hold up other users."),
			l.T("li",
				"State that belongs to one page, and is only used in its handlers, doesn't need a lock. State that's shared between "+
					"users, or used in your own goroutines, still does.",
			),
		),
		l.T("p",
			"If a handler is still running after a second, HLive logs a \"slow handler\" warning with the handler's name and where to "+
				"find it. To fix it, move the slow part to ", l.T("a", l.Attrs{"href": "#async"}, "Async"), ".",
		),

		l.T("h3", l.Attrs{"id": "when-a-render-happens"}, "When a Render Happens"),
		l.T("p",
			"You can call ", inlineCode("hlive.Render"), " and ", inlineCode("hlive.RenderComponent"), " from anywhere that has the "+
				"session's context. They never wait for a render that's already running. When the render happens depends on where you "+
				"call them:",
		),
		l.T("ul",
			l.T("li", l.T("strong", "In an event handler: "), "straight away, so you can show a loading message part way through."),
			l.T("li",
				l.T("strong", "Anywhere else: "), "soon after, when the loop is free. This includes your own goroutines, ",
				inlineCode("Mount"), ", and another user's session. If you ask for several renders before then, they may be done as one.",
			),
		),

		l.T("h3", l.Attrs{"id": "panics"}, "Panics"),
		l.T("p",
			"A panic in an event handler, or while rendering, ends that session. We can't know what state the page was left in, so it's "+
				"not safe to carry on. The user is told that they've been disconnected, with a button to reload the page. Everyone else is "+
				"unaffected. The panic and its stack trace are logged to ", inlineCode("hlive.Logger"), ".",
		),
		l.T("div", l.Class("warning-box"),
			l.T("p",
				"HLive can't catch a panic in a goroutine you start with ", inlineCode("go"), ". Like in any Go program, it will stop the "+
					"whole server. Work started with ", inlineCode("hlive.Async"), " is protected.",
			),
		),

		l.T("h3", l.Attrs{"id": "session-context"}, "The Session's Context"),
		l.T("p",
			"The context passed to your handlers, and to ", inlineCode("Mount"), ", is cancelled when the session ends. Use it to stop "+
				"any goroutines you start for the page. The one from ", inlineCode("Mount"), " is also cancelled when that ",
			l.T("a", l.Attrs{"href": "#unmount"}, "component leaves the page"), ". If you have work that must finish after the user has gone, give it a context of its own, "+
				"with ", inlineCode("context.WithoutCancel"), " for example.",
		),

		l.T("h3", l.Attrs{"id": "ending-a-session"}, "Ending a Session"),
		l.T("p",
			"When the browser disconnects, the session is kept for a short time so that it can ",
			l.T("a", l.Attrs{"href": "#reconnecting"}, "reconnect"), ". If it doesn't, the session is ended. The "+
				"default is 5 seconds, and you can change it with ", inlineCode("DisconnectTimeout"), " on the ",
			l.T("a", l.Attrs{"href": "#pagesessionstore"}, "PageSessionStore"), ". You can also end a session yourself with the store's ",
			inlineCode("Delete"), " function. It then happens in this order:",
		),
		l.T("ol",
			l.T("li", "The session's context is cancelled, to stop your handlers and goroutines."),
			l.T("li", "If an event handler is running, we wait for it to finish."),
			l.T("li", inlineCode("Unmount"), " is called on each component that's still on the page."),
			l.T("li", "The page's ", inlineCode("HookCloseAdd"), " hooks are called, and then its ", inlineCode("HookUnmountAdd"), " hooks."),
		),
		l.T("p",
			"Each session cleans up after itself, so a slow ", inlineCode("Unmount"), " doesn't hold up any others. After a panic, cleanup "+
				"starts straight away.",
		),
		l.T("div", l.Class("warning-box"),
			l.T("p",
				"If a handler ignores its context and never finishes, ", inlineCode("Unmount"), " is never called. Pass the context on to "+
					"anything that could wait, such as a database query.",
			),
		),
	)
}

// conceptAsyncAndDo is the Concepts section on slow work and changing a page from outside its loop.
func conceptAsyncAndDo() *l.Tag {
	return l.T("section", l.Class("content-section"), l.Attrs{"id": "async-and-do"},
		l.T("h2", "Async and Do"),
		l.T("p",
			"These are for when an event handler isn't the right place to do the work. ", inlineCode("Async"), " is for slow work, and ",
			inlineCode("Do"), " is for changing a page from outside of its ", l.T("a", l.Attrs{"href": "#session-loop"}, "session loop"),
			". To see them both running, try the ", l.T("a", l.Attrs{"href": "/examples/background-work"}, "Background Work example"), ".",
		),

		l.T("h3", l.Attrs{"id": "async"}, "Async"),
		l.T("p",
			inlineCode("hlive.Async"), " takes two functions. The first does the slow work in a new goroutine, so the page keeps working. "+
				"The second is given what the first returned. It runs on the session loop, so that's where you change the page. The page is "+
				"rendered when it finishes.",
		),
		highlightBlock("go", `Button("Load", l.On("click", func(ctx context.Context, _ l.Event) {
	// Rendered when this handler returns
	status.Set("Loading...")

	l.Async(ctx,
		// Runs in the background, don't change the page here
		func(ctx context.Context) ([]Story, error) {
			ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
			defer cancel()

			return db.Stories(ctx)
		},
		// Runs on the session loop, change the page here
		func(_ context.Context, stories []Story, err error) {
			if err != nil {
				status.Set("Sorry, we couldn't load the stories")

				return
			}

			status.Set(fmt.Sprintf("Found %d stories", len(stories)))
		},
	)
}))`),
		l.T("ul",
			l.T("li", "If the user leaves, the context given to the first function is cancelled and the second function is never run."),
			l.T("li", "A panic in the first function is logged, and passed to the second as an ", inlineCode("hlive.ErrAsyncPanic"), " error. The session carries on."),
			l.T("li", "The second function is like an event handler. If it's slow it holds up the page, and if it panics the session ends."),
			l.T("li",
				"The user can click again while the work is running. If that's a problem, disable the button with ",
				l.T("a", l.Attrs{"href": "/hlivekit/preempt-disable"}, "Preempt Disable"), ", or ignore the click.",
			),
		),

		l.T("h3", l.Attrs{"id": "do"}, "Do"),
		l.T("p",
			inlineCode("hlive.Do"), " runs a function on the session loop, and then renders the page. Use it to change a page from your own "+
				"goroutine, or from another user's session. It never runs at the same time as one of the page's event handlers.",
		),
		highlightBlock("go", `clock.SetMount(func(ctx context.Context) {
	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done(): // The clock was removed, or the user has gone
				return
			case now := <-ticker.C:
				l.Do(ctx, func(context.Context) {
					text.Set(now.Format(time.TimeOnly))
				})
			}
		}
	}()
})`),
		l.T("ul",
			l.T("li", inlineCode("Do"), " doesn't wait for your function to run. If you call it in an event handler, your function is run after the handler has finished."),
			l.T("li", "Functions are run in the order they were added. If several are waiting they share a single render."),
			l.T("li", "The context decides which session is used. To change another user's page, keep the context from that page's ", inlineCode("Mount"), "."),
			l.T("li", "If the session has ended, your function is never run."),
		),
		l.T("div", l.Class("note-box"),
			l.T("p",
				l.T("strong", "Large pages: "), inlineCode("Do"), " and ", inlineCode("Async"), " render the whole page. If you have a very large "+
					"page that changes often, like our ", l.T("a", l.Attrs{"href": "/demos/clickers"}, "10,000 Clickers"), " demo, a ",
				l.T("a", l.Attrs{"href": "#local-render-concept"}, "Local Render"), " is cheaper.",
			),
		),
	)
}
