package hlive

import (
	"context"
	"slices"
	"sort"
	"strconv"
	"sync"
)

// pageComponents keeps track of the components that are on a page, so that we know when one has been removed.
type pageComponents struct {
	// When the page has a session, how long that will last. Otherwise, it returns nil.
	session func() context.Context

	mu     sync.Mutex
	lastID uint64
	order  uint64
	// Changes at the start of each render
	render uint64
	list   map[string]*pageComponent
	// There could be a render running when the page is closed, nothing would unmount what that mounts
	closed bool
}

type pageComponent struct {
	id   string
	comp UniqueTagger
	// Components are unmounted in the opposite order to how they were mounted, so children are before their parents
	order uint64
	// The last render that it was in
	render uint64
	// Nil if it doesn't have a Mount function
	cancel context.CancelFunc

	bindingCache *sync.Map
	bindings     []*EventBinding
}

func newPageComponents(session func() context.Context) *pageComponents {
	return &pageComponents{session: session, list: map[string]*pageComponent{}}
}

func (pc *pageComponents) startRender() {
	pc.mu.Lock()
	pc.render++
	pc.mu.Unlock()
}

// setID gives a component an ID, if it doesn't have one.
func (pc *pageComponents) setID(comp UniqueTagger) string {
	pc.mu.Lock()
	defer pc.mu.Unlock()

	return pc.setIDLocked(comp)
}

func (pc *pageComponents) setIDLocked(comp UniqueTagger) string {
	id := comp.GetID()
	if id == "" {
		pc.lastID++
		id = strconv.FormatUint(pc.lastID, base10)
		comp.SetID(id)
	}

	return id
}

// seen records that a component is in the current render. It returns true if it wasn't on the page before.
func (pc *pageComponents) seen(comp UniqueTagger) (*pageComponent, bool) {
	pc.mu.Lock()
	defer pc.mu.Unlock()

	id := pc.setIDLocked(comp)

	item, exists := pc.list[id]
	if !exists {
		pc.order++
		item = &pageComponent{id: id, comp: comp, order: pc.order}
		pc.list[id] = item
	}

	item.render = pc.render

	return item, !exists
}

// mount calls Mount. Must not be called with mu locked, as Mount can do anything.
func (pc *pageComponents) mount(ctx context.Context, item *pageComponent) {
	mounter, ok := item.comp.(Mounter)
	if !ok {
		return
	}

	ctx, cancel := pc.mountContext(ctx)

	pc.mu.Lock()
	closed := pc.closed
	item.cancel = cancel
	pc.mu.Unlock()

	if closed {
		cancel()

		return
	}

	mounter.Mount(ctx)
}

// mountContext has the values from the context of the render, but it lasts for as long as the component is on the page.
// The context of the render could be cancelled long before that.
func (pc *pageComponents) mountContext(ctx context.Context) (context.Context, context.CancelFunc) {
	session := pc.session()
	if session == nil {
		return context.WithCancel(ctx)
	}

	ctx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	stop := context.AfterFunc(session, cancel)

	return ctx, func() {
		stop()
		cancel()
	}
}

// setBindings updates the cache that's used to find the event handlers.
func (pc *pageComponents) setBindings(item *pageComponent, cache *sync.Map, bindings []*EventBinding) {
	pc.mu.Lock()
	defer pc.mu.Unlock()

	if item.bindingCache == cache && slices.Equal(item.bindings, bindings) {
		return
	}

	for i := 0; i < len(bindings); i++ {
		cache.Store(bindings[i].ID, bindings[i])
	}

	for i := 0; i < len(item.bindings); i++ {
		// They're nearly always the same
		if i < len(bindings) && item.bindings[i] == bindings[i] {
			continue
		}

		removed := true
		for j := 0; j < len(bindings) && removed; j++ {
			removed = item.bindings[i] != bindings[j]
		}

		if removed {
			cache.Delete(item.bindings[i].ID)
		}
	}

	item.bindingCache, item.bindings = cache, bindings
}

// removed takes out, and returns, the components that weren't in the current render of the page.
func (pc *pageComponents) removed() []*pageComponent {
	return pc.takeOut(func(item *pageComponent) bool { return item.render != pc.render })
}

// close takes out, and returns, every component. Nothing will be mounted after this.
func (pc *pageComponents) close() []*pageComponent {
	pc.mu.Lock()
	pc.closed = true
	pc.mu.Unlock()

	return pc.takeOut(func(*pageComponent) bool { return true })
}

func (pc *pageComponents) takeOut(match func(item *pageComponent) bool) []*pageComponent {
	pc.mu.Lock()
	defer pc.mu.Unlock()

	var items []*pageComponent

	for id, item := range pc.list {
		if !match(item) {
			continue
		}

		items = append(items, item)
		delete(pc.list, id)

		// Do this now, so that an event that's already on its way from the browser is ignored
		for i := 0; i < len(item.bindings); i++ {
			item.bindingCache.Delete(item.bindings[i].ID)
		}
	}

	sort.Slice(items, func(i, j int) bool { return items[i].order > items[j].order })

	return items
}

// removedFrom is removed for a render of a single component. The IDs are of the components that were in it before.
func (pc *pageComponents) removedFrom(before map[string]struct{}, page any) []*pageComponent {
	pc.mu.Lock()

	for id := range before {
		if item, exists := pc.list[id]; !exists || item.render == pc.render {
			delete(before, id)
		}
	}

	pc.mu.Unlock()

	if len(before) == 0 {
		return nil
	}

	// It's possible for a component to be on the page more than once
	elsewhere := map[string]struct{}{}
	componentIDs(page, elsewhere)

	return pc.takeOut(func(item *pageComponent) bool {
		_, was := before[item.id]
		_, still := elsewhere[item.id]

		return was && !still
	})
}

// componentIDs adds the IDs of the components in a browser tree to ids.
func componentIDs(tree any, ids map[string]struct{}) {
	switch v := tree.(type) {
	case *NodeGroup:
		list := v.Get()
		for i := 0; i < len(list); i++ {
			componentIDs(list[i], ids)
		}
	case *Tag:
		if id := v.GetAttributeValue(AttrID); id != "" {
			ids[id] = struct{}{}
		}

		componentIDs(v.nodes, ids)
	}
}

// unmount is for components that have been taken out. After a render, it's called with renderMu still locked so that a
// component can't be mounted again before it's been unmounted. As with Mount, a render that's asked for by Unmount is done
// after the current one.
func (p *Page) unmount(ctx context.Context, items []*pageComponent) {
	// There may be things to save, even if what asked for the render has been cancelled
	ctx = context.WithoutCancel(ctx)

	for i := 0; i < len(items); i++ {
		// Stop anything that Mount started
		p.components.mu.Lock()
		cancel := items[i].cancel
		p.components.mu.Unlock()

		if cancel != nil {
			cancel()
		}

		if unmounter, ok := items[i].comp.(Unmounter); ok {
			p.cleanUp("unmount", func() { unmounter.Unmount(ctx) })
		}
	}
}
