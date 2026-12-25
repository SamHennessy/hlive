package hlive

import (
	"context"
)

// Mounter wants to be notified when it's added to a page.
type Mounter interface {
	UniqueTagger
	// Mount is called when a component is first rendered for a connected browser. If it's removed from the page, and later
	// added back, it's called again. The context is cancelled when the component is removed, or the session ends.
	Mount(ctx context.Context)
}

// Unmounter wants to be notified when it's no longer on a page.
type Unmounter interface {
	UniqueTagger
	// Unmount is called once for each time that the component is mounted. That's after the render that removed it from the
	// page, or when the page is closed. The context hasn't been cancelled, even if the session has ended.
	Unmount(ctx context.Context)
}

// Teardowner can be told that it won't be used again, so that anything that has a reference to it can let go. You don't need
// to do this for Mount, Unmount, or event bindings, the Page does that when a component is no longer on it.
type Teardowner interface {
	UniqueTagger
	// AddTeardown adds a teardown function
	AddTeardown(teardown func())
	// Teardown call the set teardown function passed in SetTeardown
	Teardown()
}

type ComponentMountable struct {
	*Component

	mountFunc   func(ctx context.Context)
	unmountFunc func(ctx context.Context)
	teardowns   []func()
}

// CM is a shortcut for NewComponentMountable
func CM(name string, elements ...any) *ComponentMountable {
	return NewComponentMountable(name, elements...)
}

func NewComponentMountable(name string, elements ...any) *ComponentMountable {
	return &ComponentMountable{
		Component: NewComponent(name, elements...),
	}
}

func (c *ComponentMountable) Mount(ctx context.Context) {
	if c == nil {
		return
	}

	c.mu.RLock()
	f := c.mountFunc
	c.mu.RUnlock()

	if f != nil {
		f(ctx)
	}
}

func (c *ComponentMountable) Unmount(ctx context.Context) {
	if c == nil {
		return
	}

	c.mu.RLock()
	f := c.unmountFunc
	c.mu.RUnlock()

	if f != nil {
		f(ctx)
	}
}

func (c *ComponentMountable) SetMount(mount func(ctx context.Context)) {
	c.mu.Lock()
	c.mountFunc = mount
	c.mu.Unlock()
}

func (c *ComponentMountable) SetUnmount(unmount func(ctx context.Context)) {
	c.mu.Lock()
	c.unmountFunc = unmount
	c.mu.Unlock()
}

func (c *ComponentMountable) AddTeardown(teardown func()) {
	c.mu.Lock()
	c.teardowns = append(c.teardowns, teardown)
	c.mu.Unlock()
}

func (c *ComponentMountable) Teardown() {
	c.mu.RLock()
	teardowns := c.teardowns
	c.mu.RUnlock()

	for i := 0; i < len(teardowns); i++ {
		teardowns[i]()
	}
}

// WM is a shortcut for WrapMountable.
func WM(tag *Tag, elements ...any) *ComponentMountable {
	return WrapMountable(tag, elements...)
}

// WrapMountable takes a Tag and creates a Component with it.
func WrapMountable(tag *Tag, elements ...any) *ComponentMountable {
	return &ComponentMountable{
		Component: Wrap(tag, elements),
	}
}
