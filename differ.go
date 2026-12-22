package hlive

import (
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"log/slog"
	"regexp"
	"strconv"
	"strings"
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

	d.logger.Log(context.Background(), LevelTrace, "diffTrees", "sel", selector, "path", path)

	// More nodes in new node
	if oldNode == nil && newNode != nil {
		diffs = append(diffs, diffCreate(selector, path, newNode)...)

		return diffs, nil
	}

	// Old node doesn't exist in new node
	if oldNode != nil && newNode == nil {
		diffs = append(diffs, Diff{
			Root: selector,
			Path: path,
			Type: DiffDelete,
			Old:  oldNode,
		})

		return diffs, nil
	}

	// Not the same type, remove current node and replace with new
	if !diffTreeNodeTypeMatch(oldNode, newNode) {
		diffs = append(diffs, Diff{
			Root: selector,
			Path: path,
			Type: DiffDelete,
			Old:  oldNode,
		})

		diffs = append(diffs, diffCreate(selector, path, newNode)...)

		return diffs, nil
	}

	switch v := oldNode.(type) {
	case *NodeGroup:
		oldList := v.Get()
		newNG, _ := newNode.(*NodeGroup)
		newList := newNG.group
		indexOffset := 0

		for i := 0; i < len(oldList); i++ {
			var n any
			if len(newList) > i {
				n = newList[i]
			}

			subDiffs, err := d.Trees(selector, path+strconv.Itoa(i-indexOffset), oldList[i], n)
			if err != nil {
				return nil, fmt.Errorf("diff NodeGroup: %w", err)
			}

			diffs = append(diffs, subDiffs...)
		}
		// Any new elements?
	case string:
		newStr, _ := newNode.(string)

		// content doesn't match, update content
		if v != newStr {
			diffs = append(diffs, Diff{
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
			diffs = append(diffs, Diff{
				Root: selector,
				Path: path,
				Type: DiffUpdate,
				HTML: newHTML,
			})
		}
	case Tagger:
		newTag, _ := newNode.(Tagger)

		// Different tag?
		if v.GetName() != newTag.GetName() || v.IsVoid() != newTag.IsVoid() {
			diffs = append(diffs, Diff{
				Root: selector,
				Path: path,
				Type: DiffUpdate,
				Tag:  newTag,
			})

			return diffs, nil
		}

		// Attributes
		// The browser doesn't care about the order as we use setAttribute and removeAttribute.

		oldAttrs := v.GetAttributes()
		newAttrs := newTag.GetAttributes()

		// exists maps helps us know if we should delete or update
		oldAttrsMap := map[string]Attributer{}
		for i := 0; i < len(oldAttrs); i++ {
			oldAttrsMap[oldAttrs[i].GetName()] = oldAttrs[i]
		}

		newAttrsMap := map[string]Attributer{}

		for i := 0; i < len(newAttrs); i++ {
			newAttrsMap[newAttrs[i].GetName()] = newAttrs[i]
		}

		// Update existing or create new
		for i := 0; i < len(newAttrs); i++ {
			oldAttr, exits := oldAttrsMap[newAttrs[i].GetName()]

			if !exits || newAttrs[i].GetValue() != oldAttr.GetValue() {
				dt := DiffUpdate
				if !exits {
					dt = DiffCreate
				}

				diffs = append(diffs, Diff{
					Root:      selector,
					Path:      path,
					Type:      dt,
					Attribute: newAttrs[i].Clone(),
				})
			}
		}

		// Delete old attrs that have been removed
		for i := 0; i < len(oldAttrs); i++ {
			_, exits := newAttrsMap[oldAttrs[i].GetName()]
			if !exits {
				diffs = append(diffs, Diff{
					Root:      selector,
					Path:      path,
					Type:      DiffDelete,
					Attribute: oldAttrs[i].Clone(),
				})
			}
		}

		// Is this tag a component?
		// TODO: add tests to ensure this always works
		if attr, exits := newAttrsMap[AttrID]; exits {
			selector = attr.GetValue()
			path = ""
		}

		oldKids := v.GetNodes().Get()
		newKids := newTag.GetNodes().Get()

		// Loop old kids
		i := 0
		for ; i < len(oldKids); i++ {
			var newKid any
			if i < len(newKids) {
				newKid = newKids[i]
			}

			kidDiffs, err := d.Trees(selector, path+">"+strconv.Itoa(i), oldKids[i], newKid)
			if err != nil {
				return nil, fmt.Errorf("tag diff kids: %w", err)
			}

			// Reverse order delete batches
			// TODO: make tests
			if len(kidDiffs) > 1 {
				var (
					newKids     = make([]Diff, 0, len(kidDiffs))
					deleteBatch []Diff
				)

				for j := 0; j < len(kidDiffs); j++ {
					// Vars
					var (
						// this diff
						isEndOfLoop   = len(kidDiffs)-1 == j
						thisDiffIsDel = kidDiffs[j].Type == DiffDelete

						// Init for next diff
						nextPathGreater = false
						nextDiffIsDel   = false
						// other
						batchStarted = len(deleteBatch) != 0
					)
					// Next diff vars
					if !isEndOfLoop {
						nextPathGreater = pathGreater(kidDiffs[j+1].Path, kidDiffs[j].Path)
						nextDiffIsDel = kidDiffs[j+1].Type == DiffDelete
					}

					// Next in batch
					if batchStarted {
						deleteBatch = append(deleteBatch, kidDiffs[j])
						// Start of a batch?
					} else if thisDiffIsDel && nextDiffIsDel && nextPathGreater {
						deleteBatch = append(deleteBatch, kidDiffs[j])
					} else {
						newKids = append(newKids, kidDiffs[j])
					}

					// end of a batch?
					if batchStarted && (!nextDiffIsDel || !nextPathGreater) {
						// Reverse
						for k := len(deleteBatch) - 1; k >= 0; k-- {
							newKids = append(newKids, deleteBatch[k])
						}
						// Clear batch
						deleteBatch = nil
						// Add normally
					}
				}

				kidDiffs = newKids
			}

			diffs = append(diffs, kidDiffs...)
		}

		// Any extra new kids?
		for ; i < len(newKids); i++ {
			diffs = append(diffs, diffCreate(selector, path+">"+strconv.Itoa(i), newKids[i])...)
		}
	}

	return diffs, nil
}

func diffCreate(compID, path string, el any) []Diff {
	switch v := el.(type) {
	case *NodeGroup:
		g := v.Get()
		var diffs []Diff
		for i := 0; i < len(g); i++ {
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
		panic(fmt.Errorf("unexpected type: %#v", el))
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

// Is path a great than path b
func pathGreater(pathA, pathB string) bool {
	aPartsStr := strings.Split(pathA, ">")
	aParts := make([]int, len(aPartsStr))
	for i := 0; i < len(aPartsStr); i++ {
		aParts[i], _ = strconv.Atoi(aPartsStr[i])
	}

	bPartsStr := strings.Split(pathB, ">")
	bParts := make([]int, len(bPartsStr))
	for i := 0; i < len(bPartsStr); i++ {
		bParts[i], _ = strconv.Atoi(bPartsStr[i])
	}

	return pathGreaterLoop(aParts, bParts)
}

func pathGreaterLoop(pathA, pathB []int) bool {
	if len(pathA) != 0 && len(pathB) == 0 {
		return false
	}

	if len(pathA) == 0 {
		return false
	}

	if pathA[0] > pathB[0] {
		return true
	}

	if pathA[0] < pathB[0] {
		return false
	}

	// If we are here then this level of the path is equal, go to the next level
	return pathGreaterLoop(pathA[1:], pathB[1:])
}

// Is path a great than path b
func pathLesser(pathA, pathB string) bool {
	aPartsStr := strings.Split(pathA, ">")
	aParts := make([]int, len(aPartsStr))
	for i := 0; i < len(aPartsStr); i++ {
		aParts[i], _ = strconv.Atoi(aPartsStr[i])
	}

	bPartsStr := strings.Split(pathB, ">")
	bParts := make([]int, len(bPartsStr))
	for i := 0; i < len(bPartsStr); i++ {
		bParts[i], _ = strconv.Atoi(bPartsStr[i])
	}

	return pathLesserLoop(aParts, bParts)
}

func pathLesserLoop(pathA, pathB []int) bool {
	if len(pathA) != 0 && len(pathB) == 0 {
		return true
	}

	if len(pathA) == 0 {
		return false
	}

	if pathA[0] > pathB[0] {
		return false
	}

	if pathA[0] < pathB[0] {
		return true
	}

	// If we are here then this level of the path is equal, go to the next level
	return pathLesserLoop(pathA[1:], pathB[1:])
}
