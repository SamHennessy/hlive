// Package gild is a syntax-highlighting library that renders source code
// directly as HLive nodes, using github.com/odvcencio/gotreesitter as its
// parsing engine. It never produces or parses an HTML string: token ranges
// from the tree-sitter grammar are turned straight into *hlive.Tag/span
// trees.
//
// Styling is intentionally minimal: the returned tag and its token spans
// carry only CSS classes (and, if requested, an id). Colors, fonts, etc.
// belong in an external stylesheet the caller links in themselves. The
// capture names gotreesitter's bundled grammars use (and therefore the
// class name suffixes gild produces) follow tree-sitter's usual convention,
// e.g. "keyword", "string", "comment", "function", "function.builtin",
// "type", "type.builtin", "variable", "variable.builtin", "number",
// "boolean", "constant", "punctuation.bracket", "punctuation.delimiter".
//
// # Caching
//
// Highlight is a pure function of (source, language, options): identical
// inputs always produce a byte-identical rendered tree. That makes its
// output safe to cache once a caller knows a given source won't change
// again, in two ways:
//
//   - In memory: hold on to the returned *hlive.Tag pointer and reuse it as
//     a child in as many concurrent renders as you like. Rendering a plain
//     Tag only ever takes a read lock and mutates nothing, so this is safe
//     across goroutines. The one rule: never call Add or AddAttributes on a
//     Tag you intend to share this way — those take a write lock and would
//     race against concurrent readers of the same cached instance.
//   - On disk: serialize the returned tag with its own MarshalMsgpack
//     method (hlive already supports this natively) and decode it back
//     later with UnmarshalMsgpack. gild does not add its own serialization
//     format or cache storage — there is nothing to add on top of what
//     hlive already provides.
//
// Highlight always returns a plain *hlive.Tag, never a *hlive.Component:
// components lazily assign and mutate a unique id on first GetID call,
// which would make a shared/cached instance unsafe to reuse concurrently.
package gild

import (
	"fmt"

	l "github.com/SamHennessy/hlive"
	"github.com/odvcencio/gotreesitter/grammars"
)

// config holds the resolved options for a single Highlight call.
type config struct {
	tagName     string
	class       string
	id          string
	classPrefix string
}

// Option configures a Highlight call.
type Option func(*config)

// WithTagName sets the name of the root tag Highlight returns. Defaults to
// "code".
func WithTagName(name string) Option {
	return func(c *config) { c.tagName = name }
}

// WithClass adds extra CSS class(es) to the root tag, alongside gild's own
// base "gild" class.
func WithClass(class string) Option {
	return func(c *config) { c.class = class }
}

// WithID sets an id attribute on the root tag. Unset by default.
func WithID(id string) Option {
	return func(c *config) { c.id = id }
}

// WithClassPrefix overrides the prefix used for per-token span classes.
// Defaults to "gild-", e.g. capture "function.builtin" becomes class
// "gild-function-builtin".
func WithClassPrefix(prefix string) Option {
	return func(c *config) { c.classPrefix = prefix }
}

func defaultConfig() config {
	return config{
		tagName:     "code",
		classPrefix: "gild-",
	}
}

// Highlight tokenizes source using the named language's grammar and returns
// a single root *hlive.Tag (by default a "code" element) containing one
// <span> child per highlighted token, plus plain text nodes for any
// unhighlighted runs (e.g. whitespace). Plain text children are HTML
// escaped by hlive's renderer like any other string node, so source text is
// never manually escaped here.
//
// language is matched case-insensitively against tree-sitter grammar names
// and common aliases (e.g. "go", "golang"). Highlight returns an error if
// the language is unknown, or if gotreesitter has no usable grammar for it.
func Highlight(source, language string, opts ...Option) (*l.Tag, error) {
	entry := grammars.DetectLanguageByName(language)
	if entry == nil {
		return nil, fmt.Errorf("gild: unknown language %q", language)
	}

	cfg := defaultConfig()
	for _, opt := range opts {
		opt(&cfg)
	}

	h, err := getHighlighter(entry)
	if err != nil {
		return nil, fmt.Errorf("gild: building highlighter for %q: %w", language, err)
	}
	defer putHighlighter(entry, h)

	ranges := h.Highlight([]byte(source))

	children := buildNodes(source, ranges, cfg.classPrefix)

	class := "gild"
	if cfg.class != "" {
		class += " " + cfg.class
	}

	attrs := l.Attrs{"class": class}
	if cfg.id != "" {
		attrs["id"] = cfg.id
	}

	elements := append([]any{attrs}, children...)

	return l.NewTag(cfg.tagName, elements...), nil
}

// SupportedLanguage reports whether gild/gotreesitter recognizes the given
// language name, and which parser backend it would use. A recognized
// language can still be a poor bet for highlighting if backend is
// grammars.ParseBackendUnsupported (Highlight will error) or
// grammars.ParseBackendDFAPartial (parses, but a required external scanner
// is missing, so highlighting may be incomplete on complex source).
func SupportedLanguage(language string) (backend grammars.ParseBackend, ok bool) {
	entry := grammars.DetectLanguageByName(language)
	if entry == nil {
		return "", false
	}

	return grammars.EvaluateParseSupport(*entry, entry.Language()).Backend, true
}
