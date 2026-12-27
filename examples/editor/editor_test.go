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
	coloured := false

	for _, line := range lines {
		text := ""
		for _, seg := range line {
			text += seg.text
			coloured = coloured || seg.class != ""
		}

		got = append(got, text)
	}

	if strings.Join(got, "\n") != source {
		t.Errorf("text changed: %q", got)
	}

	if !coloured {
		t.Error("nothing was coloured")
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
		{"inside a name", code, "func main()", "func maxin()",
			[]segment{{class: "k", text: "func"}, {text: " "}, {class: "f", text: "maxin"}, {class: "p", text: "()"}}},
		{"start of a name", code, "func main()", "func xmain()",
			[]segment{{class: "k", text: "func"}, {text: " "}, {class: "f", text: "xmain"}, {class: "p", text: "()"}}},
		{"at the end", code, "func main()", "func main() {",
			[]segment{{class: "k", text: "func"}, {text: " "}, {class: "f", text: "main"}, {class: "p", text: "() {"}}},
		{"after a space in a comment", []segment{{class: "c", text: "// a "}}, "// a ", "// a b", []segment{{class: "c", text: "// a b"}}},
		{"after a space between things", code, "func main()", "func xmain()",
			[]segment{{class: "k", text: "func"}, {text: " "}, {class: "f", text: "xmain"}, {class: "p", text: "()"}}},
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
