package hlive //nolint:testpackage // for things that are private

import (
	"context"
	"io"
	"testing"
)

func TestTreeHash(t *testing.T) {
	t.Parallel()

	hash := func(nodes ...any) string { return treeHash(G(nodes...)) }

	same := hash(T("p", NewAttribute("a", "1"), NewAttribute("class", "x y"), NewAttribute("style", "a:1;b:2;")))
	if same != hash(T("p", NewAttribute("style", "b:2;a:1;"), NewAttribute("class", "y x"), NewAttribute("a", "1"))) {
		t.Error("order of attributes, classes, and styles should not matter")
	}

	seen := map[string]int{}
	for i, h := range []string{
		same,
		hash(),
		hash("ab"),
		hash("a", T("b"), "b"),
		hash("a", "b", T("b")),
		hash(T("b"), "ab"),
		hash(T("b", "ab")),
		hash(T("b", T("i"))),
		hash(T("b"), T("i")),
		hash(T("b", NewAttribute("ab", ""))),
		hash(T("b", NewAttribute("a", "b"))),
		hash(T("b", NewAttribute("a", "b"), "c")),
		hash(T("b", NewAttribute("a", "bc"))),
	} {
		if other, exists := seen[h]; exists {
			t.Errorf("%d and %d are the same", other, i)
		}

		seen[h] = i
	}
}

// Another server could have made the HTML, so this may be the first time that we've seen the page
func TestCache_AddedWhenConnecting(t *testing.T) {
	t.Parallel()

	cache := &countCache{}
	page := NewPage(PageOptionCache(cache))

	if _, err := page.RunRenderPipeline(context.Background(), io.Discard); err != nil {
		t.Fatal(err)
	}

	if cache.sets != 1 {
		t.Errorf("want 1 set, got %d", cache.sets)
	}
}

type countCache struct{ sets int }

func (c *countCache) Get(any) (any, bool) { return nil, false }
func (c *countCache) Set(any, any)        { c.sets++ }
