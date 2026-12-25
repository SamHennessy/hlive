package hlive

import (
	"fmt"
	"io"
	"log/slog"
	"strconv"
	"sync"
)

func NewRenderer() *Renderer {
	return &Renderer{
		log: slog.New(slog.DiscardHandler),
	}
}

type Renderer struct {
	log *slog.Logger
}

func (r *Renderer) SetLogger(logger *slog.Logger) {
	r.log = logger
}

// HTML renders items that can be render to valid HTML nodes
func (r *Renderer) HTML(w io.Writer, el any) error {
	hw := newHTMLWriter()
	defer hw.done()

	if err := hw.node(el); err != nil {
		return err
	}

	if _, err := w.Write(hw.b); err != nil {
		return fmt.Errorf("html write: %w", err)
	}

	return nil
}

// numberText returns false if el isn't a number, or a pointer to one. It's empty for a nil pointer.
func numberText(el any) (string, bool) {
	switch v := el.(type) {
	case int:
		return strconv.Itoa(v), true
	case int8:
		return strconv.Itoa(int(v)), true
	case int16:
		return strconv.Itoa(int(v)), true
	case int32:
		return strconv.Itoa(int(v)), true
	case int64:
		return strconv.FormatInt(v, base10), true
	case uint:
		return strconv.FormatUint(uint64(v), base10), true
	case uint8:
		return strconv.FormatUint(uint64(v), base10), true
	case uint16:
		return strconv.FormatUint(uint64(v), base10), true
	case uint32:
		return strconv.FormatUint(uint64(v), base10), true
	case uint64:
		return strconv.FormatUint(v, base10), true
	case float32:
		return strconv.FormatFloat(float64(v), 'f', -1, bit32), true
	case float64:
		return strconv.FormatFloat(v, 'f', -1, bit64), true
	case *int:
		return pointerText(v)
	case *int8:
		return pointerText(v)
	case *int16:
		return pointerText(v)
	case *int32:
		return pointerText(v)
	case *int64:
		return pointerText(v)
	case *uint:
		return pointerText(v)
	case *uint8:
		return pointerText(v)
	case *uint16:
		return pointerText(v)
	case *uint32:
		return pointerText(v)
	case *uint64:
		return pointerText(v)
	case *float32:
		return pointerText(v)
	case *float64:
		return pointerText(v)
	}

	return "", false
}

func pointerText[T any](v *T) (string, bool) {
	if v == nil {
		return "", true
	}

	return numberText(*v)
}

// Attribute renders an Attribute to it's HTML string representation
// While it's possible to have HTML attributes without values it simplifies things if we always have a value
func (r *Renderer) Attribute(attrs []Attributer, w io.Writer) error {
	hw := newHTMLWriter()
	defer hw.done()

	for i := range attrs {
		hw.attr(attrs[i])
	}

	if _, err := w.Write(hw.b); err != nil {
		return fmt.Errorf("write: %w", err)
	}

	return nil
}

// htmlWriter makes the HTML for a tree in a single buffer. It doesn't copy what it reads, as that's most of the work for a
// large tree.
type htmlWriter struct {
	b []byte
	// The nodes that we're in the middle of, to avoid making a new list for each tag
	stack []any
}

var htmlWriters = sync.Pool{New: func() any { return &htmlWriter{} }} //nolint:gochecknoglobals // a pool has to be shared

func newHTMLWriter() *htmlWriter {
	hw, _ := htmlWriters.Get().(*htmlWriter)

	return hw
}

// done lets the buffer be used again, nothing can use b after this.
func (hw *htmlWriter) done() {
	// A single huge page shouldn't keep that much memory for good
	const keepLimit = 1 << 20

	if cap(hw.b) > keepLimit {
		hw.b = nil
	}

	hw.b = hw.b[:0]
	clear(hw.stack[:cap(hw.stack)])
	hw.stack = hw.stack[:0]

	htmlWriters.Put(hw)
}

func (hw *htmlWriter) node(el any) error {
	switch v := el.(type) {
	case nil:
		return nil
	case *string:
		if v != nil {
			hw.text(*v)
		}
	case string:
		hw.text(v)
	case *HTML:
		if v != nil {
			hw.b = append(hw.b, *v...)
		}
	case HTML:
		hw.b = append(hw.b, v...)
	case Tagger:
		return hw.tag(v)
	// I don't think this is possible anymore
	case []any:
		for i := range v {
			if err := hw.node(v[i]); err != nil {
				return err
			}
		}
	case *NodeGroup:
		return hw.group(v)
	default:
		text, ok := numberText(el)
		if !ok {
			return ErrRenderElement
		}

		hw.b = append(hw.b, text...)
	}

	return nil
}

func (hw *htmlWriter) group(group *NodeGroup) error {
	if group == nil {
		LoggerDev.Error("nil call", "callers", CallerStackStr())

		return nil
	}

	// We can't hold the lock while we use them, as reading a node can lock anything
	start := len(hw.stack)
	hw.stack = group.appendTo(hw.stack)
	end := len(hw.stack)

	defer func() {
		clear(hw.stack[start:end])
		hw.stack = hw.stack[:start]
	}()

	for i := start; i < end; i++ {
		if err := hw.node(hw.stack[i]); err != nil {
			return err
		}
	}

	return nil
}

func (hw *htmlWriter) tag(tag Tagger) error {
	name := tag.GetName()

	hw.b = append(hw.b, '<')
	hw.b = append(hw.b, name...)

	var kids *NodeGroup

	if t := plainTag(tag); t == nil || !hw.plainAttrs(t, &kids) {
		attrs := tag.GetAttributes()
		for i := range attrs {
			hw.attr(attrs[i])
		}

		kids = tag.GetNodes()
	}

	hw.b = append(hw.b, '>')

	if tag.IsVoid() {
		return nil
	}

	if kids != nil {
		if err := hw.group(kids); err != nil {
			return fmt.Errorf("render nodes for: %s: %w", name, err)
		}
	}

	hw.b = append(hw.b, '<', '/')
	hw.b = append(hw.b, name...)
	hw.b = append(hw.b, '>')

	return nil
}

// plainAttrs writes the attributes of one of our own tags, without the copy that GetAttributes makes. It returns false,
// having done nothing, if any of them could be something that has its own locks.
func (hw *htmlWriter) plainAttrs(t *Tag, kids **NodeGroup) bool {
	t.mu.RLock()
	defer t.mu.RUnlock()

	for i := range t.attributes {
		if attr, ok := t.attributes[i].(*Attribute); !ok || attr == nil {
			return false
		}
	}

	for i := range t.attributes {
		hw.attr(t.attributes[i])
	}

	// The same as GetAttributes
	if len(t.cssOrder) != 0 {
		hw.b = append(hw.b, ` class="`...)

		for i := range t.cssOrder {
			if i != 0 {
				hw.b = append(hw.b, ' ')
			}

			hw.b = appendEscaped(hw.b, t.cssOrder[i])
		}

		hw.b = append(hw.b, '"')
	}

	if len(t.styleOrder) != 0 {
		hw.b = append(hw.b, ` style="`...)

		for i := range t.styleOrder {
			value := t.styleValues[t.styleOrder[i]]
			if value == nil {
				continue
			}

			hw.b = appendEscaped(hw.b, t.styleOrder[i])
			hw.b = append(hw.b, ':')
			hw.b = appendEscaped(hw.b, value.Get())
			hw.b = append(hw.b, ';')
		}

		hw.b = append(hw.b, '"')
	}

	*kids = t.nodes

	return true
}

func (hw *htmlWriter) attr(attr Attributer) {
	hw.b = append(hw.b, ' ')
	hw.b = append(hw.b, attr.GetName()...)
	hw.b = append(hw.b, '=', '"')

	if attr.IsNoEscapeString() {
		hw.b = append(hw.b, attr.GetValue()...)
	} else {
		hw.b = appendEscaped(hw.b, attr.GetValue())
	}

	hw.b = append(hw.b, '"')
}

func (hw *htmlWriter) text(text string) {
	hw.b = appendEscaped(hw.b, text)
}

// appendEscaped does the same as html.EscapeString, without making a new string.
func appendEscaped(b []byte, s string) []byte {
	start := 0

	for i := range len(s) {
		var entity string

		switch s[i] {
		case '&':
			entity = "&amp;"
		case '\'':
			entity = "&#39;"
		case '<':
			entity = "&lt;"
		case '>':
			entity = "&gt;"
		case '"':
			entity = "&#34;"
		default:
			continue
		}

		b = append(b, s[start:i]...)
		b = append(b, entity...)
		start = i + 1
	}

	return append(b, s[start:]...)
}
