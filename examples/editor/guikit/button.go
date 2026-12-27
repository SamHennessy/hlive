package guikit

import "github.com/SamHennessy/hlive"

func Button() *ButtonTag {
	return &ButtonTag{
		c: hlive.NewComponentMountable("button", hlive.Attrs{"type": "submit"}, hlive.Class("btn")),
	}
}

type ButtonTag struct {
	c *hlive.ComponentMountable
}

func (c *ButtonTag) GetTagger() hlive.Tagger {
	return c.c
}

func (c *ButtonTag) Class(class string) *ButtonTag {
	c.c.Add(hlive.Class(class))

	return c
}

func (c *ButtonTag) OnClick(handler hlive.EventHandler) *ButtonTag {
	c.c.Add(hlive.On("click", handler))

	return c
}

func (c *ButtonTag) Add(elements ...any) *ButtonTag {
	c.c.Add(elements...)

	return c
}

func (c *ButtonTag) Lg(elements ...any) *ButtonTag {
	return c.Class("btn-lg")
}

func (c *ButtonTag) Sm(elements ...any) *ButtonTag {
	return c.Class("btn-sm")
}

func (c *ButtonTag) Xs(elements ...any) *ButtonTag {
	return c.Class("btn-xs")
}
