package hlive //nolint:testpackage // for things that are private

import (
	"context"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// Using the old tree is only to save time, so what's sent to the browser must be the same as when everything is copied.
func TestWalker_SameAsFullCopy(t *testing.T) {
	t.Parallel()

	for seed := range uint64(150) {
		t.Run(strconv.FormatUint(seed, 10), func(t *testing.T) {
			t.Parallel()

			r := newRandomPage(seed)
			ctx := context.Background()

			// Start with what the browser has before it connects
			old, err := r.page.runRenderPipeline(ctx, io.Discard)
			if err != nil {
				t.Fatal(err)
			}

			for step := range 60 {
				full, err := r.page.runDiffPipeline(ctx, io.Discard, nil)
				if err != nil {
					t.Fatal(err)
				}

				reused, err := r.page.runDiffPipeline(ctx, io.Discard, old)
				if err != nil {
					t.Fatal(err)
				}

				if a, b := treeHash(full), treeHash(reused); a != b {
					t.Fatalf("step %d: %s: the trees are different", step, r.last)
				}

				if a, b := messageFor(t, r.page, old, full), messageFor(t, r.page, old, reused); a != b {
					t.Fatalf("step %d: %s: different messages\nfull copy:\n%s\nreused:\n%s", step, r.last, a, b)
				}

				checkNoDuplicates(t, reused, map[any]bool{})

				old = reused

				for range 1 + r.IntN(3) {
					r.change()
				}
			}
		})
	}
}

func TestWalker_ReusesWhatIsTheSame(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	text := NewLockBox("one")
	same := C("div", Class("a b"), Style{"color": "red"}, Attrs{"title": "x"}, T("p", "text"), On("click", func(context.Context, Event) {}))
	page := NewPage()
	page.DOM().Body().Add(same, C("div", text))

	render := func(old *NodeGroup) *NodeGroup {
		tree, err := page.runDiffPipeline(ctx, io.Discard, old)
		if err != nil {
			t.Fatal(err)
		}

		return tree
	}

	first := render(nil)
	html := func(tree *NodeGroup) *Tag { return tree.Get()[1].(*Tag) }
	kids := func(tree *NodeGroup) []any { return html(tree).nodes.Get()[1].(*Tag).nodes.Get() }

	if html(first) != html(render(first)) {
		t.Error("nothing changed, but the page was copied")
	}

	text.Set("two")

	second := render(first)
	if kids(first)[0] != kids(second)[0] {
		t.Error("the component that's the same was copied")
	}

	if kids(first)[1] == kids(second)[1] {
		t.Error("the component that changed wasn't copied")
	}

	if got := kids(first)[1].(*Tag).nodes.Get()[0]; got != "one" {
		t.Errorf("the old tree was changed: %v", got)
	}
}

// The browser is only told what's changed by mounting, as the HTML already has the IDs.
func TestPage_IDsInHTML(t *testing.T) {
	t.Parallel()

	mounted := 0
	newPage := func() *Page {
		comp := CM("p", Attrs{"id": "x"}, On("click", func(context.Context, Event) {}))
		comp.SetMount(func(context.Context) { mounted++ })

		page := NewPage()
		page.DOM().Body().Add(comp)

		return page
	}

	get := func() string {
		w := httptest.NewRecorder()
		newPage().ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil))

		return w.Body.String()
	}

	html := get()
	if html != get() {
		t.Error("the page isn't the same each time")
	}

	// html=1, head=2, title=3, body=4
	if want := `<p id="x" hid="5" hon="5-1|click"></p>`; !strings.Contains(html, want) {
		_, body, _ := strings.Cut(html, "<body")
		t.Errorf("want %s in %s", want, body)
	}

	if mounted != 0 {
		t.Error("mounted without a browser")
	}

	send, receive := make(chan MessageWS, 10), make(chan MessageWS)
	close(receive)

	if err := newPage().ServeWS(context.Background(), "test", send, receive); err != nil {
		t.Fatal(err)
	}

	close(send)

	var got []string
	for message := range send {
		got = append(got, string(message.Message))
	}

	if want := []string{"s|id|test", "s|ready"}; !slices.Equal(got, want) {
		t.Errorf("want %q, got %q", want, got)
	}

	if mounted != 1 {
		t.Errorf("want 1 mount, got %d", mounted)
	}
}

// Something that changes the copy must always be given a new one.
func TestWalker_AfterTaggerGetsEveryTag(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	page := NewPage()
	page.DOM().Body().Add(T("p", "text"))

	count := 0
	pp := NewPipelineProcessor("test")
	pp.AfterTagger = func(_ context.Context, _ io.Writer, tag *Tag) (*Tag, error) {
		count++

		return tag, nil
	}
	page.PipelineDiff().Add(pp)

	first, err := page.runDiffPipeline(ctx, io.Discard, nil)
	if err != nil {
		t.Fatal(err)
	}

	want := count

	if _, err = page.runDiffPipeline(ctx, io.Discard, first); err != nil {
		t.Fatal(err)
	}

	if count != want*2 {
		t.Errorf("got %d calls, want %d", count, want*2)
	}
}

// BenchmarkPage_SmallChange is an event that changes a single word, on a page that also has a table with 1,000 cells.
func BenchmarkPage_SmallChange(b *testing.B) {
	click := On("click", func(context.Context, Event) {})

	for name, cell := range map[string]func(value string) any{
		"tags":       func(value string) any { return T("td", Class("cell"), value) },
		"components": func(value string) any { return C("td", Class("cell"), value, click) },
	} {
		b.Run(name, func(b *testing.B) {
			body := T("tbody")

			for r := range 100 {
				row := T("tr")
				for c := range 10 {
					row.Add(cell("value " + strconv.Itoa(r*10+c)))
				}

				body.Add(row)
			}

			text := NewLockBox(0)
			page := NewPage()
			page.DOM().Body().Add(T("table", body), T("p", text))

			if _, err := page.renderWS(b.Context()); err != nil {
				b.Fatal(err)
			}

			b.ReportAllocs()

			for b.Loop() {
				text.Lock(func(v int) int { return v + 1 })

				diffs, err := page.renderWS(b.Context())
				if err != nil || len(diffs) != 1 {
					b.Fatal(len(diffs), err)
				}
			}
		})
	}
}

// BenchmarkPage_Connect is everything that's done when a browser connects to a page with a table of 1,000 components.
func BenchmarkPage_Connect(b *testing.B) {
	click := func(context.Context, Event) {}
	size := 0

	newPage := func() *Page {
		body := T("tbody")

		for r := range 100 {
			row := T("tr")
			for c := range 10 {
				row.Add(C("td", Class("cell"), "value "+strconv.Itoa(r*10+c), On("click", click)))
			}

			body.Add(row)
		}

		page := NewPage()
		page.DOM().Body().Add(T("table", body))

		return page
	}

	w := httptest.NewRecorder()
	newPage().ServeHTTP(w, httptest.NewRequestWithContext(b.Context(), http.MethodGet, "/", nil))
	_, hash, _ := strings.Cut(w.Body.String(), PageHashAttr+`="`)
	hash, _, _ = strings.Cut(hash, `"`)

	for range b.N {
		b.StopTimer()

		page := newPage()
		page.browserHash = hash
		send, receive := make(chan MessageWS, 10), make(chan MessageWS)
		// There's nothing to do after it's connected
		close(receive)
		b.StartTimer()

		if err := page.ServeWS(b.Context(), "bench", send, receive); err != nil {
			b.Fatal(err)
		}

		b.StopTimer()
		close(send)

		size = 0
		for message := range send {
			size += len(message.Message)
		}

		b.StartTimer()
	}

	b.ReportMetric(float64(size), "B/messages")
	b.ReportMetric(float64(w.Body.Len()), "B/html")
}

func messageFor(t *testing.T, page *Page, old, tree *NodeGroup) string {
	t.Helper()

	diffs, err := page.differ.Trees("doc", "", old, tree)
	if err != nil {
		t.Fatal(err)
	}

	return page.diffsToMsg(diffs)
}

// The same tag twice would be a problem for a render of a single component, as that changes the tree.
func checkNoDuplicates(t *testing.T, node any, seen map[any]bool) {
	t.Helper()

	switch v := node.(type) {
	case *NodeGroup:
		for _, kid := range v.Get() {
			checkNoDuplicates(t, kid, seen)
		}
	case *Tag:
		if seen[v] {
			t.Fatalf("%s %s is in the tree twice", v.name, v.GetAttributeValue(AttrID))
		}

		seen[v] = true

		checkNoDuplicates(t, v.nodes, seen)
	}
}

// randomPage has a bit of everything, and makes random changes to it.
type randomPage struct {
	*rand.Rand

	page *Page
	last string
	tags []Adder
	// Lists that can have their children changed
	lists []*LockBox[*NodeGroup]
	texts []*LockBox[string]
}

func newRandomPage(seed uint64) *randomPage {
	r := &randomPage{Rand: rand.New(rand.NewPCG(seed, 1)), page: NewPage()}
	r.page.DOM().Body().Add(r.node(0), r.node(0), r.node(0), r.node(0))

	return r
}

func (r *randomPage) word() string { return []string{"", "a", "b", "<i>", "a b"}[r.IntN(5)] }

func (r *randomPage) node(depth int) any {
	n := r.IntN(12)
	if depth > 4 {
		n = r.IntN(4)
	}

	switch n {
	case 0:
		return r.word()
	case 1:
		return r.IntN(3)
	case 2:
		box := Box(r.word())
		r.texts = append(r.texts, box.LockBox)

		return box
	case 3:
		return HTML("<b>" + strconv.Itoa(r.IntN(3)) + "</b>")
	case 4, 5:
		group := G()
		for range r.IntN(5) {
			group.Add(r.node(depth + 1))
		}

		box := Box(group)
		r.lists = append(r.lists, box.LockBox)

		return box
	case 6:
		return []*Component{C("i", r.node(depth+1)), C("u", r.word())}
	}

	var tag interface {
		Adder
		Tagger
	}

	switch n {
	case 7, 8:
		tag = T([]string{"div", "p", "BR"}[r.IntN(3)])
	case 9:
		tag = CM("section")
	case 10:
		// A type that isn't ours
		tag = &customComponent{Component: C("article"), r: r}
	default:
		tag = C("span", On("click", func(context.Context, Event) {}))
	}

	for range r.IntN(5) {
		tag.Add(r.node(depth + 1))
	}

	r.tags = append(r.tags, tag)

	return tag
}

func (r *randomPage) change() {
	n := r.IntN(12)
	r.last = "change " + strconv.Itoa(n)

	switch {
	case n < 2 && len(r.texts) != 0:
		r.texts[r.IntN(len(r.texts))].Set(r.word())
	case n < 7 && len(r.lists) != 0:
		box := r.lists[r.IntN(len(r.lists))]
		// The nodes, and not the values of any boxes
		list := slices.Clone(box.Get().group)

		switch r.IntN(5) {
		case 0:
			list = slices.Insert(list, r.IntN(len(list)+1), r.node(3))
		case 1:
			if len(list) != 0 {
				i := r.IntN(len(list))
				list = slices.Delete(list, i, i+1)
			}
		case 2:
			r.Shuffle(len(list), func(i, j int) { list[i], list[j] = list[j], list[i] })
		case 3:
			// The same one twice
			if len(list) != 0 {
				list = slices.Insert(list, r.IntN(len(list)+1), list[r.IntN(len(list))])
			}
		case 4:
			slices.Reverse(list)
		}

		box.Set(G(list...))
	case len(r.tags) != 0:
		tag := r.tags[r.IntN(len(r.tags))]

		switch r.IntN(7) {
		case 0:
			tag.Add(Class(r.word()))
		case 1:
			tag.Add(ClassOff([]string{"a", "b"}[r.IntN(2)]))
		case 2:
			tag.Add(Style{[]string{"color", "top"}[r.IntN(2)]: r.word()})
		case 3:
			tag.Add(Attrs{[]string{"title", "class", "style"}[r.IntN(3)]: r.word()})
		case 4:
			tag.Add(AttrsOff{"title"})
		case 5:
			tag.Add(r.node(3))
		case 6:
			// Only components can have one
			if _, plain := tag.(*Tag); !plain {
				tag.Add(On("keydown", func(context.Context, Event) {}))
			}
		}
	}
}

// customComponent has its own version of the functions we'd otherwise skip.
type customComponent struct {
	*Component

	r *randomPage
}

func (c *customComponent) GetNodes() *NodeGroup {
	return G(c.Component.GetNodes(), fmt.Sprint(len(c.r.tags)))
}

func (c *customComponent) GetAttributes() []Attributer {
	return append(c.Component.GetAttributes(), NewAttribute("data-tags", strconv.Itoa(len(c.r.tags)/4)))
}
