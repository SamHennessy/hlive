package hlive

import (
	"context"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
)

var (
	// Used to give each page a number
	lastPageNumber atomic.Uint64
	// Number of the last component ID that's safe to use on any page
	lastSharedID atomic.Uint64
	// Held while giving a component an ID, as it could be on more than one page
	componentIDMu sync.Mutex
)

// idOwner is a component that knows which page its ID is for. That's anything with a Component in it.
type idOwner interface {
	idAndOwner() (string, uint64)
	prepareID(owner uint64, renew bool)
}

// pageComponents keeps track of the components that are on a page, so that we know when one has been removed.
type pageComponents struct {
	// When the page has a session, how long that will last. Otherwise, it returns nil.
	session func() context.Context
	// Which page this is, zero if we don't belong to one
	number uint64

	mu     sync.Mutex
	lastID uint64
	order  uint64
	// Changes at the start of each render
	render uint64
	list   map[string]*pageComponent
	// The same as list, but by component as an ID can change
	byComp map[UniqueTagger]*pageComponent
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
	return &pageComponents{
		session: session,
		list:    map[string]*pageComponent{},
		byComp:  map[UniqueTagger]*pageComponent{},
	}
}

// count is the number of components that are on the page.
func (pc *pageComponents) count() int {
	pc.mu.Lock()
	defer pc.mu.Unlock()

	return len(pc.list)
}

func (pc *pageComponents) startRender() {
	pc.mu.Lock()
	pc.render++
	pc.mu.Unlock()
}

// setID gives a component an ID, if it doesn't have one that we can use.
//
// Each page numbers its own components, so that the IDs are the same each time that a page is made. If a component is also on
// another page then its ID could be the same as one of ours. It's given a new one, that no page will use for anything else.
func (pc *pageComponents) setID(comp UniqueTagger) string {
	pc.mu.Lock()
	defer pc.mu.Unlock()

	return pc.setIDLocked(comp)
}

func (pc *pageComponents) setIDLocked(comp UniqueTagger) string {
	owned, ok := comp.(idOwner)
	if !ok {
		id := comp.GetID()
		if id == "" {
			id = pc.nextID()
			comp.SetID(id)
		}

		return id
	}

	if id, owner := owned.idAndOwner(); id != "" && pc.canUseID(owner) {
		return id
	}

	componentIDMu.Lock()
	defer componentIDMu.Unlock()

	// Another page could have just done this
	id, owner := owned.idAndOwner()

	switch {
	case id == "":
		id = pc.nextID()
		owned.prepareID(pc.number, false)
		comp.SetID(id)
	case !pc.canUseID(owner):
		// Only once for each component, as the new ID can be used on any page
		LoggerDev.Warn("component is on more than one page: they share its state, but only the page that an event came from is"+
			" rendered. Make a new component for each page, and share the data instead", "name", comp.GetName(), "id", id)

		id = nextSharedID()
		owned.prepareID(0, true)
		comp.SetID(id)
	}

	return id
}

func (pc *pageComponents) canUseID(owner uint64) bool {
	return owner == 0 || pc.number == 0 || owner == pc.number
}

// nextID must be called with mu locked.
func (pc *pageComponents) nextID() string {
	if pc.number == 0 {
		return nextSharedID()
	}

	pc.lastID++

	return strconv.FormatUint(pc.lastID, base10)
}

// nextSharedID has a prefix so that it's never the same as an ID from a page.
func nextSharedID() string {
	return "s" + strconv.FormatUint(lastSharedID.Add(1), base10)
}

// changedID is true if a component that's on the page has a different ID to the one that the browser has. That happens when
// it's added to another page.
func (pc *pageComponents) changedID(comp UniqueTagger) bool {
	pc.mu.Lock()
	defer pc.mu.Unlock()

	item := pc.find(comp)

	return item != nil && item.id != comp.GetID()
}

// find must be called with mu locked.
func (pc *pageComponents) find(comp UniqueTagger) *pageComponent {
	// Using some types as a key would panic, a struct that has a slice in it for example
	if !reflect.ValueOf(comp).Comparable() {
		return nil
	}

	return pc.byComp[comp]
}

// seen records that a component is in the current render. It returns true if it wasn't on the page before.
func (pc *pageComponents) seen(comp UniqueTagger) (*pageComponent, bool) {
	pc.mu.Lock()
	defer pc.mu.Unlock()

	id := pc.setIDLocked(comp)

	item, exists := pc.list[id]
	if !exists {
		if item = pc.find(comp); item != nil {
			// It's only the ID that's new, so don't mount it again
			delete(pc.list, item.id)
			item.id, exists = id, true
		} else {
			pc.order++
			item = &pageComponent{id: id, comp: comp, order: pc.order}

			if reflect.ValueOf(comp).Comparable() {
				pc.byComp[comp] = item
			}
		}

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
// The context of the render could be canceled long before that.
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

// currentBindings returns what setBindings was last given, and false if that was for a different cache. The list is never
// changed, only replaced.
func (pc *pageComponents) currentBindings(item *pageComponent, cache *sync.Map) ([]*EventBinding, bool) {
	pc.mu.Lock()
	defer pc.mu.Unlock()

	return item.bindings, item.bindingCache == cache
}

// setBindings updates the cache that's used to find the event handlers.
func (pc *pageComponents) setBindings(item *pageComponent, cache *sync.Map, bindings []*EventBinding) {
	pc.mu.Lock()
	defer pc.mu.Unlock()

	if item.bindingCache == cache && slices.Equal(item.bindings, bindings) {
		return
	}

	// A page finds them using its components, see binding
	if cache == nil {
		item.bindings = bindings

		return
	}

	for i := range bindings {
		cache.Store(bindings[i].ID, bindings[i])
	}

	for i := range item.bindings {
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

// binding returns the event binding with an ID, if it belongs to a component that's on the page. This is instead of a map of
// every binding, which is a lot of memory for a page with many components.
func (pc *pageComponents) binding(id string) *EventBinding {
	pc.mu.Lock()
	defer pc.mu.Unlock()

	item, i := pc.findBinding(id)
	if item == nil {
		return nil
	}

	return item.bindings[i]
}

// removeBinding stops binding from finding one, until its component gives it to setBindings again.
func (pc *pageComponents) removeBinding(id string) {
	pc.mu.Lock()
	defer pc.mu.Unlock()

	if item, i := pc.findBinding(id); item != nil {
		// A new list, as the old one can be in use
		item.bindings = slices.Delete(slices.Clone(item.bindings), i, i+1)
	}
}

// findBinding must be called with mu locked. It returns the component, and the position of the binding in its list.
func (pc *pageComponents) findBinding(id string) (*pageComponent, int) {
	match := func(binding *EventBinding) bool { return binding.ID == id }

	// The ID of a binding starts with the ID of its component, see Component.bindingAttrValue
	if end := strings.LastIndexByte(id, '-'); end > 0 {
		if item := pc.list[id[:end]]; item != nil {
			if i := slices.IndexFunc(item.bindings, match); i >= 0 {
				return item, i
			}
		}
	}

	// Unless it was given one by something else
	for _, item := range pc.list {
		if i := slices.IndexFunc(item.bindings, match); i >= 0 {
			return item, i
		}
	}

	return nil, -1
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

		if pc.find(item.comp) == item {
			delete(pc.byComp, item.comp)
		}

		// Do this now, so that an event that's already on its way from the browser is ignored
		for i := 0; i < len(item.bindings) && item.bindingCache != nil; i++ {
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
		for i := range list {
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
	// There may be things to save, even if what asked for the render has been canceled
	ctx = context.WithoutCancel(ctx)

	for i := range items {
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
