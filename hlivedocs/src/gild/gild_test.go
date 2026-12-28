package gild

import (
	"bytes"
	"html"
	"regexp"
	"strings"
	"sync"
	"testing"

	l "github.com/SamHennessy/hlive"
	"github.com/odvcencio/gotreesitter/grammars"
)

const goSnippet = `package main

// entry point
func main() {
	s := "hello"
	_ = s
}
`

func render(t *testing.T, tag *l.Tag) string {
	t.Helper()

	var buf bytes.Buffer
	if err := l.NewRenderer().HTML(&buf, tag); err != nil {
		t.Fatalf("render: %v", err)
	}

	return buf.String()
}

func TestHighlight_Basic(t *testing.T) {
	tag, err := Highlight(goSnippet, "go")
	if err != nil {
		t.Fatalf("Highlight: %v", err)
	}

	if tag.GetName() != "code" {
		t.Fatalf("GetName() = %q, want %q", tag.GetName(), "code")
	}

	rendered := render(t, tag)

	if !strings.Contains(rendered, `class="gild"`) {
		t.Fatalf("root tag missing base class, got: %s", rendered)
	}

	if !regexp.MustCompile(`class="gild-[a-z0-9-]+"`).MatchString(rendered) {
		t.Fatalf("expected at least one gild-<capture> span, got: %s", rendered)
	}

	// Stripping tags and undoing hlive's HTML escaping should reconstruct
	// the exact original source: every byte of source must show up as
	// either span text or gap text, in order, with nothing dropped or
	// duplicated.
	stripped := regexp.MustCompile(`<[^>]*>`).ReplaceAllString(rendered, "")
	if got := html.UnescapeString(stripped); got != goSnippet {
		t.Fatalf("rendered text does not reconstruct source.\n got: %q\nwant: %q", got, goSnippet)
	}
}

func TestHighlight_UnknownLanguage(t *testing.T) {
	if _, err := Highlight("some code", "not-a-real-language-xyz"); err == nil {
		t.Fatal("expected an error for an unknown language, got nil")
	}
}

func TestHighlight_Deterministic(t *testing.T) {
	tag1, err := Highlight(goSnippet, "go")
	if err != nil {
		t.Fatalf("Highlight: %v", err)
	}

	tag2, err := Highlight(goSnippet, "go")
	if err != nil {
		t.Fatalf("Highlight: %v", err)
	}

	html1 := render(t, tag1)
	html2 := render(t, tag2)

	if html1 != html2 {
		t.Fatalf("Highlight is not deterministic:\n%s\nvs\n%s", html1, html2)
	}
}

func TestHighlight_EscapesHTML(t *testing.T) {
	source := "package main\n\nfunc main() {\n\ts := \"<a>&\"\n\t_ = s\n}\n"

	tag, err := Highlight(source, "go")
	if err != nil {
		t.Fatalf("Highlight: %v", err)
	}

	rendered := render(t, tag)

	if !strings.Contains(rendered, "&lt;a&gt;&amp;") {
		t.Fatalf("expected escaped string literal, got: %s", rendered)
	}

	if strings.Contains(rendered, `<a>`) {
		t.Fatalf("found unescaped source text in output: %s", rendered)
	}
}

func TestHighlight_Concurrent(t *testing.T) {
	var wg sync.WaitGroup

	for i := 0; i < 32; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			if _, err := Highlight(goSnippet, "go"); err != nil {
				t.Errorf("Highlight: %v", err)
			}
		}()
	}

	wg.Wait()
}

func TestSupportedLanguage(t *testing.T) {
	backend, ok := SupportedLanguage("go")
	if !ok {
		t.Fatal("SupportedLanguage(go) = not ok, want a recognized language")
	}

	if backend == grammars.ParseBackendUnsupported {
		t.Fatalf("SupportedLanguage(go) backend = %q, want a usable backend", backend)
	}

	if _, ok := SupportedLanguage("not-a-real-language-xyz"); ok {
		t.Fatal("SupportedLanguage should report unknown languages as not ok")
	}
}
