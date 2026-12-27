package guikit

import "github.com/SamHennessy/hlive"

func P() *PTag {
	return &PTag{
		c: hlive.NewComponentMountable("p"),
	}
}

type PTag struct {
	c *hlive.ComponentMountable
}

func (c *PTag) GetTagger() hlive.Tagger {
	return c.c
}

func (c *PTag) Class(class string) *PTag {
	c.c.Add(hlive.Class(class))

	return c
}

func (c *PTag) Add(elements ...any) *PTag {
	c.c.Add(elements...)

	return c
}

func Div() *DivTag {
	return &DivTag{
		c: hlive.NewComponentMountable("div"),
	}
}

type DivTag struct {
	c *hlive.ComponentMountable
}

func (c *DivTag) GetTagger() hlive.Tagger {
	return c.c
}

func (c *DivTag) Class(class string) *DivTag {
	c.c.Add(hlive.Class(class))

	return c
}

func (c *DivTag) ClassBool(class string, enable bool) *DivTag {
	c.c.Add(hlive.ClassBool{class: enable})

	return c
}

func (c *DivTag) HiddenToggle(enable bool) *DivTag {
	c.c.Add(hlive.ClassBool{"hidden": enable})

	return c
}

func (c *DivTag) Show() *DivTag {
	return c.HiddenToggle(false)
}

func (c *DivTag) Hide() *DivTag {
	return c.HiddenToggle(true)
}

func (c *DivTag) OnClick(handler hlive.EventHandler) *DivTag {
	c.c.Add(hlive.On("click", handler))

	return c
}

func (c *DivTag) Add(elements ...any) *DivTag {
	c.c.Add(elements...)

	return c
}

func (c *DivTag) Style(style hlive.Style) *DivTag {
	c.c.Add(style)

	return c
}
