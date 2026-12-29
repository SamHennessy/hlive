package hlive

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"reflect"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const EventBindingsCacheDefault = 10 // Default for a small page

type Page struct {
	// HTML renderer
	renderer *Renderer
	// DOM differ
	differ *Differ
	// Page rendering pipelines
	pipelineDiff *Pipeline
	// Page HTML rendering pipeline
	pipelineSSR *Pipeline
	// Internal debug logger
	logger *slog.Logger
	// Virtual DOM
	dom DOM
	// What we think is the browser DOM is
	domBrowser any
	// Held while rendering. Don't wait for it in anything that a component could call when it's being mounted.
	renderMu sync.Mutex
	// Protects domBrowser, sessID, send, receive, and loop
	mu sync.RWMutex
	// Runs the page once a browser has connected
	loop *pageLoop
	// sessID is the WebSocket connection session id
	// only one page will have this at a time but is can be passed from page to page if connection is kept open
	sessID string
	// Component caches, to prevent walking to tree to find something
	eventBindings *sync.Map
	// The components that are on the page
	components *pageComponents
	// Counters for the session, see PageSessionStore.Snapshot
	stats *sessionStats
	// Channel of outbound messages.
	send chan<- MessageWS
	// Channel of inbound messages.
	receive <-chan MessageWS
	// cache async safe
	cache Cache
	// The hash of the page that the browser has, empty if it's not known
	browserHash string
	//
	// Hooks
	//
	// Before each event
	hookBeforeEvent []func(ctx context.Context, e Event) (context.Context, Event)
	// After each event
	hookAfterEvent []func(ctx context.Context, e Event) (context.Context, Event)
	// After each render
	hookAfterRender []func(context.Context, []Diff, chan<- MessageWS)
	hookClose       []func(context.Context, *Page)
	// Before we do the initial render and send to the browser
	hookBeforeMount []func(context.Context, *Page)
	// After we do the initial render and send to the browser
	hookMount []func(context.Context, *Page)
	// When we close the page
	hookUnmount []func(context.Context, *Page)
}

func NewPage(options ...PageOption) *Page {
	p := &Page{
		dom:    NewDOM(),
		logger: slog.New(slog.DiscardHandler),
		stats:  &sessionStats{},
	}

	p.components = newPageComponents(p.sessionContext)
	p.components.number = lastPageNumber.Add(1)

	for i := range options {
		options[i](p)
	}

	if p.renderer == nil {
		p.renderer = NewRenderer()
	}

	if p.differ == nil {
		// Not NewDiffer, as that has its own copy of the JavaScript
		p.differ = &Differ{logger: slog.New(slog.DiscardHandler)}
		p.dom.head.Add(T("script", pageScript()))
	}

	// Differ Pipeline
	if p.pipelineDiff == nil {
		p.pipelineDiff = NewPipeline(
			PipelineProcessorAttributePluginMount(p),
			pipelineProcessorMount(p.components),
			pipelineProcessorEventBindingCache(p.eventBindings, p.components),
			PipelineProcessorUnmount(p),
			PipelineProcessorConvertToString(),
		)
	}
	// Server Side Render Pipeline
	if p.pipelineSSR == nil {
		p.pipelineSSR = NewPipeline(
			PipelineProcessorAttributePluginMountSSR(p),
			pipelineProcessorID(p.components),
			PipelineProcessorConvertToString(),
		)
	}

	p.pipelineSSR.Add(PipelineProcessorRenderHashAndCache(p.logger, p.renderer, p.cache))
	p.DOM().HTML().Add(Attrs{PageHashAttr: PageHashAttrTmpl})

	return p
}

type websocketMessage struct {
	Typ        string            `json:"t"`
	ID         string            `json:"i,omitempty"`
	Data       map[string]string `json:"d,omitempty"`
	File       *File             `json:"file,omitempty"`
	Mouse      *Mouse            `json:"mouse,omitempty"`
	ValueMulti []string          `json:"vm,omitempty"`
	Selected   bool              `json:"s,omitempty"`
	Extra      map[string]string `json:"e,omitempty"`
	fileData   []byte
}

func (p *Page) SetLogger(logger *slog.Logger) {
	p.logger = logger
	p.renderer.SetLogger(p.logger)
	p.differ.SetLogger(p.logger)
}

// GetSessionID returns the ID of the page's session, it's empty if the browser hasn't connected. Keep it secret, as it can be
// used to take over the session.
func (p *Page) GetSessionID() string {
	p.mu.RLock()
	defer p.mu.RUnlock()

	return p.sessID
}

// Close unmounts the components, and calls the close hooks. A panic in one of them is logged and doesn't stop the others.
//
// You don't need to call this when using a PageServer. It's called after the last event handler has finished.
func (p *Page) Close(ctx context.Context) {
	for i := 0; i < len(p.hookClose); i++ { //nolint:intrange // A hook can add another one
		p.cleanUp("close hook", func() { p.hookClose[i](ctx, p) })
	}
}

// cleanUp calls f, a panic is logged but otherwise ignored. We're finished with the page so its state doesn't matter, and
// there may be other things to clean up.
func (p *Page) cleanUp(what string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			Logger.Error("panic: "+what,
				"sess", sessionLogID(p.GetSessionID()), "panic", fmt.Sprint(r), "stack", string(debug.Stack()))
		}
	}()

	f()
}

func (p *Page) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p.renderMu.Lock()
	defer p.renderUnlock()

	if err := p.serverHTTP(w, r); err != nil {
		p.logger.Error("server http", "error", err)
	}
}

// renderUnlock is for renders that aren't done by the loop. The loop won't have waited for this one to finish, so let it
// know that it can now render.
func (p *Page) renderUnlock() {
	p.renderMu.Unlock()

	p.mu.RLock()
	loop := p.loop
	p.mu.RUnlock()

	if loop != nil {
		loop.wakeUp()
	}
}

func (p *Page) serverHTTP(w http.ResponseWriter, r *http.Request) error {
	_, err := p.runRenderPipeline(r.Context(), w)

	return err
}

func (p *Page) RunRenderPipeline(ctx context.Context, w io.Writer) (*NodeGroup, error) {
	p.renderMu.Lock()
	defer p.renderUnlock()

	return p.runRenderPipeline(ctx, w)
}

func (p *Page) runRenderPipeline(ctx context.Context, w io.Writer) (*NodeGroup, error) {
start:
	tree, err := p.pipelineSSR.run(ctx, w, p.getNodes(), nil)

	// A plugin being added will do this
	if errors.Is(err, ErrDOMInvalidated) {
		goto start
	}

	return tree, err
}

func (p *Page) RunDiffPipeline(ctx context.Context, w io.Writer) (*NodeGroup, error) {
	p.renderMu.Lock()
	defer p.renderUnlock()

	return p.runDiffPipeline(ctx, w, nil)
}

// runDiffPipeline uses the parts of old that haven't changed, instead of making a copy of them. It can be nil.
func (p *Page) runDiffPipeline(ctx context.Context, w io.Writer, old *NodeGroup) (*NodeGroup, error) {
start:
	tree, err := p.pipelineDiff.run(ctx, w, p.getNodes(), old)

	// Plugins will do this
	if errors.Is(err, ErrDOMInvalidated) {
		goto start
	}

	return tree, err
}

// ServeWS runs the page for a connected browser, it returns when the connection has ended.
//
// Event handlers are run one at a time, in order. A panic in an event handler, or while rendering, ends the session and
// returns an ErrSessionPanic error.
func (p *Page) ServeWS(ctx context.Context, sessID string, send chan<- MessageWS, receive <-chan MessageWS) error {
	return p.serveWS(ctx, sessID, send, receive, func() {})
}

// serveWS calls ended after the last event handler has finished, and before the unmount hooks.
func (p *Page) serveWS(
	ctx context.Context, sessID string, send chan<- MessageWS, receive <-chan MessageWS, ended func(),
) error {
	loop := newPageLoop(ctx, p)
	defer loop.cancel(nil)

	p.mu.Lock()

	if p.send == nil {
		p.send = send
	}

	if p.receive == nil {
		p.receive = receive
	}

	// It may be new or have changed
	p.sessID = sessID
	p.loop = loop
	receive = p.receive

	p.mu.Unlock()

	loop.turn(p.connect)

	err := loop.run(receive)

	ended()

	for i := 0; i < len(p.hookUnmount); i++ { //nolint:intrange // A hook can add another one
		p.cleanUp("unmount hook", func() { p.hookUnmount[i](loop.ctx, p) })
	}

	return err
}

// connect gets the browser up to date with the page.
func (p *Page) connect(ctx context.Context) {
	// Not wsSend, as that logs the message
	p.wsSendMessage("s|id|" + p.GetSessionID())

	// Do an initial render
	if p.DOMBrowser() == nil {
		p.logger.Debug("ServeWS: browser render")
		// We need a static render
		tree, err := p.RunRenderPipeline(ctx, io.Discard)
		if err != nil {
			p.logger.Error("ServeWS: render pipeline", "error", err)
		} else {
			p.SetDOMBrowser(tree)
			p.replaceBrowserPage(ctx, tree)
		}
	} else if err := p.setIDs(ctx); err != nil {
		p.logger.Error("ServeWS: set IDs", "error", err)
	}

	for i := 0; i < len(p.hookBeforeMount); i++ { //nolint:intrange // A hook can add another one
		p.hookBeforeMount[i](ctx, p)
	}

	// Do a dynamic render
	Render(ctx)

	// The browser now has everything that was changed by mounting, so it's safe for it to send us events
	p.wsSend(ctx, "s|ready")

	for i := 0; i < len(p.hookMount); i++ { //nolint:intrange // A hook can add another one
		p.hookMount[i](ctx, p)
	}
}

// setIDs is for when the page the browser has came from the cache. The components have to be given their IDs before any are
// mounted, as that could add more of them, or they won't be the same as the ones that the browser has.
func (p *Page) setIDs(ctx context.Context) error {
	p.renderMu.Lock()
	defer p.renderUnlock()

	old, _ := p.DOMBrowser().(*NodeGroup)
	_, err := NewPipeline(pipelineProcessorID(p.components)).run(ctx, io.Discard, p.getNodes(), old)

	return err
}

// replaceBrowserPage sends the whole page if the browser has a different one. It would otherwise look like it's working, but
// changes would be made in the wrong place.
//
// This could be because the server has been updated, or the data has changed, since the page was loaded. If the page is
// never the same twice, for example it has the current time in it, then this happens each time that it's loaded.
func (p *Page) replaceBrowserPage(ctx context.Context, tree *NodeGroup) {
	if p.browserHash == "" {
		return
	}

	hhash := treeHash(tree)
	if hhash == p.browserHash {
		return
	}

	LoggerDev.Warn("the page has changed since the browser loaded it, sending all of it again")

	hw := newHTMLWriter()
	defer hw.done()

	if err := hw.node(tree); err != nil {
		p.logger.Error("replace browser page: render", "error", err)

		return
	}

	before, after, _ := bytes.Cut(hw.b, []byte(PageHashAttrTmpl))

	var message strings.Builder

	message.Grow(len(hw.b) + len("s|page|"))
	message.WriteString("s|page|")
	writeMsgContent(&message, before)

	if len(before) != len(hw.b) {
		message.WriteString(hhash)
		writeMsgContent(&message, after)
	}

	p.wsSend(ctx, message.String())
}

// sessionContext is done when the session ends. It's nil if there isn't one.
func (p *Page) sessionContext() context.Context {
	p.mu.RLock()
	defer p.mu.RUnlock()

	if p.loop == nil {
		return nil
	}

	return p.loop.ctx
}

// renderPageWS does a single render for one or more requests. Must be called with renderMu locked.
//
// It returns the components that are no longer on the page, they need to be unmounted.
func (p *Page) renderPageWS(requests []context.Context) []*pageComponent {
	ctx := requests[0]

	p.components.startRender()

	// Do a dynamic render
	diffs, err := p.renderWS(ctx)
	if err != nil {
		p.logger.Error("ws render", "error", err)
	}
	// Any DOM updates?

	if len(diffs) != 0 {
		p.wsSend(ctx, p.diffsToMsg(diffs))
	}

	for i := range requests {
		for j := 0; j < len(p.hookAfterRender); j++ { //nolint:intrange // A hook can add another one
			p.hookAfterRender[j](requests[i], diffs, p.send) //nolint:gosec // The loop checks the index
		}

		// Only the first request had anything to change
		diffs = nil
	}

	// We may not have got to them all
	if err != nil {
		return nil
	}

	return p.components.removed()
}

func (p *Page) wsSend(ctx context.Context, message string) {
	p.logger.Log(ctx, LevelTrace, "ws send", "msg", message)
	p.wsSendMessage(message)
}

func (p *Page) wsSendMessage(message string) {
	// Not the context of whatever asked for this. The browser needs every change, even if that has been canceled.
	select {
	case <-p.sessionContext().Done():
	case p.send <- MessageWS{Message: []byte(message)}:
	}
}

// Create and deletes should only happen at the end of a tag or attr list?
func (p *Page) diffsToMsg(diffs []Diff) string {
	var message strings.Builder
	// Most are small, so this is close to what's needed for a large number of them
	const usualSize = 40

	message.Grow(len(diffs) * usualSize)

	hw := newHTMLWriter()
	defer hw.done()

	for i := range diffs {
		diff := diffs[i]
		// Diff
		message.WriteString("d|")
		message.WriteString(string(diff.Type))
		message.WriteByte('|')
		message.WriteString(diff.Root)
		message.WriteByte('|')
		message.WriteString(diff.Path)
		message.WriteByte('|')

		hw.b = hw.b[:0]

		var el any

		switch {
		case diff.Type == DiffDelete && diff.Attribute == nil:
			message.WriteString("|")
		case diff.Type == DiffMove:
			el = strconv.Itoa(diff.Index)
			message.WriteString("i|")
		case diff.Text != nil:
			// We use node.textContent in the browser which doesn't require us to encode
			el = HTML(*diff.Text)
			message.WriteString("t|")
		case diff.HTML != nil:
			el = *diff.HTML
			message.WriteString("h|")
		case diff.Attribute != nil:
			message.WriteString("a|")

			hw.attr(diff.Attribute)
		case diff.Tag != nil:
			el = diff.Tag
			message.WriteString("h|")
		}

		if err := hw.node(el); err != nil {
			p.logger.Error("diffs to msg: render children", "error", err)
		}

		writeMsgContent(&message, hw.b)

		message.WriteString("\n")
	}

	return message.String()
}

// writeMsgContent writes the last part of a message, which is the only part that can hold any text.
//
// A line break ends a message, so it's sent as a backslash and an n, and a backslash is sent twice. A WebSocket text
// message has to be UTF-8, and a browser closes the connection if it isn't, so what's invalid is replaced.
func writeMsgContent(message *strings.Builder, content []byte) {
	if !utf8.Valid(content) {
		content = bytes.ToValidUTF8(content, []byte("\uFFFD"))
	}

	// Nearly always
	if bytes.IndexByte(content, '\\') < 0 && bytes.IndexByte(content, '\n') < 0 {
		message.Write(content)

		return
	}

	start := 0

	for i, c := range content {
		switch c {
		case '\n':
			message.Write(content[start:i])
			message.WriteString(`\n`)
		case '\\':
			message.Write(content[start:i])
			message.WriteString(`\\`)
		default:
			continue
		}

		start = i + 1
	}

	message.Write(content[start:])
}

func (p *Page) processMsgEvent(ctx context.Context, msg websocketMessage) {
	keyCode, _ := strconv.Atoi(msg.Data["keyCode"])
	charCode, _ := strconv.Atoi(msg.Data["charCode"])
	shiftKey, _ := strconv.ParseBool(msg.Data["shiftKey"])
	altKey, _ := strconv.ParseBool(msg.Data["altKey"])
	ctrlKey, _ := strconv.ParseBool(msg.Data["ctrlKey"])
	metaKey, _ := strconv.ParseBool(msg.Data["metaKey"])
	repeat, _ := strconv.ParseBool(msg.Data["repeat"])
	isInitial, _ := strconv.ParseBool(msg.Data["init"])

	e := Event{
		Value:     msg.Data["value"],
		Values:    msg.ValueMulti,
		IsInitial: isInitial,
		Key:       msg.Data["key"],
		Code:      msg.Data["code"],
		Repeat:    repeat,
		KeyCode:   keyCode,
		CharCode:  charCode,
		ShiftKey:  shiftKey,
		AltKey:    altKey,
		CtrlKey:   ctrlKey,
		MetaKey:   metaKey,
		Mouse:     msg.Mouse,
		File:      msg.File,
		Selected:  msg.Selected,
		Extra:     msg.Extra,
	}

	ids := strings.Split(msg.ID, ",")
	for i := range ids {
		id := ids[i]

		p.logger.Log(ctx, LevelTrace, "call event handler", "id", id)

		binding := p.findBinding(id)
		if binding == nil {
			p.logger.Error("unable to find binding", "id", id)

			continue
		}

		e.Binding = binding

		if binding.Handler == nil {
			p.logger.Error("binding handler nil", "id", id)

			p.removeBinding(id)

			break
		}

		// Hook
		for j := 0; j < len(p.hookBeforeEvent); j++ { //nolint:intrange // A hook can add another one
			ctx, e = p.hookBeforeEvent[j](ctx, e)
		}

		p.stats.handler.Store(reflect.ValueOf(e.Binding.Handler).Pointer())
		started := time.Now()

		warnIfSlow(e.Binding.Handler, func() { e.Binding.Handler(ctx, e) })

		p.stats.eventDone(time.Since(started))

		// Hook
		for j := 0; j < len(p.hookAfterEvent); j++ { //nolint:intrange // A hook can add another one
			ctx, e = p.hookAfterEvent[j](ctx, e)
		}

		// Once, do this after calling the handler so the developer can change their mind
		if e.Binding.Once {
			p.removeBinding(id)
			binding.Component.RemoveEventBinding(id)
		}

		// Auto Render?
		if e.Binding.Component.IsAutoRender() {
			Render(ctx)
		}
	}
}

// findBinding returns the event binding that the browser has for an ID, or nil.
func (p *Page) findBinding(id string) *EventBinding {
	if p.eventBindings == nil {
		return p.components.binding(id)
	}

	value, _ := p.eventBindings.Load(id)
	binding, _ := value.(*EventBinding)

	return binding
}

// removeBinding stops an event binding being found, without waiting for the next render.
func (p *Page) removeBinding(id string) {
	if p.eventBindings == nil {
		p.components.removeBinding(id)

		return
	}

	p.eventBindings.Delete(id)
}

func (p *Page) renderWS(ctx context.Context) ([]Diff, error) {
	old := p.DOMBrowser()
	oldGroup, _ := old.(*NodeGroup)

	tree, err := p.runDiffPipeline(ctx, io.Discard, oldGroup)
	if err != nil {
		return nil, fmt.Errorf("run pipeline: %w", err)
	}

	diffs, err := p.differ.Trees("doc", "", old, tree)
	if err != nil {
		return nil, fmt.Errorf("diff old and new tag trees: %w", err)
	}

	p.SetDOMBrowser(tree)

	return diffs, nil
}

func (p *Page) GetNodes() *NodeGroup {
	p.mu.RLock()
	defer p.mu.RUnlock()

	return p.getNodes()
}

func (p *Page) getNodes() *NodeGroup {
	return G(p.dom.docType, p.dom.html)
}

// Must be called with renderMu locked
// Will fail if plugins invalidate the tree
//
// It returns the components that are no longer on the page, they need to be unmounted.
func (p *Page) renderComponentWS(ctx context.Context, comp Componenter) []*pageComponent {
	// The browser would look for it using the new ID, a page render doesn't need to find it
	if p.components.changedID(comp) {
		return p.renderPageWS([]context.Context{ctx})
	}

	p.components.startRender()

	oldTag := p.GetBrowserNodeByID(comp.GetID())
	if oldTag == nil {
		p.logger.Error("render component ws: can't find component in tree", "id", comp.GetID(), "name", comp.GetName())

		return nil
	}

	newTreeNode, err := p.pipelineDiff.runNode(ctx, io.Discard, comp, oldTag)
	if err != nil {
		p.logger.Error("render component ws: pipeline run node", "id", comp.GetID(), "name", comp.GetName())

		return nil
	}

	var newTag *Tag

	newTags, ok := newTreeNode.(*NodeGroup)
	if ok && len(newTags.Get()) != 0 {
		newTag, ok = newTags.Get()[0].(*Tag)
	} else {
		newTag, ok = newTreeNode.(*Tag)
	}

	if !ok {
		p.logger.Error("render component ws: new node is not a tag, component, or group", "id", comp.GetID(), "name", comp.GetName())

		return nil
	}

	diffs, err := p.differ.Trees(comp.GetID(), "", oldTag, newTag)
	if err != nil {
		p.logger.Error("diff trees", "error", err, "id", comp.GetID(), "name", comp.GetName())

		return nil
	}

	if len(diffs) == 0 {
		return nil
	}

	before := map[string]struct{}{}
	componentIDs(oldTag, before)

	p.wsSend(ctx, p.diffsToMsg(diffs))

	p.mu.Lock()
	oldTag.mu.Lock()

	oldTag.name = newTag.name
	oldTag.void = newTag.void
	oldTag.attributes = newTag.attributes
	oldTag.nodes = newTag.nodes

	oldTag.mu.Unlock()
	p.mu.Unlock()

	return p.components.removedFrom(before, p.DOMBrowser())
}

func (p *Page) GetBrowserNodeByID(id string) *Tag {
	p.mu.RLock()
	defer p.mu.RUnlock()

	return p.findComponent(id, p.domBrowser)
}

func (p *Page) findComponent(id string, tree any) *Tag {
	switch v := tree.(type) {
	case *NodeGroup:
		g := v.Get()
		for i := range g {
			c := p.findComponent(id, g[i])
			if c != nil {
				return c
			}
		}
	case *Tag:
		if v.GetAttributeValue(AttrID) == id {
			return v
		}

		return p.findComponent(id, v.nodes)
	}

	return nil
}

func (p *Page) DOM() DOM {
	return p.dom
}

func (p *Page) PipelineDiff() *Pipeline {
	return p.pipelineDiff
}

func (p *Page) PipelineSSR() *Pipeline {
	return p.pipelineSSR
}

func (p *Page) HookBeforeEventAdd(hook func(context.Context, Event) (context.Context, Event)) {
	p.hookBeforeEvent = append(p.hookBeforeEvent, hook)
}

func (p *Page) HookAfterRenderAdd(hook func(ctx context.Context, diffs []Diff, send chan<- MessageWS)) {
	p.hookAfterRender = append(p.hookAfterRender, hook)
}

func (p *Page) HookCloseAdd(hook func(context.Context, *Page)) {
	p.hookClose = append(p.hookClose, hook)
}

func (p *Page) HookMountAdd(hook func(context.Context, *Page)) {
	p.hookMount = append(p.hookMount, hook)
}

func (p *Page) HookUnmountAdd(hook func(context.Context, *Page)) {
	p.hookUnmount = append(p.hookUnmount, hook)
}

func (p *Page) HookBeforeMountAdd(hook func(context.Context, *Page)) {
	p.hookBeforeMount = append(p.hookBeforeMount, hook)
}

func (p *Page) DOMBrowser() any {
	p.mu.RLock()
	defer p.mu.RUnlock()

	return p.domBrowser
}

func (p *Page) SetDOMBrowser(dom any) {
	p.mu.Lock()
	p.domBrowser = dom
	p.mu.Unlock()
}
