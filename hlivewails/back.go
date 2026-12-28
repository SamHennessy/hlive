package hlivewails

import (
	_ "embed"

	"github.com/SamHennessy/hlive"
)

const BackAttributeName = "data-hlivewails-back"

//go:embed back.js
var backJavaScript []byte

// Back makes Android's back button, or gesture, click an element. Add it to the button that closes something that's on
// top of the page, such as the cancel button of a sheet. It only applies while the element is on the page. If there's
// more than one, it's the last one in the page that's clicked.
//
// Without it, going back leaves the app. It does nothing on iOS, which has no back button.
//
//	l.C("button", hlivewails.Back(), l.On("click", closeSheet), "Cancel")
func Back() hlive.Attributer {
	return &backAttribute{Attribute: hlive.NewAttribute(BackAttributeName, "")}
}

type backAttribute struct {
	*hlive.Attribute

	rendered bool
}

func (a *backAttribute) Initialize(page *hlive.Page) {
	if !a.rendered {
		a.InitializeSSR(page)
	}
}

func (a *backAttribute) InitializeSSR(page *hlive.Page) {
	a.rendered = true
	page.DOM().Head().Add(hlive.T("script", hlive.HTML(backJavaScript)))
}
