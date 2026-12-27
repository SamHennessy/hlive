package guikit

import (
	"context"

	"github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivekit"
)

type TabTag struct {
	c *hlive.ComponentMountable
}

func Tab() *TabTag {
	return &TabTag{
		c: hlive.NewComponentMountable("a", hlive.Class("tab")),
	}
}

func (c *TabTag) GetTagger() hlive.Tagger {
	return c.c
}

func (c *TabTag) Add(elements ...any) *TabTag {
	c.c.Add(elements...)

	return c
}

func (c *TabTag) OnClick(handler hlive.EventHandler) *TabTag {
	c.c.Add(hlive.On("click", handler))

	return c
}

func (c *TabTag) Active() *TabTag {
	c.c.Add(hlive.Class("tab-active"))

	return c
}

type TabListTag struct {
	c    *hlivekit.ComponentList
	tabs []*TabTag
}

func TabList() *TabListTag {
	return &TabListTag{
		c: hlivekit.List("div", hlive.Class("tabs"), hlive.Attrs{"role": "tablist"}),
	}
}

func (c *TabListTag) GetTagger() hlive.Tagger {
	return c.c
}

func (c *TabListTag) AddTabs(tabs ...*TabTag) *TabListTag {
	c.tabs = append(c.tabs, tabs...)

	for i := 0; i < len(tabs); i++ {
		// pin
		tab := tabs[i]
		tab.OnClick(func(_ context.Context, _ hlive.Event) {
			c.SetActive(tab)
		})
		c.c.AddItems(tab.c)
	}

	return c
}

func (c *TabListTag) Class(class string) *TabListTag {
	c.c.Add(hlive.Class(class))

	return c
}

func (c *TabListTag) SetActive(tab *TabTag) *TabListTag {
	for i := 0; i < len(c.tabs); i++ {
		c.tabs[i].c.Add(hlive.ClassBool{"tab-active": c.tabs[i] == tab})
	}

	return c
}

func (c *TabListTag) Boxed() *TabListTag {
	c.c.Add(hlive.Class("tabs-boxed"))

	return c
}

func (c *TabListTag) Bordered() *TabListTag {
	c.c.Add(hlive.Class("tabs-bordered"))

	return c
}

func (c *TabListTag) Lifted() *TabListTag {
	c.c.Add(hlive.Class("tabs-lifted"))

	return c
}

func (c *TabListTag) XS() *TabListTag {
	c.c.Add(hlive.Class("tabs-xs"))

	return c
}

func (c *TabListTag) SM() *TabListTag {
	c.c.Add(hlive.Class("tabs-sm"))

	return c
}

func (c *TabListTag) MD() *TabListTag {
	c.c.Add(hlive.Class("tabs-md"))

	return c
}

func (c *TabListTag) LG() *TabListTag {
	c.c.Add(hlive.Class("tabs-lg"))

	return c
}
