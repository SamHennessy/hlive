package hlivekit

import (
	"context"
	"io"
	"reflect"
	"sync"

	"github.com/SamHennessy/hlive"
	"github.com/teris-io/shortid"
)

type QueueMessage struct {
	Topic string
	Value any
}

type QueueSubscriber interface {
	GetID() string
	OnMessage(message QueueMessage)
}

type PubSubMounter interface {
	GetID() string
	PubSubMount(context.Context, *PubSub)
}

type PubSubAfterMounter interface {
	PubSubMounter
	AfterPubSubMount(context.Context, *PubSub)
}

type PubSubSSRMounter interface {
	GetID() string
	PubSubSSRMount(context.Context, *PubSub)
}

type PubSub struct {
	mu          sync.RWMutex
	subscribers map[string][]QueueSubscriber
}

func NewPubSub() *PubSub {
	return &PubSub{
		subscribers: map[string][]QueueSubscriber{},
	}
}

func (ps *PubSub) Subscribe(sub QueueSubscriber, topics ...string) {
	if len(topics) == 0 {
		hlive.LoggerDev.Warn("no topics passed", "callers", hlive.CallerStackStr())

		return
	}

	if sub == nil {
		hlive.LoggerDev.Warn("sub nil", "callers", hlive.CallerStackStr())

		return
	}

	// A Publish can trigger a Subscribe. Subscribe will be added after the Publish
	go func() {
		ps.mu.Lock()
		defer ps.mu.Unlock()

		for i := 0; i < len(topics); i++ {
			ps.subscribers[topics[i]] = append(ps.subscribers[topics[i]], sub)
		}
	}()
}

func (ps *PubSub) SubscribeWait(sub QueueSubscriber, topics ...string) {
	if len(topics) == 0 {
		hlive.LoggerDev.Warn("no topics passed", "callers", hlive.CallerStackStr())

		return
	}

	if sub == nil {
		hlive.LoggerDev.Warn("sub nil", "callers", hlive.CallerStackStr())

		return
	}

	ps.mu.Lock()
	defer ps.mu.Unlock()

	for i := 0; i < len(topics); i++ {
		ps.subscribers[topics[i]] = append(ps.subscribers[topics[i]], sub)
	}
}

func (ps *PubSub) SubscribeWaitFunc(subFunc func(message QueueMessage), topics ...string) SubscribeFunc {
	sub := NewSub(subFunc)

	ps.SubscribeWait(sub, topics...)

	return sub
}

func (ps *PubSub) SubscribeFunc(subFunc func(message QueueMessage), topics ...string) SubscribeFunc {
	sub := NewSub(subFunc)

	ps.Subscribe(sub, topics...)

	return sub
}

func (ps *PubSub) UnsubscribeWait(sub QueueSubscriber, topics ...string) {
	if len(topics) == 0 {
		hlive.LoggerDev.Warn("no topics passed", "callers", hlive.CallerStackStr())
	}

	if sub == nil {
		hlive.LoggerDev.Warn("sub when nil", "callers", hlive.CallerStackStr())

		return
	}

	ps.mu.Lock()
	defer ps.mu.Unlock()

	for i := 0; i < len(topics); i++ {
		var newList []QueueSubscriber

		for j := 0; j < len(ps.subscribers[topics[i]]); j++ {
			if isSameSubscriber(ps.subscribers[topics[i]][j], sub) {
				continue
			}

			newList = append(newList, ps.subscribers[topics[i]][j])
		}

		ps.subscribers[topics[i]] = newList
	}
}

func (ps *PubSub) Unsubscribe(sub QueueSubscriber, topics ...string) {
	if len(topics) == 0 {
		hlive.LoggerDev.Warn("no topics passed", "callers", hlive.CallerStackStr())
	}

	if sub == nil {
		hlive.LoggerDev.Warn("sub when nil", "callers", hlive.CallerStackStr())

		return
	}

	go func() {
		ps.mu.Lock()
		defer ps.mu.Unlock()

		for i := 0; i < len(topics); i++ {
			var newList []QueueSubscriber

			for j := 0; j < len(ps.subscribers[topics[i]]); j++ {
				if isSameSubscriber(ps.subscribers[topics[i]][j], sub) {
					continue
				}

				newList = append(newList, ps.subscribers[topics[i]][j])
			}

			ps.subscribers[topics[i]] = newList
		}
	}()
}

// isSameSubscriber compares subscribers by their ID, unless they're components. Those IDs are only unique on a page, and a
// PubSub is normally used by all of them.
func isSameSubscriber(a, b QueueSubscriber) bool {
	_, isCompA := a.(hlive.UniqueTagger)
	_, isCompB := b.(hlive.UniqueTagger)

	// Comparing some types would panic, a struct that has a slice in it for example
	if (isCompA || isCompB) && reflect.ValueOf(a).Comparable() && reflect.ValueOf(b).Comparable() {
		return a == b
	}

	return a.GetID() == b.GetID()
}

func (ps *PubSub) Publish(topic string, value any) {
	// Multiple Publish calls can run concurrently
	ps.mu.RLock()
	defer ps.mu.RUnlock()

	item := QueueMessage{topic, value}
	for i := 0; i < len(ps.subscribers[topic]); i++ {
		ps.subscribers[topic][i].OnMessage(item)
	}
}

type SubscribeFunc struct {
	fn func(message QueueMessage)
	id string
}

func (s SubscribeFunc) OnMessage(message QueueMessage) {
	s.fn(message)
}

func (s SubscribeFunc) GetID() string {
	return s.id
}

func NewSub(onMessageFn func(message QueueMessage)) SubscribeFunc {
	return SubscribeFunc{onMessageFn, shortid.MustGenerate()}
}

const PipelineProcessorKeyPubSubMount = "hlivekit_ps_mount"

func (a *PubSubAttribute) PipelineProcessorPubSub() *hlive.PipelineProcessor {
	pp := hlive.NewPipelineProcessor(PipelineProcessorKeyPubSubMount)

	pp.BeforeTagger = func(ctx context.Context, _ io.Writer, tag hlive.Tagger) (hlive.Tagger, error) {
		comp, ok := tag.(PubSubMounter)
		if !ok {
			return tag, nil
		}

		a.mu.Lock()
		defer a.mu.Unlock()

		key := mountedKey(comp)
		if _, exists := a.mountedMap[key]; exists {
			return tag, nil
		}

		a.mountedMap[key] = struct{}{}
		comp.PubSubMount(ctx, a.pubSub)

		if afterComp, ok := comp.(PubSubAfterMounter); ok {
			a.afterMountQueue = append(a.afterMountQueue, afterComp)
		}

		// A way to remove the key when you delete a Component
		if comp, ok := tag.(hlive.Teardowner); ok {
			comp.AddTeardown(func() {
				a.mu.Lock()
				delete(a.mountedMap, key)
				a.mu.Unlock()
			})
		}

		return tag, nil
	}

	pp.AfterWalk = func(ctx context.Context, _ io.Writer, node *hlive.NodeGroup) (*hlive.NodeGroup, error) {
		a.mu.Lock()
		defer a.mu.Unlock()

		queue := append([]PubSubAfterMounter{}, a.afterMountQueue...)
		a.afterMountQueue = nil

		// People will want to be able to publish and render
		go func() {
			for i := 0; i < len(queue); i++ {
				queue[i].AfterPubSubMount(ctx, a.pubSub)
			}
		}()

		return node, nil
	}

	return pp
}

// mountedKey is the component, as its ID changes if it's added to another page.
func mountedKey(comp PubSubMounter) any {
	if reflect.ValueOf(comp).Comparable() {
		return comp
	}

	return comp.GetID()
}

const PubSubAttributeName = "data-hlive-pubsub"

func InstallPubSub(pubSub *PubSub) hlive.Attributer {
	attr := &PubSubAttribute{
		Attribute:  hlive.NewAttribute(PubSubAttributeName, ""),
		pubSub:     pubSub,
		mountedMap: map[any]struct{}{},
	}

	return attr
}

type PubSubAttribute struct {
	*hlive.Attribute

	pubSub *PubSub
	// Will memory leak is you don't use a Teardowner when deleting Components
	mountedMap      map[any]struct{}
	afterMountQueue []PubSubAfterMounter
	mu              sync.Mutex
	rendered        bool
}

func (a *PubSubAttribute) Initialize(page *hlive.Page) {
	if a.rendered {
		return
	}

	page.PipelineDiff().Add(a.PipelineProcessorPubSub())
}

func (a *PubSubAttribute) InitializeSSR(page *hlive.Page) {
	a.rendered = true
	page.PipelineDiff().Add(a.PipelineProcessorPubSub())
}

// ComponentPubSub add PubSub to ComponentMountable
type ComponentPubSub struct {
	*hlive.ComponentMountable

	mountPubSubFunc      *hlive.LockBox[func(ctx context.Context, pubSub *PubSub)]
	afterMountPubSubFunc *hlive.LockBox[func(ctx context.Context, pubSub *PubSub)]
}

// CPS is a shortcut for NewComponentPubSub
func CPS(name string, elements ...any) *ComponentPubSub {
	return NewComponentPubSub(name, elements...)
}

func NewComponentPubSub(name string, elements ...any) *ComponentPubSub {
	return WrapComponentPubSub(hlive.NewComponentMountable(name, elements...))
}

// WCPS is a shortcut for WrapComponentPubSub
func WCPS(name string, elements ...any) *ComponentPubSub {
	return NewComponentPubSub(name, elements...)
}

func WrapComponentPubSub(c *hlive.ComponentMountable) *ComponentPubSub {
	return &ComponentPubSub{
		ComponentMountable:   c,
		mountPubSubFunc:      hlive.NewLockBox[func(ctx context.Context, pubSub *PubSub)](nil),
		afterMountPubSubFunc: hlive.NewLockBox[func(ctx context.Context, pubSub *PubSub)](nil),
	}
}

func (c *ComponentPubSub) PubSubMount(ctx context.Context, pubSub *PubSub) {
	f := c.mountPubSubFunc.Get()
	if f == nil {
		return
	}

	f(ctx, pubSub)
}

func (c *ComponentPubSub) AfterPubSubMount(ctx context.Context, pubSub *PubSub) {
	f := c.afterMountPubSubFunc.Get()
	if f == nil {
		return
	}

	f(ctx, pubSub)
}

func (c *ComponentPubSub) SetMountPubSub(f func(ctx context.Context, pubSub *PubSub)) {
	c.mountPubSubFunc.Set(f)
}

func (c *ComponentPubSub) SetAfterMountPubSub(f func(ctx context.Context, pubSub *PubSub)) {
	c.afterMountPubSubFunc.Set(f)
}
