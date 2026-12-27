package hlive

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash"
	"io"
	"log/slog"
	"slices"
	"strconv"
	"strings"

	"github.com/vmihailenco/msgpack/v5"
)

const (
	PageHashAttr     = "data-hlive-hash"
	PageHashAttrTmpl = "{data-hlive-hash}"
)

const (
	msgpackExtHTML int8 = iota
	msgpackExtTag
	msgpackExtAttr
	msgpackExtNodeGroup
)

func init() { //nolint:gochecknoinits // msgpack needs to know about these before anything uses it
	msgpack.RegisterExt(msgpackExtHTML, (*HTML)(nil))
	msgpack.RegisterExt(msgpackExtTag, (*Tag)(nil))
	msgpack.RegisterExt(msgpackExtAttr, (*Attribute)(nil))
	msgpack.RegisterExt(msgpackExtNodeGroup, (*NodeGroup)(nil))
}

// Cache allow cache adapters to be used in HLive
type Cache interface {
	Get(key any) (value any, hit bool)
	Set(key any, value any)
}

// PipelineProcessorRenderHashAndCache adds a hash of the tree to the page. When the browser connects, it's used to check that
// we know what the browser has. If there's a cache then the tree is added to it, so that it doesn't have to be made again.
func PipelineProcessorRenderHashAndCache(logger *slog.Logger, _ *Renderer, cache Cache) *PipelineProcessor {
	pp := NewPipelineProcessor(PipelineProcessorKeyRenderer)

	pp.AfterWalk = func(_ context.Context, w io.Writer, node *NodeGroup) (*NodeGroup, error) {
		// When a browser connects we only need the tree, it already has the HTML
		needHTML := w != io.Discard
		if !needHTML && cache == nil {
			return node, nil
		}

		hhash := treeHash(node)

		if cache != nil {
			if nodeBytes, err := msgpack.Marshal(node); err != nil {
				logger.Error("PipelineProcessorRenderHashAndCache: msgpack.Marshal", "error", err)
			} else {
				cache.Set(hhash, nodeBytes)
				logger.Debug("cache set", "hhash", hhash, "size", len(nodeBytes)/bytesPerKB)
			}
		}

		if !needHTML {
			return node, nil
		}

		hw := newHTMLWriter()
		defer hw.done()

		if err := hw.node(node); err != nil {
			return node, fmt.Errorf("renderer.HTML: %w", err)
		}

		// Add hhash to the output, without making another copy of it
		before, after, found := bytes.Cut(hw.b, []byte(PageHashAttrTmpl))

		parts := [][]byte{before}
		if found {
			parts = [][]byte{before, []byte(hhash), after}
		}

		for i := range parts {
			if _, err := w.Write(parts[i]); err != nil {
				return node, fmt.Errorf("write doc: %w", err)
			}
		}

		return node, nil
	}

	return pp
}

// treeHash returns the same value for trees that the browser would show the same way. Attributes, styles, and classes can be
// in any order, as they often come from a map.
func treeHash(tree any) string {
	// Enough for most tags, so the hash is given a lot at once
	const bufferSize = 4096

	th := &treeHasher{h: sha256.New(), b: make([]byte, 0, bufferSize)}
	th.node(tree)
	th.flush()

	return hex.EncodeToString(th.h.Sum(nil))
}

// treeHasher gives the hash everything about a tree that matters, a part at a time. A copy of all of it would be as big as
// the page.
type treeHasher struct {
	h hash.Hash
	b []byte
	// The nodes that we're in the middle of, to avoid making a new list for each tag
	stack []any
	// The attributes of the current tag, they have to be sorted
	attrs []Attributer
}

func (th *treeHasher) flush() {
	th.h.Write(th.b)
	th.b = th.b[:0]
}

func (th *treeHasher) node(node any) {
	if len(th.b) >= cap(th.b)/2 {
		th.flush()
	}

	switch v := node.(type) {
	case *NodeGroup:
		th.group(v)
	case string:
		th.b = appendString(append(th.b, 't'), v)
	case *HTML:
		th.b = appendString(append(th.b, 'h'), string(*v))
	case Tagger:
		th.b = appendString(append(th.b, '<'), v.GetName())

		kids := th.tagAttrs(v)
		slices.SortFunc(th.attrs, func(a, b Attributer) int { return strings.Compare(a.GetName(), b.GetName()) })

		for i := range th.attrs {
			name, value := th.attrs[i].GetName(), th.attrs[i].GetValue()

			switch name {
			case "style":
				value = sortedParts(value, ";")
			case "class":
				value = sortedParts(value, " ")
			}

			th.b = appendString(append(th.b, 'a'), name)
			th.b = appendString(th.b, value)
		}

		clear(th.attrs)
		th.group(kids)
		th.b = append(th.b, '>')
	}
}

// tagAttrs sets attrs to a copy of the tag's attributes, and returns its children.
func (th *treeHasher) tagAttrs(tag Tagger) *NodeGroup {
	// A tag in a tree made by walker has all of its attributes in the list
	if t, ok := tag.(*Tag); ok && t != nil {
		t.mu.RLock()
		plain := len(t.cssOrder) == 0 && len(t.styleOrder) == 0

		if plain {
			th.attrs = append(th.attrs[:0], t.attributes...)
		}

		kids := t.nodes
		t.mu.RUnlock()

		if plain {
			return kids
		}
	}

	th.attrs = append(th.attrs[:0], tag.GetAttributes()...)

	return tag.GetNodes()
}

func (th *treeHasher) group(group *NodeGroup) {
	if group == nil {
		return
	}

	start := len(th.stack)
	th.stack = group.appendTo(th.stack)
	end := len(th.stack)

	for i := start; i < end; i++ {
		th.node(th.stack[i])
	}

	clear(th.stack[start:end])
	th.stack = th.stack[:start]
}

// appendString includes the length, so that text can't be mistaken for something else.
func appendString(b []byte, s string) []byte {
	b = strconv.AppendInt(b, int64(len(s)), base10)
	b = append(b, ':')

	return append(b, s...)
}

func sortedParts(value, separator string) string {
	// Nearly always, a single class
	if !strings.Contains(value, separator) {
		return value
	}

	parts := strings.Split(value, separator)
	slices.Sort(parts)

	return strings.Join(parts, separator)
}
