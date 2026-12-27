package main

import (
	"strings"
	"sync"

	gts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars"
)

// segment is part of a line, class is empty if it has no colour.
type segment struct {
	class string
	text  string
}

// Highlighter splits source code into lines of coloured segments. The class names are the same as the gild package's, so
// its themes can be used.
type Highlighter struct {
	// A gotreesitter highlighter can't be used by two goroutines at once
	mu     sync.Mutex
	byLang map[string]*gts.Highlighter
}

func NewHighlighter() *Highlighter {
	return &Highlighter{byLang: make(map[string]*gts.Highlighter)}
}

// Lines picks the language from the file name. Code in a language it doesn't know isn't coloured. It returns nil if stale
// is true by the time it's this call's turn, as parsing is slow.
func (h *Highlighter) Lines(filename, source string, stale func() bool) [][]segment {
	ranges, ok := h.ranges(filename, source, stale)
	if !ok {
		return nil
	}

	var (
		lines  [][]segment
		line   []segment
		cursor = 0
	)

	// text can be more than one line, a comment for example
	add := func(text, class string) {
		for {
			part, rest, more := strings.Cut(text, "\n")

			if part != "" {
				line = append(line, segment{class: class, text: part})
			}

			if !more {
				return
			}

			lines = append(lines, line)
			line = nil
			text = rest
		}
	}

	for _, r := range ranges {
		start, end := int(r.StartByte), int(r.EndByte)
		// They should be in order and not overlap, skip any that aren't
		if start < cursor || end < start || end > len(source) {
			continue
		}

		add(source[cursor:start], "")
		add(source[start:end], "gild-"+strings.ReplaceAll(r.Capture, ".", "-"))

		cursor = end
	}

	add(source[cursor:], "")

	return append(lines, line)
}

func (h *Highlighter) ranges(filename, source string, stale func() bool) ([]gts.HighlightRange, bool) {
	entry := grammars.DetectLanguage(filename)
	if entry == nil {
		return nil, true
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	if stale() {
		return nil, false
	}

	hl, found := h.byLang[entry.Name]
	if !found {
		// Stored even when nil, so we only try once
		hl = newLangHighlighter(entry)
		h.byLang[entry.Name] = hl
	}

	if hl == nil {
		return nil, true
	}

	return hl.Highlight([]byte(source)), true
}

func newLangHighlighter(entry *grammars.LangEntry) *gts.Highlighter {
	lang := entry.Language()

	if grammars.EvaluateParseSupport(*entry, lang).Backend == grammars.ParseBackendUnsupported {
		return nil
	}

	var opts []gts.HighlighterOption
	if factory := entry.TokenSourceFactory; factory != nil {
		opts = append(opts, gts.WithTokenSourceFactory(func(source []byte) gts.TokenSource {
			return factory(source, lang)
		}))
	}

	hl, err := gts.NewHighlighter(lang, entry.HighlightQuery, opts...)
	if err != nil {
		return nil
	}

	return hl
}
