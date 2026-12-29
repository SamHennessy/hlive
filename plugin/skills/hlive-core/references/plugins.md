# Using your own JavaScript

Check `hlivekit` first. To make your own, implement `l.AttributePluginer`: an attribute
that adds its script to the page the first time it's used.

```go
type busyAttribute struct {
    *l.Attribute
    added bool
}

func Busy() l.Attributer { return &busyAttribute{Attribute: l.NewAttribute("data-busy", "")} }

// Called when making the HTML
func (a *busyAttribute) InitializeSSR(page *l.Page) {
    a.added = true
    page.DOM().Head().Add(l.T("script", l.HTML(busyJS)))
}

// Called for a connected browser, the script could already be in the HTML
func (a *busyAttribute) Initialize(page *l.Page) {
    if !a.added {
        page.DOM().Head().Add(l.T("script", l.HTML(busyJS)))
    }
}
```

The script registers functions in HLive's hooks, which are JavaScript `Map`s:
`hlive.beforeSendEvent.set("busy", (e, msg) => { ...; return msg })`,
`beforeProcessMessage` (each line from the server, return it), and `afterMessage`. Set
`msg.e` to an object of strings to get it in `Event.Extra`.

**Preempt pattern:** use `beforeSendEvent` to change the browser before the event is
sent, so the user doesn't wait for the server. HLive doesn't know about that change, so
**make the same one in the handler**, or undoing it later sends nothing.
`hlivekit.PreemptDisableOn` works this way.
