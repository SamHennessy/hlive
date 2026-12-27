package hlive

import (
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"log/slog"
	"regexp"
	"slices"
	"strconv"
	"sync"

	"github.com/tdewolff/minify/v2"
	"github.com/tdewolff/minify/v2/js"
)

//go:embed page.js
var PageJavaScript []byte

// Diff Diffs are from old to new
type Diff struct {
	// Root element, where to start the path search from, "doc" is a special case that means the browser document
	Root string
	// Position of each child
	Path      string
	Type      DiffType
	Tag       Tagger
	Text      *string
	Attribute *Attribute
	HTML      *HTML
	// Only for DiffMove, the position of the node after it's been moved
	Index int
	// Not used for render but for Lifecycle events
	Old any
}

// Minifying is slow compared to the rest of creating a Page, and the result never changes, so only do it once.
// Changes to PageJavaScript must be made before the first call to NewDiffer.
var pageJavaScriptMin = sync.OnceValue(func() []byte {
	m := minify.New()
	m.AddFuncRegexp(regexp.MustCompile("^(application|text)/(x-)?(java|ecma)script$"), js.Minify)
	jsMin, err := m.Bytes("application/javascript", PageJavaScript)
	if err != nil {
		LoggerDev.Error("NewDiffer: minify", "error", err)

		return PageJavaScript
	}

	return jsMin
})

// pageScript is the JavaScript as a node. Every page has it, so they all use the same one.
var pageScript = sync.OnceValue(func() HTML { return HTML(pageJavaScriptMin()) })

func NewDiffer() *Differ {
	return &Differ{
		logger: slog.New(slog.DiscardHandler),
		// Copy, as this is a public field that a caller could edit in place
		JavaScript: bytes.Clone(pageJavaScriptMin()),
	}
}

type Differ struct {
	logger     *slog.Logger
	JavaScript []byte
}

func (d *Differ) SetLogger(logger *slog.Logger) {
	d.logger = logger
}

// Trees diff two node tress
//
// Path: childIndex>childIndex
// Path: 0>1>3
//
// After tree copy you only have Tagger (with []Attribute), HTML, and strings. Then can be grouped in a NodeGroup
func (d *Differ) Trees(selector, path string, oldNode, newNode any) ([]Diff, error) {
	var diffs []Diff
	if err := d.trees(&diffs, selector, path, oldNode, newNode); err != nil {
		return nil, err
	}

	return diffs, nil
}

// trees adds to a single list, as each level of the tree making its own means copying them again and again.
func (d *Differ) trees(out *[]Diff, selector, path string, oldNode, newNode any) error {
	d.logger.Log(context.Background(), LevelTrace, "diffTrees", "sel", selector, "path", path)

	// The parts that haven't changed are shared by both trees, see walker
	oldPtr, isTag := oldNode.(*Tag)
	newPtr, isNewTag := newNode.(*Tag)

	if isTag && isNewTag && oldPtr == newPtr {
		return nil
	}

	// More nodes in new node
	if oldNode == nil && newNode != nil {
		*out = append(*out, diffCreate(selector, path, newNode)...)

		return nil
	}

	// Old node doesn't exist in new node
	if oldNode != nil && newNode == nil {
		*out = append(*out, Diff{
			Root: selector,
			Path: path,
			Type: DiffDelete,
			Old:  oldNode,
		})

		return nil
	}

	// Not the same type, remove current node and replace with new
	if !diffTreeNodeTypeMatch(oldNode, newNode) {
		*out = append(*out, Diff{
			Root: selector,
			Path: path,
			Type: DiffDelete,
			Old:  oldNode,
		})

		*out = append(*out, diffCreate(selector, path, newNode)...)

		return nil
	}

	switch v := oldNode.(type) {
	case *NodeGroup:
		oldList := v.Get()
		newNG, _ := newNode.(*NodeGroup)
		newList := newNG.group
		indexOffset := 0

		for i := range oldList {
			var n any
			if len(newList) > i {
				n = newList[i]
			}

			if err := d.trees(out, selector, path+strconv.Itoa(i-indexOffset), oldList[i], n); err != nil {
				return fmt.Errorf("diff NodeGroup: %w", err)
			}
		}
		// Any new elements?
	case string:
		newStr, _ := newNode.(string)

		// content doesn't match, update content
		if v != newStr {
			*out = append(*out, Diff{
				Root: selector,
				Path: path,
				Type: DiffUpdate,
				Text: &newStr,
			})
		}
	// The tree copy turns HTML into a pointer, see PipelineProcessorConvertToString
	case *HTML:
		newHTML, _ := newNode.(*HTML)

		// content doesn't match, update content
		if *v != *newHTML {
			*out = append(*out, Diff{
				Root: selector,
				Path: path,
				Type: DiffUpdate,
				HTML: newHTML,
			})
		}
	case Tagger:
		newTag, _ := newNode.(Tagger)

		return d.tags(out, selector, path, v, newTag)
	}

	return nil
}

func (d *Differ) tags(out *[]Diff, selector, path string, oldTag, newTag Tagger) error {
	// Different tag?
	if oldTag.GetName() != newTag.GetName() || oldTag.IsVoid() != newTag.IsVoid() {
		*out = append(*out, Diff{
			Root: selector,
			Path: path,
			Type: DiffUpdate,
			Tag:  newTag,
		})

		return nil
	}

	// Attributes
	// The browser doesn't care about the order as we use setAttribute and removeAttribute.

	oldAttrs := oldTag.GetAttributes()
	newAttrs := newTag.GetAttributes()

	// Update existing or create new
	for i := range newAttrs {
		oldAttr := findAttr(oldAttrs, newAttrs[i].GetName())

		if oldAttr == nil || newAttrs[i].GetValue() != oldAttr.GetValue() {
			dt := DiffUpdate
			if oldAttr == nil {
				dt = DiffCreate
			}

			*out = append(*out, Diff{
				Root:      selector,
				Path:      path,
				Type:      dt,
				Attribute: newAttrs[i].Clone(),
			})
		}
	}

	// Delete old attrs that have been removed
	for i := range oldAttrs {
		if findAttr(newAttrs, oldAttrs[i].GetName()) == nil {
			*out = append(*out, Diff{
				Root:      selector,
				Path:      path,
				Type:      DiffDelete,
				Attribute: oldAttrs[i].Clone(),
			})
		}
	}

	// Is this tag a component?
	if attr := findAttr(newAttrs, AttrID); attr != nil {
		selector = attr.GetValue()
		path = ""
	}

	oldPtr, isTag := oldTag.(*Tag)
	newPtr, isNewTag := newTag.(*Tag)

	if isTag && isNewTag && oldPtr.nodes == newPtr.nodes {
		return nil
	}

	if err := d.kids(out, selector, path, tagKids(oldTag), tagKids(newTag)); err != nil {
		return fmt.Errorf("tag diff kids: %w", err)
	}

	return nil
}

// findAttr returns the last one with the name, there are only ever a few so this is faster than a map.
func findAttr(attrs []Attributer, name string) Attributer {
	for _, attr := range slices.Backward(attrs) {
		if attr.GetName() == name {
			return attr
		}
	}

	return nil
}

// tagKids avoids the copy made by Tag.GetNodes.
func tagKids(tag Tagger) []any {
	if t, ok := tag.(*Tag); ok {
		t.mu.RLock()
		defer t.mu.RUnlock()

		return t.nodes.Get()
	}

	return tag.GetNodes().Get()
}

func diffCreate(compID, path string, el any) []Diff {
	switch v := el.(type) {
	case *NodeGroup:
		g := v.Get()
		diffs := make([]Diff, 0, len(g))

		for i := range g {
			diffs = append(diffs, diffCreate(compID, path, g[i])...)
		}

		return diffs
	case string:
		return []Diff{
			{
				Root: compID,
				Path: path,
				Type: DiffCreate,
				Text: &v,
			},
		}
	case *HTML:
		return []Diff{
			{
				Root: compID,
				Path: path,
				Type: DiffCreate,
				HTML: v,
			},
		}
	case Tagger:
		return []Diff{
			{
				Root: compID,
				Path: path,
				Type: DiffCreate,
				Tag:  v,
			},
		}
	case *Attribute:
		return []Diff{
			{
				Root:      compID,
				Path:      path,
				Type:      DiffCreate,
				Attribute: v,
			},
		}
	case nil:
		return nil
	default:
		panic(fmt.Sprintf("unexpected type: %#v", el))
	}
}

func diffTreeNodeTypeMatch(oldNode, newNode any) bool {
	switch oldNode.(type) {
	case *NodeGroup:
		_, ok := newNode.(*NodeGroup)

		return ok
	case string:
		_, ok := newNode.(string)

		return ok
	case *HTML:
		_, ok := newNode.(*HTML)

		return ok
	case Tagger:
		_, ok := newNode.(Tagger)

		return ok
	case nil:
		return false
	default:
		panic(fmt.Sprintf("unexpected type: %#v", oldNode))
	}
}
