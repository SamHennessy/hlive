package hlive_test

import (
	"fmt"
	"math/rand/v2"
	"strconv"
	"strings"
	"testing"

	l "github.com/SamHennessy/hlive"
)

// domNode is a stand in for a node in the browser. Text only has a name.
type domNode struct {
	name  string
	text  bool
	attrs map[string]string
	kids  []*domNode
}

func newDomNode(t *testing.T, node any) *domNode {
	t.Helper()

	switch v := node.(type) {
	case string:
		return &domNode{name: v, text: true}
	case l.Tagger:
		n := &domNode{name: v.GetName(), attrs: map[string]string{}}
		for _, attr := range v.GetAttributes() {
			n.attrs[attr.GetName()] = attr.GetValue()
		}

		for _, kid := range v.GetNodes().Get() {
			n.kids = append(n.kids, newDomNode(t, kid))
		}

		return n
	}

	t.Fatalf("unexpected node: %#v", node)

	return nil
}

func (n *domNode) String() string {
	if n.text {
		return strconv.Quote(n.name)
	}

	return fmt.Sprint(n.name, n.attrs, n.kids)
}

func (n *domNode) find(id string) *domNode {
	if n.attrs[l.AttrID] == id {
		return n
	}

	for _, kid := range n.kids {
		if hit := kid.find(id); hit != nil {
			return hit
		}
	}

	return nil
}

func insertAt(list []*domNode, i int, n *domNode) []*domNode {
	return append(list[:i:i], append([]*domNode{n}, list[i:]...)...)
}

// apply does the same as page.js, one diff at a time
func (n *domNode) apply(t *testing.T, diffs []l.Diff) {
	t.Helper()

	for _, diff := range diffs {
		target := n.find(diff.Root)
		if target == nil {
			t.Fatalf("root not found: %+v", diff)
		}

		var (
			parent *domNode
			index  int
		)

		path := strings.Split(strings.TrimPrefix(diff.Path, ">"), ">")
		for i, part := range path {
			if part == "" {
				continue
			}

			parent = target
			index, _ = strconv.Atoi(part)

			if diff.Type == l.DiffCreate && diff.Attribute == nil && i == len(path)-1 {
				break
			}

			if index >= len(parent.kids) {
				t.Fatalf("child not found: %+v", diff)
			}

			target = parent.kids[index]
		}

		var content *domNode

		switch {
		case diff.Text != nil:
			content = newDomNode(t, *diff.Text)
		case diff.Tag != nil:
			content = newDomNode(t, diff.Tag)
		}

		switch {
		case diff.Attribute != nil && diff.Type == l.DiffDelete:
			delete(target.attrs, diff.Attribute.GetName())
		case diff.Attribute != nil:
			target.attrs[diff.Attribute.GetName()] = diff.Attribute.GetValue()
		case diff.Type == l.DiffDelete:
			parent.kids = append(parent.kids[:index:index], parent.kids[index+1:]...)
		case diff.Type == l.DiffCreate:
			if index > len(parent.kids) {
				t.Fatalf("created past the end: %+v", diff)
			}

			parent.kids = insertAt(parent.kids, index, content)
		case diff.Type == l.DiffMove:
			parent.kids = append(parent.kids[:index:index], parent.kids[index+1:]...)
			parent.kids = insertAt(parent.kids, diff.Index, target)
		default:
			*target = *content
		}
	}
}

func keyed(id string, kids ...any) *l.Tag {
	return l.T("li", l.NewAttribute(l.AttrID, id), kids)
}

func keyedList(ids ...string) *l.Tag {
	list := l.T("ul", l.NewAttribute(l.AttrID, "list"))
	for _, id := range ids {
		list.Add(keyed(id, "row "+id))
	}

	return list
}

func diffAndApply(t *testing.T, oldTree, newTree *l.Tag) ([]l.Diff, *domNode) {
	t.Helper()

	diffs, err := l.NewDiffer().Trees("list", "", oldTree, newTree)
	if err != nil {
		t.Fatal(err)
	}

	dom := newDomNode(t, oldTree)
	dom.apply(t, diffs)

	if got, want := dom.String(), newDomNode(t, newTree).String(); got != want {
		t.Fatalf("\nold  %s\nwant %s\ngot  %s\n%+v", newDomNode(t, oldTree), want, got, diffs)
	}

	return diffs, dom
}

func TestDiffer_Keyed(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct{ from, to, want string }{
		"same":              {"a b c", "a b c", ""},
		"add to start":      {"a b c", "x a b c", "c>0"},
		"add to middle":     {"a b c", "a x b c", "c>1"},
		"add to end":        {"a b c", "a b c x", "c>3"},
		"remove first":      {"a b c", "b c", "d>0"},
		"remove middle":     {"a b c", "a c", "d>1"},
		"remove several":    {"a b c d e", "b d", "d>4 d>2 d>0"},
		"remove from end":   {"a b c d", "a", "d>3 d>2 d>1"},
		"remove all":        {"a b c", "", "d>2 d>1 d>0"},
		"last to first":     {"a b c d", "d a b c", "m>3:0"},
		"first to last":     {"a b c d", "b c d a", "m>0:3"},
		"swap":              {"a b c d", "a c b d", "m"},
		"reverse":           {"a b c", "c b a", "m m"},
		"window of results": {"a b c d", "c d e f", "d>1 d>0 c>2 c>3"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			diffs, _ := diffAndApply(t, keyedList(strings.Fields(test.from)...), keyedList(strings.Fields(test.to)...))

			want := strings.Fields(test.want)
			if len(diffs) != len(want) {
				t.Fatalf("want %q, got %+v", test.want, diffs)
			}

			for i, diff := range diffs {
				got := string(diff.Type) + diff.Path
				if diff.Type == l.DiffMove {
					got += ":" + strconv.Itoa(diff.Index)
				}

				if !strings.HasPrefix(got, want[i]) {
					t.Errorf("diff %d: want %q, got %q", i, want[i], got)
				}
			}
		})
	}
}

// A component that's made again for each render gets a new ID, but the element in the browser has to be kept or it would
// lose focus, and anything that's been typed into it.
func TestDiffer_KeyedNewComponentKeepsElement(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct{ from, to []string }{
		"alone":         {[]string{"a"}, []string{"b"}},
		"with others":   {[]string{"x", "a", "y"}, []string{"x", "b", "y"}},
		"others change": {[]string{"x", "a", "y", "z"}, []string{"n", "x", "b", "z", "y"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			diffs, dom := diffAndApply(t, keyedList(test.from...), keyedList(test.to...))
			if dom.find("b") == nil {
				t.Fatal("b not found")
			}

			for _, diff := range diffs {
				if diff.Tag != nil && newDomNode(t, diff.Tag).attrs[l.AttrID] == "b" {
					t.Error("element was replaced")
				}
			}
		})
	}
}

// A component can ask for an element of its own, for when what the user did to the old one mustn't be kept.
func TestDiffer_KeyedOwnElement(t *testing.T) {
	t.Parallel()

	own := func(id string) *l.Tag {
		return keyed(id, l.Attrs{l.AttrOwnElement: ""}, "row "+id)
	}

	list := func(kids ...any) *l.Tag {
		return l.T("ul", l.NewAttribute(l.AttrID, "list"), kids)
	}

	for name, test := range map[string]struct{ from, to *l.Tag }{
		"alone":            {list(own("a")), list(own("b"))},
		"old one is plain": {list(keyed("a", "row a")), list(own("b"))},
		"after a plain tag": {
			list(l.T("li", "plain"), own("a")),
			list(l.T("li", "plain"), own("b")),
		},
		"with others": {
			list(keyed("x", "row x"), own("a"), keyed("y", "row y")),
			list(keyed("x", "row x"), own("b"), keyed("y", "row y")),
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			diffs, _ := diffAndApply(t, test.from, test.to)

			var created, deleted bool

			for _, diff := range diffs {
				if diff.Type == l.DiffCreate && diff.Tag != nil && newDomNode(t, diff.Tag).attrs[l.AttrID] == "b" {
					created = true
				}

				if diff.Type == l.DiffDelete && diff.Old != nil {
					if tag, ok := diff.Old.(l.Tagger); ok && newDomNode(t, tag).attrs[l.AttrID] == "a" {
						deleted = true
					}
				}

				if diff.Type == l.DiffUpdate {
					t.Errorf("an element was changed: %+v", diff)
				}
			}

			if !created || !deleted {
				t.Errorf("created %v, deleted %v: %+v", created, deleted, diffs)
			}
		})
	}

	// It's the same component on the next render, so it keeps its element
	diffs, _ := diffAndApply(t, list(own("a")), list(own("a")))
	if len(diffs) != 0 {
		t.Errorf("the same component was changed: %+v", diffs)
	}
}

// Adding a component must not change the plain siblings around it
func TestDiffer_KeyedBeforePlainSibling(t *testing.T) {
	t.Parallel()

	list := func(ids ...string) *l.Tag {
		tag := l.T("div", l.NewAttribute(l.AttrID, "list"), l.T("h2", "Title"))
		for _, id := range ids {
			tag.Add(keyed(id))
		}

		tag.Add(l.T("footer", "Total"))

		return tag
	}

	diffs, _ := diffAndApply(t, list("a"), list("a", "b"))
	if len(diffs) != 1 {
		t.Errorf("want 1 diff, got %+v", diffs)
	}
}

// The first render for a connected browser is when components get an ID. If a plugin adds a script at the same time, then the
// scripts that are already there must not be created again as that would run them.
func TestDiffer_KeyedFirstRenderKeepsScripts(t *testing.T) {
	t.Parallel()

	from := l.T("head", l.NewAttribute(l.AttrID, "list"), l.T("title"), l.T("script", "one"))
	to := l.T("head", l.NewAttribute(l.AttrID, "list"), l.T("title", l.NewAttribute(l.AttrID, "t")),
		l.T("script", "one"), l.T("script", "two"))

	diffs, _ := diffAndApply(t, from, to)
	if len(diffs) != 2 || diffs[0].Path != ">2" || diffs[0].Type != l.DiffCreate {
		t.Errorf("want one script to be created, got %+v", diffs)
	}
}

// The browser finds a component by its ID, so if there are two then only those without any kids will work
func TestDiffer_KeyedDuplicateIDs(t *testing.T) {
	t.Parallel()

	list := func(ids ...string) *l.Tag {
		tag := l.T("ul", l.NewAttribute(l.AttrID, "list"))
		for _, id := range ids {
			tag.Add(keyed(id))
		}

		return tag
	}

	diffAndApply(t, list("a", "a", "b"), list("b", "a", "a", "a"))
	diffAndApply(t, list("a", "b", "c"), list("c", "a", "c"))
}

func TestDiffer_KeyedRandom(t *testing.T) {
	t.Parallel()

	for seed := range uint64(5000) {
		r := rand.New(rand.NewPCG(seed, 1))

		tree := func() *l.Tag {
			// Each ID is only used once in a tree
			ids := r.Perm(12)
			next := func() string {
				id := ids[0]
				ids = ids[1:]

				return "k" + strconv.Itoa(id)
			}

			var kids func(depth, limit int) []any

			kids = func(depth, limit int) []any {
				var list []any

				for i := r.IntN(limit); i > 0; i-- {
					afterText := false
					if len(list) != 0 {
						_, afterText = list[len(list)-1].(string)
					}

					switch n := r.IntN(10); {
					case n < 6 && len(ids) != 0:
						tag := keyed(next(), l.NewAttribute("v", strconv.Itoa(r.IntN(2))))
						if depth > 0 {
							tag.Add(kids(depth-1, 4)...)
						}

						list = append(list, tag)
					case n < 8:
						list = append(list, l.T([]string{"b", "i"}[r.IntN(2)], strconv.Itoa(r.IntN(2))))
					case !afterText:
						list = append(list, "text "+strconv.Itoa(r.IntN(3)))
					}
				}

				return list
			}

			return l.T("ul", l.NewAttribute(l.AttrID, "list"), kids(1, 9))
		}

		diffAndApply(t, tree(), tree())
	}
}

func TestDiffer_KeyedLargeList(t *testing.T) {
	t.Parallel()

	ids := make([]string, 10_000)
	for i := range ids {
		ids[i] = "r" + strconv.Itoa(i)
	}

	list := keyedList(ids...)

	diffs, err := l.NewDiffer().Trees("list", "", list, keyedList(append([]string{"new"}, ids...)...))
	if err != nil {
		t.Fatal(err)
	}

	if len(diffs) != 1 {
		t.Errorf("want 1 diff, got %d", len(diffs))
	}
}

func BenchmarkDiffer_Keyed(b *testing.B) {
	ids := make([]string, 1000)
	for i := range ids {
		ids[i] = "r" + strconv.Itoa(i)
	}

	reversed := make([]string, len(ids))
	for i := range ids {
		reversed[len(ids)-1-i] = ids[i]
	}

	from := keyedList(ids...)
	for name, to := range map[string]*l.Tag{
		"same":    keyedList(ids...),
		"prepend": keyedList(append([]string{"new"}, ids...)...),
		"reverse": keyedList(reversed...),
	} {
		b.Run(name, func(b *testing.B) {
			differ := l.NewDiffer()

			for range b.N {
				if _, err := differ.Trees("list", "", from, to); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
