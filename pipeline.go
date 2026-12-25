package hlive

import (
	"context"
	"errors"
	"fmt"
	"io"
)

var ErrDOMInvalidated = errors.New("dom invalidated")

type (
	PipeNodeHandler       func(ctx context.Context, w io.Writer, node any) (any, error)
	PipeNodegroupHandler  func(ctx context.Context, w io.Writer, node *NodeGroup) (*NodeGroup, error)
	PipeTaggerHandler     func(ctx context.Context, w io.Writer, tagger Tagger) (Tagger, error)
	PipeTagHandler        func(ctx context.Context, w io.Writer, tag *Tag) (*Tag, error)
	PipeAttributerHandler func(ctx context.Context, w io.Writer, tag Attributer) (Attributer, error)
)

type Pipeline struct {
	processors   []*PipelineProcessor
	processorMap map[string]*PipelineProcessor

	onSimpleNodeCache []*PipelineProcessor
	beforeWalkCache   []*PipelineProcessor
	afterWalkCache    []*PipelineProcessor
	beforeTaggerCache []*PipelineProcessor
	afterTaggerCache  []*PipelineProcessor
	beforeAttrCache   []*PipelineProcessor
	afterAttrCache    []*PipelineProcessor
	// Add new caches to RemoveAll
}

func NewPipeline(pps ...*PipelineProcessor) *Pipeline {
	p := &Pipeline{processorMap: map[string]*PipelineProcessor{}}
	p.Add(pps...)

	return p
}

func (p *Pipeline) Add(processors ...*PipelineProcessor) {
	p.processors = append(p.processors, processors...)

	for i := range processors {
		if processors[i].Key != "" {
			p.processorMap[processors[i].Key] = processors[i]
		}

		if processors[i].OnSimpleNode != nil {
			p.onSimpleNodeCache = append(p.onSimpleNodeCache, processors[i])
		}

		if processors[i].BeforeWalk != nil {
			p.beforeWalkCache = append(p.beforeWalkCache, processors[i])
		}

		if processors[i].AfterWalk != nil {
			p.afterWalkCache = append(p.afterWalkCache, processors[i])
		}

		if processors[i].BeforeTagger != nil {
			p.beforeTaggerCache = append(p.beforeTaggerCache, processors[i])
		}

		if processors[i].AfterTagger != nil {
			p.afterTaggerCache = append(p.afterTaggerCache, processors[i])
		}

		if processors[i].BeforeAttribute != nil {
			p.beforeAttrCache = append(p.beforeAttrCache, processors[i])
		}

		if processors[i].AfterAttribute != nil {
			p.afterAttrCache = append(p.afterAttrCache, processors[i])
		}
	}
}

func (p *Pipeline) RemoveAll() {
	p.processors = nil

	p.processorMap = map[string]*PipelineProcessor{}

	p.onSimpleNodeCache = nil
	p.beforeWalkCache = nil
	p.afterWalkCache = nil
	p.beforeTaggerCache = nil
	p.afterTaggerCache = nil
	p.beforeAttrCache = nil
	p.afterAttrCache = nil
}

func (p *Pipeline) AddAfter(processorKey string, processors ...*PipelineProcessor) {
	var newProcessors []*PipelineProcessor

	var hit bool

	for i := range p.processors {
		newProcessors = append(newProcessors, p.processors[i])

		if p.processors[i].Key == processorKey {
			hit = true

			newProcessors = append(newProcessors, processors...)
		}
	}

	if !hit {
		newProcessors = append(newProcessors, processors...)
	}

	p.RemoveAll()
	p.Add(newProcessors...)
}

func (p *Pipeline) AddBefore(processorKey string, processors ...*PipelineProcessor) {
	var newProcessors []*PipelineProcessor

	var hit bool

	for i := range p.processors {
		if p.processors[i].Key == processorKey {
			hit = true
			newProcessors = append(newProcessors, processors...)
		}

		newProcessors = append(newProcessors, p.processors[i])
	}

	if !hit {
		newProcessors = append(newProcessors, processors...)
	}

	p.RemoveAll()
	p.Add(newProcessors...)
}

func (p *Pipeline) onSimpleNode(ctx context.Context, w io.Writer, node any) (any, error) {
	for _, processor := range p.onSimpleNodeCache {
		if processor.Disabled {
			continue
		}

		newNode, err := processor.OnSimpleNode(ctx, w, node)
		if err != nil {
			return node, fmt.Errorf("onSimpleNode: %w", err)
		}

		node = newNode
	}

	return node, nil
}

func (p *Pipeline) afterWalk(ctx context.Context, w io.Writer, node *NodeGroup) (*NodeGroup, error) {
	for _, processor := range p.afterWalkCache {
		if processor.Disabled {
			continue
		}

		newNode, err := processor.AfterWalk(ctx, w, node)
		if err != nil {
			return node, fmt.Errorf("afterWalk: %w", err)
		}

		node = newNode
	}

	return node, nil
}

func (p *Pipeline) beforeWalk(ctx context.Context, w io.Writer, node *NodeGroup) (*NodeGroup, error) {
	for _, processor := range p.beforeWalkCache {
		if processor.Disabled || processor.BeforeWalk == nil {
			continue
		}

		newNode, err := processor.BeforeWalk(ctx, w, node)
		if err != nil {
			return node, fmt.Errorf("before: %w", err)
		}

		node = newNode
	}

	return node, nil
}

func (p *Pipeline) afterTagger(ctx context.Context, w io.Writer, node *Tag) (*Tag, error) {
	for _, processor := range p.afterTaggerCache {
		if processor.Disabled {
			continue
		}

		newNode, err := processor.AfterTagger(ctx, w, node)
		if err != nil {
			return node, fmt.Errorf("afterTagger: %w", err)
		}

		node = newNode
	}

	return node, nil
}

func (p *Pipeline) beforeTagger(ctx context.Context, w io.Writer, node Tagger) (Tagger, error) {
	for _, processor := range p.beforeTaggerCache {
		if processor.Disabled {
			continue
		}

		newNode, err := processor.BeforeTagger(ctx, w, node)
		if err != nil {
			return node, fmt.Errorf("beforeTagger: %w", err)
		}

		node = newNode
	}

	return node, nil
}

func (p *Pipeline) beforeAttr(ctx context.Context, w io.Writer, attr Attributer) (Attributer, error) {
	var err error
	for _, processor := range p.beforeAttrCache {
		if processor.Disabled {
			continue
		}

		attr, err = processor.BeforeAttribute(ctx, w, attr)
		if err != nil {
			return nil, fmt.Errorf("before attribute: %w", err)
		}
	}

	return attr, nil
}

func (p *Pipeline) afterAttr(ctx context.Context, w io.Writer, attr Attributer) (Attributer, error) {
	var err error
	for _, processor := range p.afterAttrCache {
		if processor.Disabled {
			continue
		}

		attr, err = processor.AfterAttribute(ctx, w, attr)
		if err != nil {
			return nil, fmt.Errorf("after attribute: %w", err)
		}
	}

	return attr, nil
}

// Run all the steps. See walker for old, it can be nil.
func (p *Pipeline) run(ctx context.Context, w io.Writer, nodeGroup, old *NodeGroup) (*NodeGroup, error) {
	nodeGroup, err := p.beforeWalk(ctx, w, nodeGroup)
	if err != nil {
		return nil, fmt.Errorf("run: beforeWalk: %w", err)
	}

	var oldList []any
	if old != nil {
		oldList = old.Get()
	}

	wk := p.newWalker(ctx, w)
	defer wk.done()

	newGroup := G()
	list := nodeGroup.Get()

	for i := range list {
		var oldNode any
		if i < len(oldList) {
			oldNode = oldList[i]
		}

		newNode, err := wk.node(list[i], oldNode)
		if err != nil {
			return nil, fmt.Errorf("run: walk: %w", err)
		}

		newGroup.Add(newNode)
	}

	newGroup, err = p.afterWalk(ctx, w, newGroup)
	if err != nil {
		return nil, fmt.Errorf("run full tree: %w", err)
	}

	return newGroup, nil
}

// Skips some steps. See walker for old, it can be nil.
func (p *Pipeline) runNode(ctx context.Context, w io.Writer, node, old any) (any, error) {
	wk := p.newWalker(ctx, w)
	defer wk.done()

	return wk.node(node, old)
}
