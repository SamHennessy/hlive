package hlivekit

import (
	_ "embed"
	"strconv"
	"sync/atomic"

	l "github.com/SamHennessy/hlive"
)

const ResetFieldAttributeName = "data-hlive-reset-field"

//go:embed resetField.js
var ResetFieldJavaScript []byte

// Each reset needs a different value, so that the browser knows it's a new one
var lastResetField atomic.Uint64

// ResetField makes an input, textarea, or select show what the server has for it, replacing what the user has entered.
//
// Without it, setting a field to the value that the server already has does nothing. For example, clearing an input that was
// empty until the user typed something in it. Use it with the value you want:
//
//	input.Add(l.Attrs{"value": ""}, hlivekit.ResetField())
//
// It happens once each time it's added. Do that in an event handler, not when creating the page, or it will remove what the
// user entered while the page was loading. The browser doesn't send an event for the change.
func ResetField() l.Attributer {
	return &ResetFieldAttribute{
		Attribute: l.NewAttribute(ResetFieldAttributeName, strconv.FormatUint(lastResetField.Add(1), 10)),
	}
}

type ResetFieldAttribute struct {
	*l.Attribute

	rendered bool
}

func (a *ResetFieldAttribute) Initialize(page *l.Page) {
	if a.rendered {
		return
	}

	page.DOM().Head().Add(l.T("script", l.HTML(ResetFieldJavaScript)))
}

func (a *ResetFieldAttribute) InitializeSSR(page *l.Page) {
	a.rendered = true
	page.DOM().Head().Add(l.T("script", l.HTML(ResetFieldJavaScript)))
}
