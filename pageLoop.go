package hlive

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"
)

// ErrSessionPanic is returned by Page.ServeWS when a panic ended the session.
var ErrSessionPanic = errors.New("session ended by a panic")

// pageLoopInboxSize is how many browser messages can wait for the current event handler to finish. When it's full we
// stop reading from the browser until there is room.
const pageLoopInboxSize = 256

// pageLoop runs a Page for a single browser connection.
//
// One goroutine runs the event handlers, in the order the browser sent them, and does the rendering. Other goroutines
// can ask for a render at any time. They never wait for one that's already running, which is what makes it safe for a
// handler in one session to render a component in another, and for Mount to call Render.
type pageLoop struct {
	page   *Page
	ctx    context.Context //nolint:containedctx // it's the lifetime of the loop
	cancel context.CancelCauseFunc
	// Tells the loop that there is something to run or render
	wake chan struct{}

	// Protects the fields below
	mu sync.Mutex
	// One for each page render that's been asked for, they're all done by a single render
	pendingPage []context.Context
	pendingComp []pendingComponent
	// Functions passed to Do. There's no limit, as making the caller wait could cause a deadlock.
	pendingDo []func(ctx context.Context)
}

type pendingComponent struct {
	ctx  context.Context //nolint:containedctx // it's a queued function call
	comp Componenter
}

// loopTurn marks a context as belonging to something the loop is running now, an event handler for example.
type loopTurn struct {
	loop   *pageLoop
	active atomic.Bool
}

type loopTurnKey struct{}

func newPageLoop(ctx context.Context, page *Page) *pageLoop {
	loop := &pageLoop{page: page, wake: make(chan struct{}, 1)}

	ctx, loop.cancel = context.WithCancelCause(ctx)
	ctx = context.WithValue(ctx, CtxRender, loop.render)
	ctx = context.WithValue(ctx, CtxRenderComponent, loop.renderComponent)
	ctx = context.WithValue(ctx, CtxDo, loop.do)
	loop.ctx = ctx

	return loop
}

// run handles browser messages until the context is done, the receive channel is closed, or there's a panic.
func (l *pageLoop) run(receive <-chan MessageWS) error {
	inbox := make(chan MessageWS, pageLoopInboxSize)
	l.page.stats.inbox.Store(&inbox)

	go l.fillInbox(inbox, receive)

	for {
		// When more than one case is ready select picks at random, so make sure we stop when we should
		if l.ctx.Err() != nil {
			return l.err()
		}

		select {
		case <-l.ctx.Done():
		case message, ok := <-inbox:
			if !ok {
				return l.err()
			}

			l.turn(func(ctx context.Context) { l.page.processMsg(ctx, message) })
		case <-l.wake:
			l.runPendingDo()
			l.renderPending()
		}
	}
}

func (l *pageLoop) fillInbox(inbox chan<- MessageWS, receive <-chan MessageWS) {
	defer close(inbox)

	for {
		select {
		case <-l.ctx.Done():
			return
		case message, ok := <-receive:
			if !ok {
				return
			}

			select {
			case <-l.ctx.Done():
				return
			case inbox <- message:
			}
		}
	}
}

// err is why the loop ended, nil unless it was a panic.
func (l *pageLoop) err() error {
	if err := context.Cause(l.ctx); errors.Is(err, ErrSessionPanic) {
		return err //nolint:wrapcheck // it's ours
	}

	return nil
}

// turn runs f as part of the loop. A panic ends the session, as we can't know what state it's been left in.
func (l *pageLoop) turn(f func(ctx context.Context)) {
	defer l.recover()

	turn := &loopTurn{loop: l}
	turn.active.Store(true)

	defer turn.active.Store(false)

	l.page.stats.busySince.Store(time.Now().UnixNano())
	defer l.page.stats.busySince.Store(0)

	f(context.WithValue(l.ctx, loopTurnKey{}, turn))
}

// recover must be deferred directly.
func (l *pageLoop) recover() {
	r := recover()
	if r == nil {
		return
	}

	// Not the page logger as that's off by default, and it must be possible to find out about this
	Logger.Error("panic: session ended",
		"sess", sessionLogID(l.page.GetSessionID()), "panic", fmt.Sprint(r), "stack", string(debug.Stack()))

	l.page.stats.panicked()
	l.cancel(fmt.Errorf("%w: %v", ErrSessionPanic, r))
}

// do is what Do calls.
func (l *pageLoop) do(f func(ctx context.Context)) {
	l.mu.Lock()
	// It would never be run
	if l.ctx.Err() == nil {
		l.pendingDo = append(l.pendingDo, f)
		l.page.stats.pendingDo.Store(int64(len(l.pendingDo)))
	}
	l.mu.Unlock()

	l.wakeUp()
}

// runPendingDo runs everything that's waiting now, with one render for all of them. Anything they add is left for next
// time, so that the browser gets a turn. Must only be called by run.
func (l *pageLoop) runPendingDo() {
	l.mu.Lock()
	pending := l.pendingDo
	l.pendingDo = nil
	l.page.stats.pendingDo.Store(0)
	l.mu.Unlock()

	if len(pending) == 0 {
		return
	}

	for i := 0; i < len(pending) && l.ctx.Err() == nil; i++ {
		l.turn(pending[i])
	}

	l.render(l.ctx)
}

// render is what Render calls.
func (l *pageLoop) render(ctx context.Context) {
	if l.ctx.Err() != nil {
		return
	}

	inTurn := l.inTurn(ctx)

	l.mu.Lock()
	// Always keep the context of a turn as an after render hook may be looking for it. The number of those is limited, but
	// a goroutine could ask for any number of renders while an event handler is running.
	if inTurn || len(l.pendingPage) == 0 {
		l.pendingPage = append(l.pendingPage, ctx)
	}
	l.mu.Unlock()

	l.renderSoon(inTurn)
}

// renderComponent is what RenderComponent calls.
func (l *pageLoop) renderComponent(ctx context.Context, comp Componenter) {
	if l.ctx.Err() != nil {
		return
	}

	l.mu.Lock()

	hit := false
	for i := 0; i < len(l.pendingComp) && !hit; i++ {
		hit = sameComponent(l.pendingComp[i].comp, comp)
	}

	if !hit {
		l.pendingComp = append(l.pendingComp, pendingComponent{ctx, comp})
	}
	l.mu.Unlock()

	l.renderSoon(l.inTurn(ctx))
}

// Don't use IDs for this, a component doesn't have one until it's been mounted.
func sameComponent(a, b Componenter) bool {
	return reflect.ValueOf(a).Comparable() && reflect.ValueOf(b).Comparable() && a == b
}

func (l *pageLoop) inTurn(ctx context.Context) bool {
	turn, ok := ctx.Value(loopTurnKey{}).(*loopTurn)

	return ok && turn.loop == l && turn.active.Load()
}

// renderSoon renders now if we're in an event handler, so that it can show progress. Otherwise, it's left to the loop.
func (l *pageLoop) renderSoon(inTurn bool) {
	if inTurn {
		l.renderPending()

		return
	}

	l.wakeUp()
}

func (l *pageLoop) wakeUp() {
	select {
	case l.wake <- struct{}{}:
	default:
		// Already has a wake-up waiting
	}
}

// renderPending does the renders that have been asked for. It returns without doing anything if there's already a render
// running, that will do them when it finishes.
func (l *pageLoop) renderPending() {
	for l.ctx.Err() == nil && l.hasPending() && l.page.renderMu.TryLock() {
		l.renderOnce()
	}
}

func (l *pageLoop) hasPending() bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	return len(l.pendingPage) != 0 || len(l.pendingComp) != 0
}

// renderOnce must be called with Page.renderMu locked, it will unlock it.
func (l *pageLoop) renderOnce() {
	// This could be running in a goroutine started by an event handler, where a panic would end the process
	defer l.recover()
	defer l.page.renderMu.Unlock()

	l.mu.Lock()
	pages, comps := l.pendingPage, l.pendingComp
	l.pendingPage, l.pendingComp = nil, nil
	l.mu.Unlock()

	if len(pages) == 0 && len(comps) == 0 {
		return
	}

	started := time.Now()
	// Counted before unmounting, as that's not part of the render
	rendered := func() { l.page.stats.renderDone(time.Since(started), l.page.components.count()) }

	// A page render includes all the components
	if len(pages) != 0 {
		removed := l.page.renderPageWS(pages)
		rendered()
		l.page.unmount(pages[0], removed)

		return
	}

	for i := range comps {
		started = time.Now()
		removed := l.page.renderComponentWS(comps[i].ctx, comps[i].comp)
		rendered()
		l.page.unmount(comps[i].ctx, removed)
	}
}

func (p *Page) processMsg(ctx context.Context, messageWS MessageWS) {
	message := messageWS.Message
	msg := websocketMessage{Data: map[string]string{}}

	if messageWS.IsBinary {
		meta, data, ok := bytes.Cut(message, []byte("\n\n"))
		if !ok {
			p.logger.Error("invalid binary message")

			return
		}

		message = meta
		msg.fileData = data
	}

	p.logger.Log(ctx, LevelTrace, "ws msg recv", "msg", string(message))

	if err := json.Unmarshal(message, &msg); err != nil {
		p.logger.Error("ws msg unmarshal", "error", err, "json", string(message))

		return
	}

	switch msg.Typ {
	// log
	case "l":
		p.logger.Info("ws log", "log", msg.Data["m"], "sess", sessionLogID(p.GetSessionID()))
	// Event
	case "e":
		if len(msg.fileData) != 0 && msg.File != nil {
			msg.File.Data = msg.fileData
		}

		// Call handler
		p.processMsgEvent(ctx, msg)
	default:
		p.logger.Error("ws msg recv: unexpected message format", "msg", string(message))
	}
}
