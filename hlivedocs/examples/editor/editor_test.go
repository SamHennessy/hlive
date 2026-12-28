package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func notStale() bool { return false }

func TestHighlighterLinesKeepTheText(t *testing.T) {
	source := "package main\n\n/* two\nlines */\nfunc main() {\n\tprintln(\"hi\")\n}\n"

	lines := NewHighlighter().Lines("main.go", source, notStale)

	var got []string
	colored := false

	for _, line := range lines {
		text := ""
		for _, seg := range line {
			text += seg.text
			colored = colored || seg.class != ""
		}

		got = append(got, text)
	}

	if strings.Join(got, "\n") != source {
		t.Errorf("text changed: %q", got)
	}

	if !colored {
		t.Error("nothing was colored")
	}
}

func TestHighlighterUnknownLanguage(t *testing.T) {
	lines := NewHighlighter().Lines("notes.unknown", "a\nb", notStale)

	if len(lines) != 2 || lines[1][0] != (segment{text: "b"}) {
		t.Errorf("got %v", lines)
	}
}

func TestViewKeepsLinesThatAreTheSame(t *testing.T) {
	v := &view{shown: newShown()}
	v.setText("one\ntwo\nthree")

	before := append([]line(nil), v.lines...)

	// A changed line, then a new one
	v.setText("one\ntwo!\nnew\nthree")

	if len(v.lines) != 4 {
		t.Fatalf("got %d lines", len(v.lines))
	}

	if v.lines[0].el != before[0].el || v.lines[3].el != before[2].el {
		t.Error("an unchanged line got a new element")
	}

	if v.lines[1].id != before[1].id || v.lines[1].el == before[1].el {
		t.Error("the changed line should keep its ID and get a new element")
	}

	if v.lines[2].id == before[2].id {
		t.Error("the new line needs its own ID")
	}
}

func TestDocumentKeepsWindowsLineEndings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.txt")
	if err := os.WriteFile(path, []byte("a\r\nb\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	doc := NewDocument()
	if err := doc.Open(path); err != nil {
		t.Fatal(err)
	}

	if doc.Text() != "a\nb\n" || doc.Modified() {
		t.Fatalf("text %q modified %v", doc.Text(), doc.Modified())
	}

	doc.SetText("a\nb\nc\n")

	if !doc.Modified() {
		t.Error("should be modified")
	}

	if err := doc.Save(path); err != nil {
		t.Fatal(err)
	}

	data, _ := os.ReadFile(path)
	if string(data) != "a\r\nb\r\nc\r\n" || doc.Modified() {
		t.Errorf("saved %q modified %v", data, doc.Modified())
	}
}

func TestCarrySegments(t *testing.T) {
	comment := []segment{{class: "c", text: "// typ"}}
	code := []segment{{class: "k", text: "func"}, {text: " "}, {class: "f", text: "main"}, {class: "p", text: "()"}}

	tests := []struct {
		name    string
		old     []segment
		oldText string
		text    string
		want    []segment
	}{
		{"more of a comment", comment, "// typ", "// type", []segment{{class: "c", text: "// type"}}},
		{"less of a comment", comment, "// typ", "// ty", []segment{{class: "c", text: "// ty"}}},
		{
			"inside a name", code, "func main()", "func maxin()",
			[]segment{{class: "k", text: "func"}, {text: " "}, {class: "f", text: "maxin"}, {class: "p", text: "()"}},
		},
		{
			"start of a name", code, "func main()", "func xmain()",
			[]segment{{class: "k", text: "func"}, {text: " "}, {class: "f", text: "xmain"}, {class: "p", text: "()"}},
		},
		{
			"at the end", code, "func main()", "func main() {",
			[]segment{{class: "k", text: "func"}, {text: " "}, {class: "f", text: "main"}, {class: "p", text: "() {"}},
		},
		{"after a space in a comment", []segment{{class: "c", text: "// a "}}, "// a ", "// a b", []segment{{class: "c", text: "// a b"}}},
		{
			"after a space between things", code, "func main()", "func xmain()",
			[]segment{{class: "k", text: "func"}, {text: " "}, {class: "f", text: "xmain"}, {class: "p", text: "()"}},
		},
		{"wide characters", []segment{{class: "s", text: `"世界"`}}, `"世界"`, `"世人界"`, []segment{{class: "s", text: `"世人界"`}}},
		{"all of it replaced", comment, "// typ", "x", []segment{{text: "x"}}},
		{"emptied", comment, "// typ", "", nil},
		{"was empty", nil, "", "a", []segment{{text: "a"}}},
	}

	for _, tt := range tests {
		got := carrySegments(tt.old, tt.oldText, tt.text)

		if !sameSegments(got, tt.want) {
			t.Errorf("%s: got %v, want %v", tt.name, got, tt.want)
		}

		text := ""
		for _, seg := range got {
			text += seg.text
		}

		if text != tt.text {
			t.Errorf("%s: the text became %q", tt.name, text)
		}
	}
}

func TestHighlighterStale(t *testing.T) {
	h := NewHighlighter()

	if lines := h.Lines("a.go", "package main\n", func() bool { return true }); lines != nil {
		t.Errorf("stale work should be dropped, got %v", lines)
	}

	// And it still works for the next one
	if lines := h.Lines("a.go", "package main\n", notStale); len(lines) != 2 {
		t.Errorf("got %d lines", len(lines))
	}
}

func TestHighlighterPicksTheLanguageFromTheName(t *testing.T) {
	h := NewHighlighter()
	source := "def f():\n    return 1\n"

	python := h.Lines("a.py", source, notStale)
	if len(python) != 3 || python[0][0] != (segment{class: "gild-keyword", text: "def"}) {
		t.Errorf("as Python it's %v", python)
	}

	text := h.Lines("a.txt", source, notStale)
	if len(text) != 3 || len(text[0]) != 1 || text[0][0] != (segment{text: "def f():"}) {
		t.Errorf("as text it's %v", text)
	}
}

func TestHighlighterEmpty(t *testing.T) {
	lines := NewHighlighter().Lines("a.go", "", notStale)
	if len(lines) != 1 || len(lines[0]) != 0 {
		t.Errorf("got %v", lines)
	}
}

func TestViewColor(t *testing.T) {
	v := &view{shown: newShown()}
	v.setText("one\ntwo")

	before := append([]line(nil), v.lines...)

	// For text with a different number of lines, so it's out of date
	v.color([][]segment{{{class: "a", text: "one"}}})

	if v.lines[0].el != before[0].el {
		t.Error("colors for other text were used")
	}

	v.color([][]segment{{{class: "a", text: "one"}}, {{text: "two"}}})

	if v.lines[0].el == before[0].el || v.lines[0].segments[0].class != "a" {
		t.Error("the first line wasn't colored")
	}

	if v.lines[0].id != before[0].id {
		t.Error("a colored line keeps its ID")
	}

	if v.lines[1].el != before[1].el {
		t.Error("a line with the same colors got a new element")
	}
}

func TestViewTypingCarriesColors(t *testing.T) {
	v := &view{shown: newShown()}
	v.setText("// note")
	v.color([][]segment{{{class: "gild-comment", text: "// note"}}})

	v.setText("// notes")

	if got := v.lines[0].segments; len(got) != 1 || got[0] != (segment{class: "gild-comment", text: "// notes"}) {
		t.Errorf("got %v", got)
	}
}

func TestViewRemovesLines(t *testing.T) {
	v := &view{shown: newShown()}
	v.setText("one\ntwo\nthree")

	before := append([]line(nil), v.lines...)

	v.setText("one\nthree")

	if len(v.lines) != 2 || v.lines[0].el != before[0].el || v.lines[1].el != before[2].el {
		t.Error("the lines that are left should keep their elements")
	}

	v.setText("")

	if len(v.lines) != 1 || v.lines[0].text != "" {
		t.Errorf("no text is one empty line, got %d", len(v.lines))
	}
}

func TestDocument(t *testing.T) {
	doc := NewDocument()

	if doc.Name() != untitled || doc.Path() != "" || doc.Modified() || doc.Text() == "" {
		t.Errorf("a new document is %q at %q, modified %v", doc.Name(), doc.Path(), doc.Modified())
	}

	if title(doc) != untitled {
		t.Errorf("the title is %q", title(doc))
	}

	changes := 0
	doc.onChange = func() { changes++ }

	doc.SetText("package main\n")

	if !doc.Modified() || title(doc) != untitled+" — Edited" {
		t.Errorf("after a change modified is %v, and the title %q", doc.Modified(), title(doc))
	}

	path := filepath.Join(t.TempDir(), "saved.go")
	if err := doc.Save(path); err != nil {
		t.Fatal(err)
	}

	if doc.Modified() || doc.Path() != path || doc.Name() != "saved.go" || title(doc) != "saved.go" {
		t.Errorf("after saving it's %q at %q, modified %v", doc.Name(), doc.Path(), doc.Modified())
	}

	if data, _ := os.ReadFile(path); string(data) != "package main\n" {
		t.Errorf("saved %q", data)
	}

	// Back to what was saved
	doc.SetText("package main\n\n")
	doc.SetText("package main\n")

	if doc.Modified() {
		t.Error("it's the same as the file again")
	}

	if changes == 0 {
		t.Error("onChange wasn't called")
	}
}

func TestDocumentErrors(t *testing.T) {
	doc := NewDocument()
	doc.SetText("mine")

	dir := t.TempDir()

	if err := doc.Open(filepath.Join(dir, "missing.go")); err == nil {
		t.Error("opening a file that isn't there should fail")
	}

	if err := doc.Save(filepath.Join(dir, "no-such-folder", "a.go")); err == nil {
		t.Error("saving to a folder that isn't there should fail")
	}

	// It's left as it was
	if doc.Text() != "mine" || doc.Path() != "" || !doc.Modified() {
		t.Errorf("it's now %q at %q, modified %v", doc.Text(), doc.Path(), doc.Modified())
	}
}
