package hlive

import (
	"context"
	"io"
	"strconv"
	"sync"
	"time"
)

const (
	PipelineProcessorKeyStripHLiveAttrs      = "hlive_strip_hlive_attr"
	PipelineProcessorKeyRenderer             = "hlive_renderer"
	PipelineProcessorKeyEventBindingCache    = "hlive_eb"
	PipelineProcessorKeyAttributePluginMount = "hlive_attr_mount"
	PipelineProcessorKeyMount                = "hlive_mount"
	PipelineProcessorKeyUnmount              = "hlive_unmount"
	PipelineProcessorKeyID                   = "hlive_id"
	PipelineProcessorKeyConvertToString      = "hlive_conv_str"
)

type PipelineProcessor struct {
	// Will replace an existing processor with the same key. An empty string won't error.
	Key             string
	Disabled        bool
	BeforeWalk      PipeNodegroupHandler
	OnSimpleNode    PipeNodeHandler
	BeforeTagger    PipeTaggerHandler
	BeforeAttribute PipeAttributerHandler
	AfterAttribute  PipeAttributerHandler
	AfterTagger     PipeTagHandler
	AfterWalk       PipeNodegroupHandler
	// BeforeAttribute only does something for an AttributePluginer
	onlyPlugins bool
}

func NewPipelineProcessor(key string) *PipelineProcessor {
	return &PipelineProcessor{Key: key}
}

// noSession is for processors that aren't connected to a page
func noSession() context.Context { return nil }

// PipelineProcessorEventBindingCache adds event bindings to the cache. It doesn't know when a component has been removed,
// so its bindings will stay in the cache.
func PipelineProcessorEventBindingCache(cache *sync.Map) *PipelineProcessor {
	return pipelineProcessorEventBindingCache(cache, newPageComponents(noSession))
}

func pipelineProcessorEventBindingCache(cache *sync.Map, components *pageComponents) *PipelineProcessor {
	pp := NewPipelineProcessor(PipelineProcessorKeyEventBindingCache)

	pp.BeforeTagger = func(_ context.Context, _ io.Writer, tag Tagger) (Tagger, error) {
		if comp, ok := tag.(Componenter); ok && comp.GetID() != "" {
			item, _ := components.seen(comp)

			// Nearly always, and GetEventBindings makes a copy
			if c := plainComponent(comp); c != nil {
				if current, ok := components.currentBindings(item, cache); ok && c.sameBindings(current) {
					return tag, nil
				}
			}

			components.setBindings(item, cache, comp.GetEventBindings())
		}

		return tag, nil
	}

	return pp
}

// PipelineProcessorMount gives components an ID, and calls Mount. It doesn't know when a component has been removed, so
// Mount is only called once.
func PipelineProcessorMount() *PipelineProcessor {
	return pipelineProcessorMount(newPageComponents(noSession))
}

func pipelineProcessorMount(components *pageComponents) *PipelineProcessor {
	pp := NewPipelineProcessor(PipelineProcessorKeyMount)

	pp.BeforeTagger = func(ctx context.Context, _ io.Writer, tag Tagger) (Tagger, error) {
		if comp, ok := tag.(UniqueTagger); ok {
			if item, isNew := components.seen(comp); isNew {
				components.mount(ctx, item)
			}
		}

		return tag, nil
	}

	return pp
}

// pipelineProcessorID gives components an ID without mounting them, so that it's already in the HTML when the browser
// connects. They're numbered in the order that they're on the page, so it's the same each time that the page is made.
func pipelineProcessorID(components *pageComponents) *PipelineProcessor {
	pp := NewPipelineProcessor(PipelineProcessorKeyID)

	pp.BeforeTagger = func(_ context.Context, _ io.Writer, tag Tagger) (Tagger, error) {
		if comp, ok := tag.(UniqueTagger); ok {
			components.setID(comp)
		}

		return tag, nil
	}

	return pp
}

// PipelineProcessorUnmount calls Unmount on the components that are still on the page when it's closed. The page calls it
// for those that are removed before then.
func PipelineProcessorUnmount(page *Page) *PipelineProcessor {
	page.hookClose = append(page.hookClose, func(ctx context.Context, page *Page) {
		page.unmount(ctx, page.components.close())
	})

	pp := NewPipelineProcessor(PipelineProcessorKeyUnmount)

	pp.BeforeTagger = func(_ context.Context, _ io.Writer, tag Tagger) (Tagger, error) {
		if comp, ok := tag.(Unmounter); ok && comp.GetID() != "" {
			page.components.seen(comp)
		}

		return tag, nil
	}

	return pp
}

func PipelineProcessorRenderer(renderer *Renderer) *PipelineProcessor {
	pp := NewPipelineProcessor(PipelineProcessorKeyRenderer)

	pp.AfterWalk = func(_ context.Context, w io.Writer, node *NodeGroup) (*NodeGroup, error) {
		LoggerDev.Debug("HTML Start")
		t := time.Now()
		defer func() {
			LoggerDev.Debug("HTML Done", "dur", time.Since(t))
		}()

		return node, renderer.HTML(w, node)
	}

	return pp
}

func PipelineProcessorConvertToString() *PipelineProcessor {
	pp := NewPipelineProcessor(PipelineProcessorKeyConvertToString)

	pp.OnSimpleNode = func(_ context.Context, _ io.Writer, node any) (any, error) {
		switch v := node.(type) {
		case nil:
			return nil, nil //nolint:nilnil // nothing to show
		case string:
			if v == "" {
				return nil, nil //nolint:nilnil // nothing to show
			}

			return node, nil
		case int:
			return strconv.Itoa(v), nil
		case int64:
			return strconv.FormatInt(v, base10), nil
		case uint64:
			return strconv.FormatUint(v, base10), nil
		case float64:
			return strconv.FormatFloat(v, 'f', -1, bit64), nil
		case float32:
			return strconv.FormatFloat(float64(v), 'f', -1, bit32), nil
		case int8:
			return strconv.FormatInt(int64(v), base10), nil
		case int16:
			return strconv.FormatInt(int64(v), base10), nil
		case int32:
			return strconv.FormatInt(int64(v), base10), nil
		case uint:
			return strconv.FormatUint(uint64(v), base10), nil
		case uint8:
			return strconv.FormatUint(uint64(v), base10), nil
		case uint16:
			return strconv.FormatUint(uint64(v), base10), nil
		case uint32:
			return strconv.FormatUint(uint64(v), base10), nil
		// HTML need to be a pointer to allow for msgpack to keep its type
		case HTML:
			return &v, nil
		default:
			return v, nil
		}
	}

	return pp
}

func PipelineProcessorAttributePluginMount(page *Page) *PipelineProcessor {
	cache := &sync.Map{}

	pp := NewPipelineProcessor(PipelineProcessorKeyAttributePluginMount)
	pp.onlyPlugins = true

	pp.BeforeAttribute = func(_ context.Context, _ io.Writer, attr Attributer) (Attributer, error) {
		var err error
		if ap, ok := attr.(AttributePluginer); ok {
			if _, loaded := cache.LoadOrStore(ap.GetName(), nil); !loaded {
				ap.Initialize(page)

				err = ErrDOMInvalidated
			}
		}

		return attr, err
	}

	return pp
}

func PipelineProcessorAttributePluginMountSSR(page *Page) *PipelineProcessor {
	cache := &sync.Map{}

	pp := NewPipelineProcessor(PipelineProcessorKeyAttributePluginMount)
	pp.onlyPlugins = true

	pp.BeforeAttribute = func(_ context.Context, _ io.Writer, attr Attributer) (Attributer, error) {
		var err error
		if ap, ok := attr.(AttributePluginer); ok {
			if _, loaded := cache.LoadOrStore(ap.GetName(), nil); !loaded {
				ap.InitializeSSR(page)

				err = ErrDOMInvalidated
			}
		}

		return attr, err
	}

	return pp
}
