package hlive_test

import (
	"context"
	"io"
	"testing"

	l "github.com/SamHennessy/hlive"
)

func TestDiffer_HTMLUpdate(t *testing.T) {
	t.Parallel()

	content := l.Box(l.HTML("<b>old</b>"))

	page := l.NewPage()
	page.DOM().Body().Add(l.T("div", content))

	render := func() *l.NodeGroup {
		tree, err := page.RunDiffPipeline(context.Background(), io.Discard)
		if err != nil {
			t.Fatal(err)
		}

		return tree
	}

	diff := func(oldTree, newTree *l.NodeGroup) []l.Diff {
		diffs, err := l.NewDiffer().Trees("doc", "", oldTree, newTree)
		if err != nil {
			t.Fatal(err)
		}

		return diffs
	}

	before := render()

	if diffs := diff(before, render()); len(diffs) != 0 {
		t.Fatalf("no change: expected no diffs, got %d", len(diffs))
	}

	content.Set("<b>new</b>")

	diffs := diff(before, render())
	if len(diffs) != 1 {
		t.Fatalf("expected 1 diff, got %d", len(diffs))
	}

	if diffs[0].Type != l.DiffUpdate || diffs[0].HTML == nil || *diffs[0].HTML != "<b>new</b>" {
		t.Errorf("unexpected diff: %#v", diffs[0])
	}
}

func TestNewDiffer_JavaScriptIsACopy(t *testing.T) {
	t.Parallel()

	a, b := l.NewDiffer(), l.NewDiffer()

	if len(a.JavaScript) == 0 || len(a.JavaScript) >= len(l.PageJavaScript) {
		t.Fatalf("JavaScript not minified: %d bytes", len(a.JavaScript))
	}

	want := b.JavaScript[0]
	a.JavaScript[0] = want + 1

	if b.JavaScript[0] != want {
		t.Error("changing one Differ's JavaScript changed another's")
	}
}

func BenchmarkNewPage(b *testing.B) {
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		l.NewPage()
	}
}
