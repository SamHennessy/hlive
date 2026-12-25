package hlive_test

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"

	l "github.com/SamHennessy/hlive"
	"github.com/vmihailenco/msgpack/v5"
)

// renderKid returns the HTML that a page has for a node, without the ID that only the first page has.
func renderKid(t *testing.T, node any) string {
	t.Helper()

	page := l.NewPage()
	page.DOM().Body().Add(l.T("main", node))

	var buf bytes.Buffer
	if _, err := page.RunRenderPipeline(context.Background(), &buf); err != nil {
		t.Fatal(err)
	}

	_, after, _ := strings.Cut(buf.String(), "<main>")
	html, _, _ := strings.Cut(after, "</main>")

	return html
}

type tagGetter struct{ tag l.Tagger }

func (g tagGetter) GetTagger() l.Tagger { return g.tag }

func TestNode_HTMLPointer(t *testing.T) {
	t.Parallel()

	html := l.HTML("<i>a</i>")

	var none *l.HTML

	for name, node := range map[string]any{
		"tag":   l.T("p", &html, none),
		"group": l.T("p", l.G(&html, none)),
		"box":   l.T("p", l.Box(&html), l.Box(none)),
	} {
		if got, want := renderKid(t, node), "<p><i>a</i></p>"; got != want {
			t.Errorf("%s: want %s, got %s", name, want, got)
		}
	}
}

func TestNode_GetTagger(t *testing.T) {
	t.Parallel()

	getter := tagGetter{l.T("b", "a")}

	for name, node := range map[string]any{
		"tag":     l.T("p", getter),
		"group":   l.T("p", l.G(getter)),
		"element": l.T("p", l.E(getter)),
		"box":     l.T("p", l.Box(getter)),
	} {
		if got, want := renderKid(t, node), "<p><b>a</b></p>"; got != want {
			t.Errorf("%s: want %s, got %s", name, want, got)
		}
	}

	if got, want := renderKid(t, l.T("p", tagGetter{}, l.G(tagGetter{}))), "<p></p>"; got != want {
		t.Errorf("nil: want %s, got %s", want, got)
	}
}

func TestAttribute_StyleLockBox(t *testing.T) {
	t.Parallel()

	for name, wrap := range map[string]func(any) any{
		"tag":     func(el any) any { return el },
		"element": func(el any) any { return l.E(el) },
	} {
		color := l.NewLockBox("red")
		div := l.T("div", wrap(l.StyleLockBox{"color": color}))

		check := func(want string) {
			t.Helper()

			if got := div.GetAttributeValue("style"); got != want {
				t.Errorf("%s: want %q, got %q", name, want, got)
			}
		}

		check("color:red;")
		color.Set("blue")
		check("color:blue;")
		div.Add(wrap(l.StyleLockBox{"color": l.NewLockBox("green")}))
		check("color:green;")
		div.Add(wrap(l.StyleOff{"color", "missing"}))
		check("")
	}
}

func TestAttribute_Class(t *testing.T) {
	t.Parallel()

	div := l.T("div")

	for _, step := range []struct {
		el   any
		want string
	}{
		{l.Class("b  a b"), "b a"},
		{l.ClassList{"d", "a", "c"}, "b a d c"},
		{l.ClassOff("a missing"), "b d c"},
		{l.ClassListOff{"d", "missing"}, "b c"},
		{l.Class("a"), "b c a"},
		{l.ClassOff("a b c"), ""},
	} {
		div.Add(step.el)

		if got := div.GetAttributeValue("class"); got != step.want {
			t.Errorf("%#v: want %q, got %q", step.el, step.want, got)
		}
	}
}

func TestTag_Msgpack(t *testing.T) {
	t.Parallel()

	tag := l.T("div", l.Attrs{"id": "a"}, l.Class("b a"), "text")
	for _, name := range []string{"color", "top", "left", "width", "height"} {
		tag.Add(l.Style{name: "value-" + name})
	}

	data, err := msgpack.Marshal(tag)
	if err != nil {
		t.Fatal(err)
	}

	got := &l.Tag{}
	if err := msgpack.Unmarshal(data, got); err != nil {
		t.Fatal(err)
	}

	if want, got := renderKid(t, tag), renderKid(t, got); got != want {
		t.Errorf("want %s, got %s", want, got)
	}

	// They can still be changed
	got.Add(l.Class("b c"), l.ClassOff("a"), l.StyleOff{"top", "left", "width", "height"})

	if want, got := `class="b c"`, renderKid(t, got); !strings.Contains(got, want) {
		t.Errorf("want %s, got %s", want, got)
	}

	if want, got := `style="color:value-color;"`, renderKid(t, got); !strings.Contains(got, want) {
		t.Errorf("want %s, got %s", want, got)
	}
}

func TestTag_AddInvalid(t *testing.T) { //nolint:paralleltest // Changes a global
	logs := &bytes.Buffer{}
	original := l.LoggerDev
	l.LoggerDev = slog.New(slog.NewTextHandler(logs, nil))

	defer func() { l.LoggerDev = original }()

	tag := l.T("div", struct{}{}, "a")

	if !strings.Contains(logs.String(), "invalid node") {
		t.Errorf("not logged: %q", logs.String())
	}

	if got, want := renderKid(t, tag), "<div>a</div>"; got != want {
		t.Errorf("want %s, got %s", want, got)
	}
}

// The browser finds a component by its ID, so a change in one has to start from there
func TestDiffer_ComponentStartsPath(t *testing.T) {
	t.Parallel()

	tree := func(text, class string) *l.Tag {
		return l.T("div", l.T("p"), l.T("section",
			l.T("div", l.NewAttribute(l.AttrID, "outer"),
				l.T("p"),
				l.T("ul", l.T("li"), l.T("li", l.NewAttribute(l.AttrID, "inner"), l.Class(class), l.T("b", text))),
				l.T("i", text),
			)),
			l.T("u", text),
		)
	}

	diffs, err := l.NewDiffer().Trees("doc", "", tree("a", "a"), tree("b", "b"))
	if err != nil {
		t.Fatal(err)
	}

	got := make([]string, 0, len(diffs))
	for i := range diffs {
		got = append(got, diffs[i].Root+" "+diffs[i].Path)
	}

	// An attribute is found using the parent
	want := []string{"outer >1>1", "inner >0>0", "outer >2>0", "doc >2>0"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("want %q, got %q", want, got)
	}
}

func TestPage_MountHooks(t *testing.T) {
	t.Parallel()

	var calls []string

	content := l.Box("")
	page := l.NewPage()
	page.DOM().Body().Add(l.T("p", content))
	page.HookMountAdd(func(context.Context, *l.Page) { calls = append(calls, "mount") })
	page.HookAfterRenderAdd(func(_ context.Context, diffs []l.Diff, _ chan<- l.MessageWS) {
		for i := range diffs {
			if diffs[i].Text != nil && *diffs[i].Text == "from hook" {
				calls = append(calls, "render")
			}
		}
	})
	page.HookBeforeMountAdd(func(context.Context, *l.Page) {
		calls = append(calls, "before")

		content.Set("from hook")
	})

	connect(t, page)

	if got, want := strings.Join(calls, " "), "before render mount"; got != want {
		t.Errorf("want %q, got %q", want, got)
	}
}
