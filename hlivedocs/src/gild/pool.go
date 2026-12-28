package gild

import (
	"fmt"
	"sync"

	gts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars"
)

// highlighterPools holds one *sync.Pool of *gts.Highlighter per language
// name. gotreesitter's Parser (and therefore Highlighter, which owns one)
// is documented as not safe for concurrent use, so Highlight calls borrow
// an instance from here rather than sharing one across goroutines.
var highlighterPools sync.Map // map[string]*sync.Pool

func poolFor(name string) *sync.Pool {
	pool, _ := highlighterPools.LoadOrStore(name, &sync.Pool{})

	return pool.(*sync.Pool)
}

func getHighlighter(entry *grammars.LangEntry) (*gts.Highlighter, error) {
	pool := poolFor(entry.Name)

	if h, ok := pool.Get().(*gts.Highlighter); ok && h != nil {
		return h, nil
	}

	return newHighlighter(entry)
}

func putHighlighter(entry *grammars.LangEntry, h *gts.Highlighter) {
	poolFor(entry.Name).Put(h)
}

func newHighlighter(entry *grammars.LangEntry) (*gts.Highlighter, error) {
	lang := entry.Language()

	// LangEntry.Quality is documented as "populated by AuditParseSupport"
	// but that function only returns a report slice; it never writes back
	// into the registry. EvaluateParseSupport is the only way to actually
	// find out whether this language can parse at all.
	if support := grammars.EvaluateParseSupport(*entry, lang); support.Backend == grammars.ParseBackendUnsupported {
		return nil, fmt.Errorf("no usable parser backend for %q: %s", entry.Name, support.Reason)
	}

	var opts []gts.HighlighterOption
	if entry.TokenSourceFactory != nil {
		factory := entry.TokenSourceFactory
		opts = append(opts, gts.WithTokenSourceFactory(func(source []byte) gts.TokenSource {
			return factory(source, lang)
		}))
	}

	return gts.NewHighlighter(lang, entry.HighlightQuery, opts...)
}
