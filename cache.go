package hlive

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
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
func PipelineProcessorRenderHashAndCache(logger *slog.Logger, renderer *Renderer, cache Cache) *PipelineProcessor {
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

		byteBuf := bytes.NewBuffer(nil)

		if err := renderer.HTML(byteBuf, node); err != nil {
			return node, fmt.Errorf("renderer.HTML: %w", err)
		}

		// Add hhash to the output
		doc := bytes.Replace(byteBuf.Bytes(), []byte(PageHashAttrTmpl), []byte(hhash), 1)

		if _, err := w.Write(doc); err != nil {
			return node, fmt.Errorf("write doc: %w", err)
		}

		return node, nil
	}

	return pp
}

// treeHash returns the same value for trees that the browser would show the same way. Attributes, styles, and classes can be
// in any order, as they often come from a map.
func treeHash(tree any) string {
	return fmt.Sprintf("%x", sha256.Sum256(appendNode(nil, tree)))
}

// appendNode adds everything about a node that matters to b.
func appendNode(b []byte, node any) []byte {
	switch v := node.(type) {
	case *NodeGroup:
		list := v.Get()
		for i := 0; i < len(list); i++ {
			b = appendNode(b, list[i])
		}
	case string:
		b = appendString(append(b, 't'), v)
	case *HTML:
		b = appendString(append(b, 'h'), string(*v))
	case Tagger:
		b = appendString(append(b, '<'), v.GetName())

		attrs := slices.Clone(v.GetAttributes())
		slices.SortFunc(attrs, func(a, b Attributer) int { return strings.Compare(a.GetName(), b.GetName()) })

		for i := 0; i < len(attrs); i++ {
			name, value := attrs[i].GetName(), attrs[i].GetValue()

			switch name {
			case "style":
				value = sortedParts(value, ";")
			case "class":
				value = sortedParts(value, " ")
			}

			b = appendString(append(b, 'a'), name)
			b = appendString(b, value)
		}

		b = append(appendNode(b, v.GetNodes()), '>')
	}

	return b
}

// appendString includes the length, so that text can't be mistaken for something else.
func appendString(b []byte, s string) []byte {
	b = strconv.AppendInt(b, int64(len(s)), base10)
	b = append(b, ':')

	return append(b, s...)
}

func sortedParts(value, separator string) string {
	parts := strings.Split(value, separator)
	slices.Sort(parts)

	return strings.Join(parts, separator)
}
