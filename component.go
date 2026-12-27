package hlive

import (
	"slices"
	"strconv"
	"strings"
)

// Componenter builds on UniqueTagger and adds the ability to handle events.
type Componenter interface {
	UniqueTagger
	// GetEventBinding returns a binding by its id
	GetEventBinding(id string) *EventBinding
	// GetEventBindings returns all event bindings for this tag
	GetEventBindings() []*EventBinding
	// RemoveEventBinding remove an event binding from this component
	RemoveEventBinding(id string)
	// IsAutoRender indicates if the page should rerender after an event binding on this tag is called
	IsAutoRender() bool
}

// Component is the default implementation of Componenter.
type Component struct {
	*Tag

	AutoRender bool
	id         string
	bindingID  uint32
	bindings   []*EventBinding
	// The page that gave us our ID, zero if it's one that's safe to use on any page
	idOwner uint64
	// For the next call to SetID, see prepareID
	nextOwner uint64
	renewing  bool
}

// C is a shortcut for NewComponent.
//
// NewComponent is a constructor for Component.
//
// You can add zero or many Attributes and Tags
func C(name string, elements ...any) *Component {
	return NewComponent(name, elements...)
}

// NewComponent is a constructor for Component.
//
// You can add zero or many Attributes and Tags.
func NewComponent(name string, elements ...any) *Component {
	c := &Component{
		Tag:        T(name),
		AutoRender: true,
	}

	c.Add(elements...)

	return c
}

// W is a shortcut for Wrap.
//
// Wrap takes a Tag and creates a Component with it.
func W(tag *Tag, elements ...any) *Component {
	return Wrap(tag, elements...)
}

// Wrap takes a Tag and creates a Component with it.
func Wrap(tag *Tag, elements ...any) *Component {
	c := &Component{
		Tag:        tag,
		AutoRender: true,
	}

	c.Add(elements...)

	return c
}

// GetID returns this component's unique ID
func (c *Component) GetID() string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return c.id
}

// SetID component's unique ID
func (c *Component) SetID(id string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.id = id
	c.idOwner, c.nextOwner = c.nextOwner, 0
	c.addAttributes(NewAttribute(AttrID, id))

	if c.renewing {
		c.renewing = false
		// Their IDs start with ours. Use copies, as the other page is still using these.
		bindings := make([]*EventBinding, len(c.bindings))
		for i := range c.bindings {
			binding := *c.bindings[i]
			binding.ID = ""
			bindings[i] = &binding
		}

		c.bindings = bindings
	}

	if value := c.bindingAttrValue(); value != "" {
		c.addAttributes(NewAttribute(AttrOn, value))
	}
}

// idAndOwner returns the ID, and the page that it's for.
func (c *Component) idAndOwner() (string, uint64) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return c.id, c.idOwner
}

// prepareID is called before SetID, to say which page the ID is for. When it's renewed the event bindings also get new IDs.
func (c *Component) prepareID(owner uint64, renew bool) {
	c.mu.Lock()
	c.nextOwner, c.renewing = owner, renew
	c.mu.Unlock()
}

func (c *Component) bindingAttrValue() string {
	// Enough for most, "c12-1|click," for example
	const sizeGuess = 16

	var value strings.Builder

	value.Grow(len(c.bindings) * sizeGuess)

	for i := range c.bindings {
		if c.bindings[i].ID == "" {
			c.bindingID++
			c.bindings[i].ID = c.id + "-" + strconv.FormatUint(uint64(c.bindingID), 10)
		}

		if i != 0 {
			value.WriteByte(',')
		}

		value.WriteString(c.bindings[i].ID)
		value.WriteByte('|')
		value.WriteString(c.bindings[i].Name)
	}

	return value.String()
}

// IsAutoRender indicates if this component should trigger "Auto Render"
func (c *Component) IsAutoRender() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return c.AutoRender
}

// GetEventBinding will return an EventBinding that exists directly on this element, it doesn't check its children.
// Returns nil is not found.
func (c *Component) GetEventBinding(id string) *EventBinding {
	c.mu.RLock()
	defer c.mu.RUnlock()

	for i := range c.bindings {
		if c.bindings[i].ID == id {
			return c.bindings[i]
		}
	}

	return nil
}

// GetEventBindings returns all EventBindings for this component, not it's children.
func (c *Component) GetEventBindings() []*EventBinding {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return append([]*EventBinding{}, c.bindings...)
}

// sameBindings checks the bindings without the copy that GetEventBindings makes.
func (c *Component) sameBindings(list []*EventBinding) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return slices.Equal(c.bindings, list)
}

// plainComponent returns the component if it's one of our own types. Anything else could have its own version of
// GetEventBindings.
func plainComponent(comp Componenter) *Component {
	switch v := comp.(type) {
	case *Component:
		return v
	case *ComponentMountable:
		return v.Component
	}

	return nil
}

// RemoveEventBinding removes an EventBinding that matches the passed ID.
//
// No error if the passed id doesn't match an EventBinding.
// It doesn't check its children.
func (c *Component) RemoveEventBinding(id string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	var newList []*EventBinding
	for i := range c.bindings {
		if c.bindings[i].ID == id {
			continue
		}

		newList = append(newList, c.bindings[i])
	}
	c.bindings = newList

	// Reset attribute
	if value := c.bindingAttrValue(); value == "" {
		c.removeAttributes(AttrOn)
	} else {
		c.addAttributes(NewAttribute(AttrOn, value))
	}
}

// Add an element to this Component.
//
// This is an easy way to add anything.
func (c *Component) Add(elements ...any) {
	if c.IsNil() {
		return
	}

	for i := range elements {
		switch v := elements[i].(type) {
		// NoneNodeElements
		case []any:
			for j := range v {
				c.Add(v[j])
			}
		// It could have event bindings, a NodeGroup can't
		case *ElementGroup:
			c.Add(v.elements()...)
		case *EventBinding:
			if v == nil {
				continue
			}

			c.mu.Lock()
			c.on(v)
			c.mu.Unlock()
		default:
			c.Tag.Add(v)
		}
	}
}

func (c *Component) on(binding *EventBinding) {
	binding.Component = c
	c.bindings = append(c.bindings, binding)

	// See Component.SetID
	if c.id == "" {
		return
	}

	if value := c.bindingAttrValue(); value != "" {
		c.addAttributes(NewAttribute(AttrOn, value))
	}
}
