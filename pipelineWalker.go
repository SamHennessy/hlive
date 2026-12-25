package hlive

import (
	"context"
	"fmt"
	"io"
	"strings"
	"sync"
)

// walker makes a copy of a tree, for a single run of a Pipeline.
//
// It can be given an old copy, what the browser has. Where nothing has changed it uses that part of the old copy, instead of
// making a new one. That's a lot less work as most renders only change a small part of the page, and the Differ can skip
// anything that's in both. Every value is still read each time, so it doesn't need to be told what's changed.
//
// Nothing is allowed to change a tree after it's been made, apart from Page.renderComponentWS. As that changes a tag, the
// same one must never be in a tree twice.
type walker struct {
	p   *Pipeline
	ctx context.Context //nolint:containedctx // it only lasts for a single run
	w   io.Writer
	// We can't use the old copy if something wants to change the new one
	noReuse bool
	// We can't read the attributes directly if something wants to see each one
	allAttrs bool
	// The nodes that we're in the middle of, to avoid making a new list for each tag
	stack []any
}

// A stack is as long as the widest parts of a page, so it's kept for the next run
var walkerStacks = sync.Pool{New: func() any { return new([]any) }} //nolint:gochecknoglobals // a pool has to be shared

// done must be called when the walker is finished with, it can't be used after that.
func (wk *walker) done() {
	stack := wk.stack[:0]
	clear(stack[:cap(stack)])
	wk.stack = nil

	walkerStacks.Put(&stack)
}

func (p *Pipeline) newWalker(ctx context.Context, w io.Writer) *walker {
	wk := &walker{p: p, ctx: ctx, w: w}

	if stack, ok := walkerStacks.Get().(*[]any); ok {
		wk.stack = *stack
	}

	for _, list := range [][]*PipelineProcessor{p.afterTaggerCache, p.afterAttrCache} {
		for _, processor := range list {
			wk.noReuse = wk.noReuse || !processor.Disabled
		}
	}

	for _, processor := range p.beforeAttrCache {
		wk.allAttrs = wk.allAttrs || !processor.Disabled && !processor.onlyPlugins
	}

	return wk
}

// node copies a single node, or a list of them.
func (wk *walker) node(node, old any) (any, error) {
	if tag, ok := node.(Tagger); ok {
		tag, err := wk.before(tag)
		if tag == nil || err != nil {
			return nil, err
		}

		oldTag, _ := old.(*Tag)
		// Don't return a nil *Tag as an any
		newTag, err := wk.tag(tag, oldTag)
		if err != nil {
			return nil, err
		}

		return newTag, nil
	}

	var kids kidList
	if err := wk.kid(&kids, node); err != nil {
		return nil, err
	}

	list, _ := kids.done()

	switch {
	case len(list) == 0:
		return nil, nil //nolint:nilnil // nothing to show
	case len(list) == 1:
		return list[0], nil
	}

	return &NodeGroup{group: list}, nil
}

// before returns nil if there's nothing to show.
func (wk *walker) before(tag Tagger) (Tagger, error) {
	if tag.IsNil() {
		return nil, nil //nolint:nilnil // nothing to show
	}

	return wk.p.beforeTagger(wk.ctx, wk.w, tag)
}

// tag returns old if it's the same.
func (wk *walker) tag(tag Tagger, old *Tag) (*Tag, error) {
	if wk.noReuse {
		old = nil
	}

	var kids kidList
	if old != nil && old.nodes != nil {
		kids.old = old.nodes.group
	}

	if err := wk.kids(&kids, tag); err != nil {
		return nil, err
	}

	// Do this after the children, so that attributes can be set by GetNodes
	name := strings.ToLower(tag.GetName())
	sameName := old != nil && old.name == name

	var attrs []Attributer

	sameAttrs, known := wk.compareAttrs(tag, old)
	if !known {
		var err error
		if attrs, err = wk.attrs(tag); err != nil {
			return nil, err
		}

		sameAttrs = old != nil && equalAttrs(attrs, old.attributes)
	}

	list, sameKids := kids.done()
	if sameName && sameAttrs && sameKids {
		return old, nil
	}

	newTag := &Tag{name: name, void: isVoidName(name)}

	switch {
	case sameAttrs:
		newTag.attributes = old.attributes
	case known:
		// We only know that they're different
		var err error
		if newTag.attributes, err = wk.attrs(tag); err != nil {
			return nil, err
		}
	default:
		newTag.attributes = attrs
	}

	// They need to be a copy, unless they're from the old tag
	if !sameAttrs {
		if err := wk.cloneAttrs(newTag.attributes); err != nil {
			return nil, err
		}
	}

	if old != nil && sameKids {
		newTag.nodes = old.nodes
	}

	if newTag.nodes == nil {
		newTag.nodes = &NodeGroup{group: list}
	}

	newTag, err := wk.p.afterTagger(wk.ctx, wk.w, newTag)
	if err != nil {
		return newTag, err
	}

	return newTag, nil
}

// kids adds the children of tag.
func (wk *walker) kids(kids *kidList, tag Tagger) error {
	if t := plainTag(tag); t != nil {
		t.mu.RLock()
		nodes := t.nodes
		t.mu.RUnlock()

		return wk.group(kids, nodes)
	}

	return wk.group(kids, tag.GetNodes())
}

func (wk *walker) group(kids *kidList, group *NodeGroup) error {
	if group == nil {
		return nil
	}

	// We can't hold the lock while we use them, as mounting a component could add another one
	start := len(wk.stack)
	wk.stack = group.appendTo(wk.stack)
	end := len(wk.stack)

	defer func() {
		clear(wk.stack[start:end])
		wk.stack = wk.stack[:start]
	}()

	for i := start; i < end; i++ {
		if err := wk.kid(kids, wk.stack[i]); err != nil {
			return err
		}
	}

	return nil
}

func (wk *walker) kid(kids *kidList, node any) error {
	switch v := node.(type) {
	case nil:
		return nil
	// Single Node,
	// Not a Tagger
	case string, HTML,
		int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
		newNode, err := wk.p.onSimpleNode(wk.ctx, wk.w, node)
		if err != nil {
			return err
		}

		kids.add(newNode)

		return nil
	case *HTML:
		if v == nil {
			return nil
		}

		return wk.kid(kids, *v)
	// All Taggers wil be converted to a Tag
	case Tagger:
		tag, err := wk.before(v)
		if tag == nil || err != nil {
			return err
		}

		newTag, err := wk.tag(tag, kids.find(tag))
		if err != nil {
			return err
		}

		kids.add(newTag)

		return nil
	case GetTagger:
		return wk.kid(kids, v.GetTagger())
	//
	// Lists, the following will all eventually be sent to the above simple node or Tagger cases
	//
	case *NodeGroup:
		return wk.group(kids, v)
	case []Componenter:
		return kidSlice(wk, kids, v)
	case []Tagger:
		return kidSlice(wk, kids, v)
	case []UniqueTagger:
		return kidSlice(wk, kids, v)
	case []*Component:
		return kidSlice(wk, kids, v)
	case []*Tag:
		return kidSlice(wk, kids, v)
	default:
		return fmt.Errorf("pileline.walk: node: %#v: %w", v, ErrRenderElement)
	}
}

func kidSlice[T any](wk *walker, kids *kidList, list []T) error {
	for i := range list {
		if err := wk.kid(kids, list[i]); err != nil {
			return err
		}
	}

	return nil
}

// attrs returns the attributes, they aren't a copy.
func (wk *walker) attrs(tag Tagger) ([]Attributer, error) {
	list := tag.GetAttributes()
	attrs := make([]Attributer, 0, len(list))

	for i := range list {
		if _, err := wk.p.beforeAttr(wk.ctx, wk.w, list[i]); err != nil {
			return nil, err
		}

		// The last one wins, if there's more than one with the same name
		hit := false
		for j := 0; j < len(attrs) && !hit; j++ {
			if hit = attrs[j].GetName() == list[i].GetName(); hit {
				attrs[j] = list[i]
			}
		}

		if !hit {
			attrs = append(attrs, list[i])
		}
	}

	return attrs, nil
}

func (wk *walker) cloneAttrs(attrs []Attributer) error {
	for i := range attrs {
		attr, err := wk.p.afterAttr(wk.ctx, wk.w, attrs[i].Clone())
		if err != nil {
			return err
		}

		attrs[i] = attr
	}

	return nil
}

// compareAttrs checks the attributes without making a list of them. It returns false for known if that's not possible.
func (wk *walker) compareAttrs(tag Tagger, old *Tag) (same, known bool) { //nolint:nonamedreturns // they would be easy to mix up
	t := plainTag(tag)
	if t == nil || old == nil || wk.allAttrs {
		return false, false
	}

	t.mu.RLock()
	defer t.mu.RUnlock()

	same = true
	count := len(t.attributes)

	for i := range t.attributes {
		attr, ok := t.attributes[i].(*Attribute)
		// It could be a plugin
		if !ok || attr == nil {
			return false, false
		}

		// These would be replaced by the ones below
		if (attr.name == "class" && len(t.cssOrder) != 0) || (attr.name == "style" && len(t.styleOrder) != 0) {
			return false, false
		}

		same = same && equalAttr(attr, findAttr(old.attributes, attr.name))
	}

	if len(t.cssOrder) != 0 {
		count++
		same = same && t.sameClass(findAttr(old.attributes, "class"))
	}

	if len(t.styleOrder) != 0 {
		count++
		same = same && t.sameStyle(findAttr(old.attributes, "style"))
	}

	return same && count == len(old.attributes), true
}

// sameClass must be called with mu locked. See GetAttributes for the format.
func (t *Tag) sameClass(old Attributer) bool {
	if old == nil || old.IsNoEscapeString() {
		return false
	}

	rest := old.GetValue()

	for i := range t.cssOrder {
		var ok bool

		if i != 0 {
			if rest, ok = strings.CutPrefix(rest, " "); !ok {
				return false
			}
		}

		if rest, ok = strings.CutPrefix(rest, t.cssOrder[i]); !ok {
			return false
		}
	}

	return rest == ""
}

// sameStyle must be called with mu locked. See GetAttributes for the format.
func (t *Tag) sameStyle(old Attributer) bool {
	if old == nil || old.IsNoEscapeString() {
		return false
	}

	rest := old.GetValue()

	for i := range t.styleOrder {
		value := t.styleValues[t.styleOrder[i]]
		if value == nil {
			continue
		}

		for _, part := range [...]string{t.styleOrder[i], ":", value.Get(), ";"} {
			var ok bool
			if rest, ok = strings.CutPrefix(rest, part); !ok {
				return false
			}
		}
	}

	return rest == ""
}

func equalAttr(a, b Attributer) bool {
	return b != nil && a.GetValue() == b.GetValue() && a.IsNoEscapeString() == b.IsNoEscapeString()
}

// equalAttrs ignores the order. Neither list can have the same name twice.
func equalAttrs(a, b []Attributer) bool {
	if len(a) != len(b) {
		return false
	}

	for i := range a {
		if !equalAttr(a[i], findAttr(b, a[i].GetName())) {
			return false
		}
	}

	return true
}

// plainTag returns the tag if it's one of our own types. Anything else could have its own version of the Tagger functions.
func plainTag(tag Tagger) *Tag {
	switch v := tag.(type) {
	case *Tag:
		return v
	case *Component:
		return v.Tag
	case *ComponentMountable:
		return v.Tag
	}

	return nil
}

// kidList collects the new children of a tag. It doesn't make a list until one of them is different to the old children.
type kidList struct {
	old []any
	// How many are the same as the start of old, not used once there's a list
	same int
	list []any
	// Text that hasn't been added yet, as the browser will combine it with any text that's next
	text    string
	hasText bool

	// The old children that can still be used, by component ID. Nil until one isn't in the same place.
	byID map[string]int
}

func (k *kidList) len() int {
	if k.list != nil {
		return len(k.list)
	}

	return k.same
}

func (k *kidList) add(node any) {
	if node == nil {
		return
	}

	if text, ok := node.(string); ok {
		if k.hasText {
			text = k.text + text
		}

		k.text, k.hasText = text, true

		return
	}

	k.addText()

	if k.list == nil && k.same < len(k.old) && sameNode(k.old[k.same], node) {
		k.same++

		return
	}

	k.append(node)
}

func (k *kidList) addText() {
	if !k.hasText {
		return
	}

	text := k.text
	k.text, k.hasText = "", false

	if k.list == nil && k.same < len(k.old) {
		if old, ok := k.old[k.same].(string); ok && old == text {
			k.same++

			return
		}
	}

	k.append(text)
}

func (k *kidList) append(node any) {
	if k.list == nil {
		k.list = make([]any, k.same, max(len(k.old), k.same+1))
		copy(k.list, k.old)
	}

	k.list = append(k.list, node)
}

// done returns the children, and if they're the same as the old ones.
func (k *kidList) done() ([]any, bool) {
	k.addText()

	if k.list != nil {
		return k.list, false
	}

	// Limit the capacity so that it can't be added to
	return k.old[:k.same:k.same], k.same == len(k.old)
}

// find returns the old version of the next child, or nil. It never returns the same one twice.
func (k *kidList) find(tag Tagger) *Tag {
	if len(k.old) == 0 {
		return nil
	}

	id := ""
	if comp, ok := tag.(UniqueTagger); ok {
		id = comp.GetID()
	}

	index := k.len()
	if k.hasText {
		index++
	}

	if index < len(k.old) {
		old, ok := k.old[index].(*Tag)
		// Components don't have an ID the first time, in the page that was sent as HTML
		if ok {
			oldID := kidID(old)
			if oldID == "" || (oldID == id && k.byID == nil) {
				return old
			}
		}
	}

	if id == "" {
		return nil
	}

	if k.byID == nil {
		k.byID = kidIDs(k.old)
		if k.byID == nil {
			k.byID = map[string]int{}
		}

		// These could have been used
		for i := range min(index, len(k.old)) {
			delete(k.byID, kidID(k.old[i]))
		}
	}

	i, ok := k.byID[id]
	if !ok {
		return nil
	}

	delete(k.byID, id)

	old, _ := k.old[i].(*Tag)

	return old
}

func sameNode(old, node any) bool {
	switch v := node.(type) {
	case *Tag:
		o, ok := old.(*Tag)

		return ok && o == v
	case *HTML:
		o, ok := old.(*HTML)

		return ok && o != nil && v != nil && *o == *v
	}

	return false
}
