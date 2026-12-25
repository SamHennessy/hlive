package hlive

import (
	"context"
	"fmt"
	"slices"
	"sync"

	"github.com/vmihailenco/msgpack/v5"
)

// HTML must always have a single root element, as we count it as 1 node in the tree but the browser will not if you
// have multiple root elements
type HTML string

func (e *HTML) MarshalMsgpack() ([]byte, error) {
	return []byte(*e), nil
}

func (e *HTML) UnmarshalMsgpack(b []byte) error {
	*e = HTML(b)

	return nil
}

// IsElement returns true is the pass value is a valid Element.
//
// An Element is anything that cna be rendered at HTML.
func IsElement(el any) bool {
	if IsNonNodeElement(el) {
		return true
	}

	return IsNode(el)
}

func IsNonNodeElement(el any) bool {
	switch el.(type) {
	case []Attributer, []*Attribute, *Attribute, Attributer, Attrs, AttrsLockBox, AttrsOff,
		ClassBool, Style, StyleLockBox, StyleOff, ClassList, ClassListOff, Class, ClassOff,
		*EventBinding, *ElementGroup:
		return true
	default:
		return false
	}
}

type NodeBoxer interface {
	GetNode() any
}

type NodeBox[V any] struct {
	*LockBox[V]
}

func (b NodeBox[V]) GetNode() any {
	return b.Get()
}

func Box[V any](node V) *NodeBox[V] {
	if !IsNode(node) {
		LoggerDev.Error("invalid node", "callers", CallerStackStr(), "node", fmt.Sprintf("%#v", node))
	}

	return &NodeBox[V]{NewLockBox(node)}
}

type LockBox[V any] struct {
	mu  sync.RWMutex
	val V
}

func (b *LockBox[V]) Set(val V) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.val = val
}

func (b *LockBox[V]) Get() V {
	b.mu.RLock()
	defer b.mu.RUnlock()

	return b.val
}

type LockBoxer interface {
	GetLockedAny() any
}

func (b *LockBox[V]) GetLockedAny() any {
	return b.Get()
}

func (b *LockBox[V]) Lock(f func(val V) V) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.val = f(b.val)
}

func NewLockBox[V any](val V) *LockBox[V] {
	return &LockBox[V]{val: val}
}

// IsNode returns true is the pass value is a valid Node.
//
// A Node is a value that could be rendered as HTML by itself. An int for example can be converted to a string which is
// valid HTML. An attribute would not be valid and doesn't make sense to cast to a string.
func IsNode(node any) bool {
	switch node.(type) {
	case nil, string, HTML, *HTML, Tagger, GetTagger,
		[]any, *NodeGroup, []*Component, []*Tag, []Componenter, []Tagger, []UniqueTagger,
		int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64,
		NodeBoxer, LockBoxer:
		return true
	default:
		return false
	}
}

// G is shorthand for Group.
//
// Group zero or more Nodes together.
func G(nodes ...any) *NodeGroup {
	return Group(nodes...)
}

// Group zero or more Nodes together.
func Group(nodes ...any) *NodeGroup {
	g := &NodeGroup{}

	g.Add(nodes...)

	return g
}

// NodeGroup is a Group of Nodes
//
// You can still add nodes to it after adding it to something, they'll be there in the next render.
type NodeGroup struct {
	group []any
	mu    sync.RWMutex
}

func (g *NodeGroup) MarshalMsgpack() ([]byte, error) {
	g.mu.RLock()
	defer g.mu.RUnlock()

	return msgpack.Marshal(g.group) //nolint:wrapcheck
}

func (g *NodeGroup) UnmarshalMsgpack(b []byte) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	return msgpack.Unmarshal(b, &g.group) //nolint:wrapcheck
}

func (g *NodeGroup) Add(nodes ...any) {
	if g == nil {
		LoggerDev.Error("nil call", "callers", CallerStackStr())

		return
	}

	g.mu.Lock()
	defer g.mu.Unlock()

	for i := range nodes {
		if !IsNode(nodes[i]) {
			LoggerDev.Error("invalid node", "callers", CallerStackStr(), "node", fmt.Sprintf("%#v", nodes[i]))

			continue
		}

		// Only do this once, like Tag.Add, as it could return a new component each time
		if v, ok := nodes[i].(GetTagger); ok && !isTagger(nodes[i]) {
			g.group = append(g.group, v.GetTagger())

			continue
		}

		g.group = append(g.group, nodes[i])
	}
}

func isTagger(node any) bool {
	_, ok := node.(Tagger)

	return ok
}

// Get returns all nodes, dereferences any valid pointers
func (g *NodeGroup) Get() []any {
	if g == nil {
		LoggerDev.Error("nil call", "callers", CallerStackStr())

		return nil
	}

	g.mu.RLock()
	defer g.mu.RUnlock()

	if len(g.group) == 0 {
		return nil
	}

	return g.appendLocked(make([]any, 0, len(g.group)))
}

// appendTo does the same as Get, but adds them to list.
func (g *NodeGroup) appendTo(list []any) []any {
	g.mu.RLock()
	defer g.mu.RUnlock()

	return g.appendLocked(list)
}

func (g *NodeGroup) appendLocked(list []any) []any {
	for i := range g.group {
		node := g.group[i]
		if node == nil {
			continue
		}

		switch v := node.(type) {
		case NodeBoxer:
			list = append(list, v.GetNode())
		case LockBoxer:
			list = append(list, v.GetLockedAny())
		default:
			list = append(list, node)
		}
	}

	return list
}

// E is shorthand for Elements.
//
// Groups zero or more Element values.
func E(elements ...any) *ElementGroup {
	return Elements(elements...)
}

// Elements groups zero or more Element values.
func Elements(elements ...any) *ElementGroup {
	g := &ElementGroup{}

	g.Add(elements...)

	return g
}

// ElementGroup is a Group of Elements
//
// Its elements are added when it is. Unlike a NodeGroup, anything that you add to the group after that is ignored.
type ElementGroup struct {
	group []any
	mu    sync.RWMutex
}

func (g *ElementGroup) Add(elements ...any) {
	if g == nil {
		LoggerDev.Error("nil call", "callers", CallerStackStr())

		return
	}

	g.mu.Lock()
	defer g.mu.Unlock()

	for i := range elements {
		if !IsElement(elements[i]) {
			LoggerDev.Error("invalid element", "callers", CallerStackStr(), "element", fmt.Sprintf("%#v", elements[i]))

			continue
		}

		g.group = append(g.group, elements[i])
	}
}

// elements returns a copy of the list. Unlike Get, anything in a box is still in it so that it can be changed.
func (g *ElementGroup) elements() []any {
	if g == nil {
		return nil
	}

	g.mu.RLock()
	defer g.mu.RUnlock()

	return slices.Clone(g.group)
}

// Get returns all elements. If one is in a box then you get its current value.
func (g *ElementGroup) Get() []any {
	if g == nil {
		LoggerDev.Error("nil call", "callers", CallerStackStr())

		return nil
	}

	g.mu.RLock()
	defer g.mu.RUnlock()

	var newGroup []any

	for i := range g.group {
		node := g.group[i]
		if node == nil {
			continue
		}

		switch v := node.(type) {
		case NodeBoxer:
			newGroup = append(newGroup, v.GetNode())
		case LockBoxer:
			newGroup = append(newGroup, v.GetLockedAny())
		default:
			newGroup = append(newGroup, node)
		}
	}

	return newGroup
}

// Render will trigger a WebSocket render for the current page
func Render(ctx context.Context) {
	render, ok := ctx.Value(CtxRender).(func(context.Context))
	if !ok {
		LoggerDev.Error("render not found in context", "callers", CallerStackStr())

		return
	}

	render(ctx)
}

// RenderComponent will trigger a WebSocket render for the current page from the passed Componenter down only
func RenderComponent(ctx context.Context, comp Componenter) {
	render, ok := ctx.Value(CtxRenderComponent).(func(context.Context, Componenter))
	if !ok {
		LoggerDev.Error("component render not found in context", "callers", CallerStackStr())

		return
	}

	render(ctx, comp)
}
