package hlivekit

import (
	"context"
	_ "embed"

	l "github.com/SamHennessy/hlive"
)

const (
	PreemptDisableAttributeName = "data-hlive-pre-disable"
)

//go:embed preemptDisableOnClick.js
var PreemptDisableOnClickJavaScript []byte

// PreemptDisableOn disables the element in the browser as soon as the event happens, without waiting for the server.
// If the binding is a Once, then the element is also only disabled once.
func PreemptDisableOn(eb *l.EventBinding) *l.ElementGroup {
	sourceAttr := &PreemptDisableAttribute{
		Attribute: l.NewAttribute(PreemptDisableAttributeName, eb.Name),
	}

	ogHandler := eb.Handler

	eb.Handler = func(ctx context.Context, e l.Event) {
		// Update the Browser DOM with what we've done client first
		if sourceAttr.page != nil {
			if browserTag := sourceAttr.page.GetBrowserNodeByID(e.Binding.Component.GetID()); browserTag != nil {
				browserTag.Add(l.Attrs{"disabled": ""})
			}
		}
		// Update the Page DOM
		if adder, ok := e.Binding.Component.(l.Adder); ok {
			adder.Add(l.Attrs{"disabled": ""})
		} else {
			l.LoggerDev.Error("PreemptDisableOn: bound Component must be an Adder")
		}

		// Call original handler
		if ogHandler != nil {
			ogHandler(ctx, e)
		}

		// The handler can change this. We won't get another event, so if it's enabled again the browser has to leave it alone.
		if adder, ok := e.Binding.Component.(l.Adder); ok && e.Binding.Once {
			adder.Add(l.AttrsOff{PreemptDisableAttributeName})
		}
	}

	return l.E(eb, sourceAttr)
}

type PreemptDisableAttribute struct {
	*l.Attribute

	page     *l.Page
	rendered bool
}

func (a *PreemptDisableAttribute) Initialize(page *l.Page) {
	if a.rendered {
		return
	}

	a.page = page
	page.DOM().Head().Add(l.T("script", l.HTML(PreemptDisableOnClickJavaScript)))
}

func (a *PreemptDisableAttribute) InitializeSSR(page *l.Page) {
	a.rendered = true
	a.page = page
	page.DOM().Head().Add(l.T("script", l.HTML(PreemptDisableOnClickJavaScript)))
}
