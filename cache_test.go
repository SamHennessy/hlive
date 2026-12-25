package hlive

import "testing"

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
