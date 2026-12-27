package main

import (
	"context"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivekit"
)

// Editor is the page. The browser does the editing, in a textarea with invisible text. Behind it is the same text with
// syntax colours, which we update each time the textarea changes. The textarea is as big as the text, and the two are
// scrolled together by the element around them.
type Editor struct {
	doc         *Document
	highlighter *Highlighter

	mu sync.Mutex
	// The current page, nil if there isn't one
	view *view
}

func NewEditor(doc *Document) *Editor {
	return &Editor{doc: doc, highlighter: NewHighlighter()}
}

func (e *Editor) Page(_ context.Context) *l.Page {
	v := &view{
		editor: e,
		text:   l.NewLockBox(e.doc.Text()),
		shown:  newShown(),
	}

	// The first page is sent with its colours
	v.setText(e.doc.Text())
	v.colour(e.highlighter.Lines(e.doc.Name(), e.doc.Text(), func() bool { return false }))

	v.input = l.C("textarea", l.Class("input"), l.Attrs{
		"spellcheck": "false", "autocapitalize": "off", "autocomplete": "off", "autocorrect": "off", "autofocus": "",
	}, v.text)

	v.input.Add(l.On("input", func(ctx context.Context, evt l.Event) {
		e.doc.SetText(evt.Value)
		v.update(ctx)
	}))

	v.root = l.CM("div", l.Class("editor"),
		l.T("div", l.Class("editor-body"),
			l.T("div", l.Class("highlight"), l.Attrs{"aria-hidden": "true"}, v.shown),
			v.input,
		),
	)

	v.root.SetMount(func(ctx context.Context) {
		v.ctx = ctx

		e.mu.Lock()
		e.view = v
		e.mu.Unlock()
	})

	page := l.NewPage()
	page.DOM().Title().Add("Editor")
	page.DOM().Head().Add(
		l.T("link", l.Attrs{"rel": "stylesheet", "href": "/assets/theme.css"}),
		l.T("link", l.Attrs{"rel": "stylesheet", "href": "/assets/app.css"}),
		l.T("script", l.Attrs{"src": "/assets/editor.js", "defer": ""}),
	)
	page.DOM().Body().Add(v.root)

	return page
}

// Reload shows the document again, after a file has been opened.
func (e *Editor) Reload() {
	e.mu.Lock()
	v := e.view
	e.mu.Unlock()

	if v == nil {
		return
	}

	l.Do(v.ctx, func(ctx context.Context) {
		v.text.Set(e.doc.Text())
		// A browser ignores changes to the text of a textarea that's been typed in, without this
		v.input.Add(hlivekit.ResetField())
		v.root.Add(hlivekit.ScrollTop(0))
		v.update(ctx)

		// It scrolls each time the page changes, so it's taken off once it's been sent
		l.Do(ctx, func(context.Context) {
			hlivekit.ScrollTopRemove(v.root)
		})
	})
}

func newShown() *l.NodeBox[*l.NodeGroup] {
	return l.Box(l.G())
}

// view is what changes on a page. It's only used by the page's session, so it doesn't need a lock.
type view struct {
	editor *Editor
	// The page's session
	ctx   context.Context
	root  *l.ComponentMountable
	input *l.Component
	// What the textarea starts with
	text *l.LockBox[string]
	// The coloured copy of the text
	shown *l.NodeBox[*l.NodeGroup]
	lines []line
	// How many times the text has changed
	rev    atomic.Int64
	lastID int
}

// line is one line of the coloured copy. The ID lets HLive match up the lines when some are added or removed, so it only
// has to send those. An element is never changed, a line that hasn't changed keeps its element, and HLive skips it.
type line struct {
	id   string
	text string
	// What the element was made from
	segments []segment
	el       *l.Tag
}

// update shows the document's text. The lines that changed aren't coloured until the parser has caught up, so that
// typing never has to wait for it.
func (v *view) update(ctx context.Context) {
	text, name := v.editor.doc.Text(), v.editor.doc.Name()

	v.setText(text)

	rev := v.rev.Load()
	stale := func() bool { return v.rev.Load() != rev }

	l.Async(ctx,
		func(context.Context) ([][]segment, error) {
			return v.editor.highlighter.Lines(name, text, stale), nil
		},
		func(_ context.Context, lines [][]segment, _ error) {
			if !stale() {
				v.colour(lines)
			}
		})
}

// setText keeps the lines that are the same, with the colours they had.
func (v *view) setText(text string) {
	v.rev.Add(1)

	texts := strings.Split(text, "\n")
	old := v.lines

	// What's the same at the start and the end
	start := 0
	for start < len(old) && start < len(texts) && old[start].text == texts[start] {
		start++
	}

	end := 0
	for end < len(old)-start && end < len(texts)-start && old[len(old)-1-end].text == texts[len(texts)-1-end] {
		end++
	}

	lines := make([]line, 0, len(texts))
	lines = append(lines, old[:start]...)

	for i := start; i < len(texts)-end; i++ {
		ln := line{text: texts[i]}

		// A changed line keeps its ID, so that it's updated and not replaced. It also keeps its colours, until the
		// parser tells us what they really are, or it would lose them for a moment each time something is typed.
		if i < len(old)-end {
			ln.id = old[i].id
			ln.segments = carrySegments(old[i].segments, old[i].text, ln.text)
		} else {
			if ln.text != "" {
				ln.segments = []segment{{text: ln.text}}
			}

			v.lastID++
			ln.id = "line" + strconv.Itoa(v.lastID)
		}

		ln.el = newLineElement(ln)
		lines = append(lines, ln)
	}

	v.lines = append(lines, old[len(old)-end:]...)
	v.show()
}

// colour is passed the segments of every line.
func (v *view) colour(lines [][]segment) {
	if len(lines) != len(v.lines) {
		return
	}

	for i := range lines {
		if sameSegments(v.lines[i].segments, lines[i]) {
			continue
		}

		v.lines[i].segments = lines[i]
		v.lines[i].el = newLineElement(v.lines[i])
	}

	v.show()
}

func (v *view) show() {
	els := make([]any, len(v.lines))
	for i := range v.lines {
		els[i] = v.lines[i].el
	}

	v.shown.Set(l.G(els...))
}

func newLineElement(ln line) *l.Tag {
	el := l.T("div", l.Attrs{l.AttrID: ln.id}, l.Class("line"))

	for _, seg := range ln.segments {
		if seg.class == "" {
			el.Add(seg.text)
		} else {
			el.Add(l.T("span", l.Class(seg.class), seg.text))
		}
	}

	return el
}

func sameSegments(a, b []segment) bool {
	if len(a) != len(b) {
		return false
	}

	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}

	return true
}
