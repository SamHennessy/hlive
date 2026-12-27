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
