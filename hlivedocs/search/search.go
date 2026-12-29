// Package search finds text in the documentation, with an index that's kept in memory.
package search

import (
	"fmt"
	"html"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/blevesearch/bleve/v2"
	"github.com/blevesearch/bleve/v2/analysis/analyzer/custom"
	regexpfilter "github.com/blevesearch/bleve/v2/analysis/char/regexp"
	"github.com/blevesearch/bleve/v2/analysis/lang/en"
	"github.com/blevesearch/bleve/v2/analysis/token/lowercase"
	bleveunicode "github.com/blevesearch/bleve/v2/analysis/tokenizer/unicode"
	"github.com/blevesearch/bleve/v2/index/scorch"
	"github.com/blevesearch/bleve/v2/mapping"
	htmlhighlight "github.com/blevesearch/bleve/v2/search/highlight/highlighter/html"
	"github.com/blevesearch/bleve/v2/search/query"
)

// Document is one section of a page.
type Document struct {
	Path string
	// Anchor is empty for the start of a page
	Anchor  string
	Title   string
	Heading string
	Body    string
}

// Result is a section that matched. Its HTML fields are safe to put in a page: the text is escaped, and what matched is in
// mark elements.
type Result struct {
	// Href goes to the section, and says what to highlight there
	Href        string
	TitleHTML   string
	HeadingHTML string
	SnippetHTML string
}

// Index is safe for use by many goroutines.
type Index struct {
	index bleve.Index
	docs  []Document
}

// Each field is indexed twice. By stem, so that "events" finds "event", and as written, so that the start of a word finds
// it while it's being typed.
const (
	stemmed = "stemmed"
	written = "written"
	rawName = "_raw"
)

const (
	fieldTitle   = "title"
	fieldHeading = "heading"
	fieldBody    = "body"
)

// The fields that are searched, with how much a match in each counts.
var fields = []struct {
	name  string
	boost float64
}{{fieldTitle, 4}, {fieldHeading, 3}, {fieldBody, 1}}

func New(docs []Document) (*Index, error) {
	m, err := newMapping()
	if err != nil {
		return nil, fmt.Errorf("search mapping: %w", err)
	}

	index, err := bleve.NewUsing("", m, scorch.Name, scorch.Name, nil)
	if err != nil {
		return nil, fmt.Errorf("new index: %w", err)
	}

	batch := index.NewBatch()

	for i, d := range docs {
		values := map[string]any{}

		for name, value := range map[string]string{fieldTitle: d.Title, fieldHeading: d.Heading, fieldBody: d.Body} {
			values[name] = value
			values[name+rawName] = value
		}

		if err := batch.Index(strconv.Itoa(i), values); err != nil {
			return nil, fmt.Errorf("index %s: %w", d.Path, err)
		}
	}

	if err := index.Batch(batch); err != nil {
		return nil, fmt.Errorf("index: %w", err)
	}

	return &Index{index: index, docs: docs}, nil
}

func newMapping() (mapping.IndexMapping, error) {
	m := bleve.NewIndexMapping()

	// Code like hlivekit.List should be found by either word. A space is as long as a period, so what's highlighted
	// doesn't move.
	err := m.AddCustomCharFilter("periods", map[string]any{"type": regexpfilter.Name, "regexp": `\.`, "replace": " "})
	if err != nil {
		return nil, fmt.Errorf("char filter: %w", err)
	}

	for name, filters := range map[string][]string{
		stemmed: {en.PossessiveName, lowercase.Name, en.StopName, en.SnowballStemmerName},
		// No stop words, as On and Do are part of HLive
		written: {lowercase.Name},
	} {
		err := m.AddCustomAnalyzer(name, map[string]any{
			"type":          custom.Name,
			"char_filters":  []string{"periods"},
			"tokenizer":     bleveunicode.Name,
			"token_filters": filters,
		})
		if err != nil {
			return nil, fmt.Errorf("%s analyzer: %w", name, err)
		}
	}

	doc := bleve.NewDocumentStaticMapping()

	for _, f := range fields {
		for name, analyzer := range map[string]string{f.name: stemmed, f.name + rawName: written} {
			field := bleve.NewTextFieldMapping()
			field.Analyzer = analyzer
			field.IncludeInAll = false
			field.DocValues = false
			doc.AddFieldMappingsAt(name, field)
		}
	}

	m.DefaultMapping = doc

	return m, nil
}

// Words splits what was typed the same way that text is split.
func words(q string) []string {
	return strings.FieldsFunc(strings.ToLower(q), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_'
	})
}

// maxWords limits how much work one search can be.
const maxWords = 10

// buildQuery finds sections that have every word. The last word only has to be the start of one, as it may not be finished.
func buildQuery(typed []string) query.Query {
	all := bleve.NewConjunctionQuery()

	for i, word := range typed {
		var either []query.Query

		for _, f := range fields {
			stem := bleve.NewMatchQuery(word)
			stem.SetField(f.name)
			stem.SetBoost(f.boost)

			exact := bleve.NewMatchQuery(word)
			exact.SetField(f.name + rawName)
			exact.SetBoost(f.boost)

			either = append(either, stem, exact)

			// One letter is the start of too many words
			if i == len(typed)-1 && utf8.RuneCountInString(word) > 1 {
				start := bleve.NewPrefixQuery(word)
				start.SetField(f.name + rawName)
				start.SetBoost(f.boost / 2)

				either = append(either, start)
			}
		}

		all.AddQuery(bleve.NewDisjunctionQuery(either...))
	}

	return all
}

// Search returns up to limit results, with the best first.
func (x *Index) Search(q string, limit int) ([]Result, error) {
	typed := words(q)
	if len(typed) == 0 {
		return nil, nil
	}

	typed = typed[:min(len(typed), maxWords)]

	req := bleve.NewSearchRequestOptions(buildQuery(typed), limit, 0, false)
	req.IncludeLocations = true
	req.Highlight = bleve.NewHighlightWithStyle(htmlhighlight.Name)

	for _, f := range fields {
		req.Highlight.AddField(f.name)
		req.Highlight.AddField(f.name + rawName)
	}

	res, err := x.index.Search(req)
	if err != nil {
		return nil, fmt.Errorf("search: %w", err)
	}

	results := make([]Result, 0, len(res.Hits))

	for _, hit := range res.Hits {
		i, err := strconv.Atoi(hit.ID)
		if err != nil || i >= len(x.docs) {
			continue
		}

		d := x.docs[i]
		text := map[string]string{fieldTitle: d.Title, fieldHeading: d.Heading, fieldBody: d.Body}

		// The words as the page has them, which aren't always what was typed
		var matched []string

		for field, terms := range hit.Locations {
			value := text[strings.TrimSuffix(field, rawName)]

			for _, locations := range terms {
				for _, at := range locations {
					if at.End <= uint64(len(value)) && at.Start < at.End {
						matched = append(matched, strings.ToLower(value[at.Start:at.End]))
					}
				}
			}
		}

		slices.Sort(matched)
		matched = slices.Compact(matched)

		result := Result{
			Href:        href(d, matched),
			TitleHTML:   marked(hit.Fragments, fieldTitle, d.Title),
			SnippetHTML: marked(hit.Fragments, fieldBody, start(d.Body)),
		}
		// Saying the title twice doesn't help
		if d.Heading != d.Title {
			result.HeadingHTML = marked(hit.Fragments, fieldHeading, d.Heading)
		}

		results = append(results, result)
	}

	return results, nil
}

func href(d Document, matched []string) string {
	u := url.URL{Path: d.Path, Fragment: d.Anchor}
	if len(matched) != 0 {
		u.RawQuery = url.Values{"hl": {strings.Join(matched, ",")}}.Encode()
	}

	return u.String()
}

// marked is the highlighted text of a field, from whichever of its two indexes marked the most. Without a match it's the
// plain text.
func marked(fragments map[string][]string, field, plain string) string {
	best, most := html.EscapeString(plain), 0

	for _, name := range []string{field, field + rawName} {
		for _, fragment := range fragments[name] {
			if n := strings.Count(fragment, "<mark>"); n > most {
				best, most = fragment, n
			}
		}
	}

	return best
}

const snippetLength = 160

// start is the start of a text, cut between words.
func start(s string) string {
	if len(s) <= snippetLength {
		return s
	}

	cut := strings.LastIndexByte(s[:snippetLength], ' ')
	if cut < 0 {
		return ""
	}

	return s[:cut] + "…"
}
