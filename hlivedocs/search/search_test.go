package search_test

import (
	"strings"
	"testing"

	"github.com/SamHennessy/hlive/hlivedocs/search"
)

func newIndex(t *testing.T) *search.Index {
	t.Helper()

	x, err := search.New([]search.Document{
		{Path: "/lists", Title: "Component List", Heading: "Component List", Body: "Rows of a table. Use hlivekit.List for them."},
		{Path: "/events", Anchor: "keys", Title: "Events", Heading: "Key presses", Body: "A handler gets events, and l.On adds one."},
		{Path: "/tags", Title: "Tags", Heading: "Void tags", Body: "A <hr> tag is void. <script>alert(1)</script> Handlers aren't for it."},
	})
	if err != nil {
		t.Fatal(err)
	}

	return x
}

func TestSearch(t *testing.T) {
	x := newIndex(t)

	for _, test := range []struct{ name, query, first string }{
		{"a word", "rows", "/lists"},
		{"the start of a word, while typing", "compon", "/lists"},
		{"another form of a word", "event", "/events"},
		{"a word in code", "list", "/lists"},
		{"a stop word that HLive uses", "on", "/events"},
		{"every word must match", "void hr", "/tags"},
		{"the heading counts more than the body", "handler key", "/events"},
		{"nothing", "zebra", ""},
		{"no words", "  .  ", ""},
		{"syntax is only text", `title:"*`, ""},
	} {
		results, err := x.Search(test.query, 10)
		if err != nil {
			t.Fatalf("%s: %v", test.name, err)
		}

		got := ""
		if len(results) != 0 {
			got, _, _ = strings.Cut(results[0].Href, "?")
		}

		if got != test.first {
			t.Errorf("%s: %q found %q first, want %q", test.name, test.query, got, test.first)
		}
	}
}

func TestHighlights(t *testing.T) {
	results, err := newIndex(t).Search("handler", 10)
	if err != nil {
		t.Fatal(err)
	}

	for _, r := range results {
		if !strings.Contains(r.SnippetHTML, "<mark>") {
			t.Errorf("nothing is marked: %q", r.SnippetHTML)
		}

		if strings.Contains(r.SnippetHTML, "<hr>") || strings.Contains(r.SnippetHTML, "<script>") {
			t.Errorf("the page's text isn't escaped: %q", r.SnippetHTML)
		}
	}

	results, err = newIndex(t).Search("event", 10)
	if err != nil {
		t.Fatal(err)
	}

	// The link says which words to highlight, as they're written on the page
	if want := "/events?hl=events#keys"; len(results) != 1 || results[0].Href != want {
		t.Errorf("got %+v, want the link %s", results, want)
	}
}
