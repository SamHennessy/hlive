# gild — syntax highlighting for HLive

A syntax-highlighting library that renders source code directly as [HLive](https://github.com/SamHennessy/hlive) nodes. Uses [github.com/odvcencio/gotreesitter](https://github.com/odvcencio/gotreesitter) (a pure-Go tree-sitter runtime) as its parsing engine.

Unlike traditional highlighters that produce HTML strings, gild never generates or parses markup: token ranges from the grammar are turned straight into `*hlive.Tag` trees. Styling is intentionally minimal — the output carries only CSS classes (and, if requested, an id) — so colors, fonts, and themes live entirely in your own stylesheet.

## Installation

```bash
go get github.com/SamHennessy/hlive/hlivedocs/src/gild
```

gild depends on `github.com/odvcencio/gotreesitter` and `github.com/SamHennessy/hlive`. gotreesitter ships 206 bundled grammars by default (~24 MB binary). If you need smaller binaries, gotreesitter supports build tags to embed only a curated subset or external blobs — see [its README](https://github.com/odvcencio/gotreesitter#build-tags-and-embedding-modes) for details.

## Usage

```go
import (
	"github.com/SamHennessy/hlive/hlivedocs/src/gild"
)

// Highlight Go source code
tag, err := gild.Highlight(source, "go")
if err != nil {
	// unknown language or no usable grammar
	return err
}

// tag is an *hlive.Tag with class="gild" and one <span> child per token.
// Render it directly into your page:
page.DOM().Body().Add(tag)
```

For a more complete example, see [page/examples/render.go](../../../page/examples/render.go) in this repo, which uses gild to highlight Go snippets in documentation pages.

## API

### Highlight

```go
func Highlight(source, language string, opts ...Option) (*hlive.Tag, error)
```

Tokenizes `source` using the named language's grammar and returns a single root `*hlive.Tag` (by default a `<code>` element) containing one `<span>` child per highlighted token, plus plain (auto-escaped) text nodes for any unhighlighted runs (e.g. whitespace).

`language` is matched case-insensitively against tree-sitter grammar names and common aliases:
- `"go"`, `"golang"` → Go
- `"python"`, `"py"` → Python
- `"javascript"`, `"js"`, `"typescript"`, `"ts"` → JavaScript/TypeScript
- etc. (206 languages total)

Returns an error if:
- `language` is unknown, or
- gotreesitter has no usable parser backend for the language (e.g., the grammar exists but has no external scanner and the DFA lexer is incomplete).

### Options

```go
gild.Highlight(source, "go",
    gild.WithTagName("pre"),           // default: "code"
    gild.WithClass("my-extra-class"),  // added to root tag alongside "gild"
    gild.WithID("snippet-1"),          // sets id attribute on root tag
    gild.WithClassPrefix("hl-"),       // default: "gild-"; used for token spans
)
```

- **WithTagName** — changes the root element name (default `"code"`).
- **WithClass** — adds extra CSS classes to the root tag (alongside gild's own base `"gild"` class).
- **WithID** — sets an `id` attribute on the root tag (unset by default).
- **WithClassPrefix** — overrides the prefix for per-token span classes (default `"gild-"`). For example, with `"hl-"`, capture `"function.builtin"` becomes class `"hl-function-builtin"`.

### SupportedLanguage

```go
backend, ok := gild.SupportedLanguage("go")
if !ok {
    // language not recognized
}
if backend == grammars.ParseBackendUnsupported {
    // language exists but has no usable parser backend
}
```

Reports whether a language is recognized and which parser backend would be used. Useful for UI decisions (e.g., showing a "partial support" badge when `backend == grammars.ParseBackendDFAPartial`).

## Styling

Highlight returns a tag tree with minimal markup: only CSS classes and an optional id. All styling is external. Token spans carry a single class per token, named after the tree-sitter capture name:

```
<code class="gild">
  <span class="gild-keyword">func</span>
  <span class="gild-function">main</span>
  <span class="gild-punctuation-bracket">()</span>
  ...
</code>
```

Common capture classes (you'll need rules for whichever ones appear in your languages):

- `gild-keyword` — `func`, `return`, `if`, etc.
- `gild-string` — string literals
- `gild-comment` — comments
- `gild-function`, `gild-function-builtin`, `gild-function-call` — function names
- `gild-type`, `gild-type-builtin` — type names
- `gild-variable`, `gild-variable-builtin` — variable names
- `gild-number`, `gild-boolean`, `gild-constant` — literals
- `gild-operator` — operators
- `gild-punctuation-bracket`, `gild-punctuation-delimiter` — punctuation
- `gild-property` — struct/object fields

This repo includes two complete example themes:

- **[gild-github-light.css](gild-github-light.css)** — inspired by GitHub's light code blocks; clean whites, grays, blues, reds, and oranges.
- **[gild-dracula.css](gild-dracula.css)** — the popular Dracula theme; vibrant magentas, cyans, and greens on a dark background.

## Caching

Highlight is a **pure function** of `(source, language, options)`: identical inputs always produce byte-identical rendered output. That makes its output safe to cache:

### In-memory caching

Hold on to the returned `*hlive.Tag` pointer and reuse it as a child in as many concurrent renders as you like. Rendering a plain Tag only ever takes a read lock and mutates nothing, so this is safe across goroutines.

**One rule:** never call `Add` or `AddAttributes` on a Tag you intend to share this way — those take a write lock and would race against concurrent readers of the same cached instance.

### Disk caching

Serialize the returned tag using its own `MarshalMsgpack` method (hlive provides this natively):

```go
tag, _ := gild.Highlight(source, "go")

// Serialize
data, _ := tag.MarshalMsgpack()
os.WriteFile("cache.bin", data, 0644)

// Deserialize
data, _ := os.ReadFile("cache.bin")
tag := &hlive.Tag{}
tag.UnmarshalMsgpack(data)
```

gild does not add its own serialization format or cache storage — there is nothing to add on top of what hlive already provides.

## Language support

gotreesitter ships grammars for 206 languages. Quality varies:

- **Full** — complete parser with external scanner and/or token-source factory (Go, Java, Python, JavaScript, Rust, C, C++, etc.)
- **Partial** — DFA lexer without external scanner (some context-sensitive highlighting may be incomplete)
- **None** — grammar exists but has no usable parser backend (rare; these will error in `Highlight`)

Use `SupportedLanguage` to check backend type before highlighting if you want to warn users about partial support.

## Performance

Highlight performance depends on source size and grammar complexity. On a typical modern machine:

- A 1 KB Go snippet: ~1–5 ms (most time is in grammar loading and tree-sitter parsing, not gild itself)
- Concurrent highlighting from a pool is safe and scales well — gild pools one `*gotreesitter.Highlighter` per language

For the absolute fastest path on repeated source, cache the result: storing a rendered tag and reusing its pointer across requests is essentially free.

## Dependencies

- `github.com/odvcencio/gotreesitter` — pure-Go tree-sitter runtime (MIT license)
- `github.com/SamHennessy/hlive` — the web UI framework (MIT license)

No other external dependencies.

## Limitations

- Highlighting is only as good as gotreesitter's bundled grammars. Some grammars (especially for less common languages) may have incomplete external scanners, leading to partial or occasionally incorrect highlighting in edge cases.
- Very large files (>1 MB) or deeply nested syntax may hit gotreesitter's safety limits (configurable, but not unlimited).
- gild does not yet support custom highlight queries — it uses the bundled `.scm` queries from each language's grammar. If you need different highlighting rules for a language, you'll need to fork gild or patch the grammar in gotreesitter.

## License

MIT (same as hlive and gotreesitter).
