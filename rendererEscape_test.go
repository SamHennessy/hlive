package hlive //nolint:testpackage // for things that are private

import (
	"bytes"
	"html"
	"testing"
)

func TestAppendEscaped_SameAsStandardLibrary(t *testing.T) {
	t.Parallel()

	for _, text := range []string{
		"", "plain", `<a href="x">'&'</a>`, "&", "&&&", `"`, "end<", ">start", "🙂 <b> é", "&amp;", "a\nb\tc",
	} {
		if got, want := string(appendEscaped(nil, text)), html.EscapeString(text); got != want {
			t.Errorf("%q: got %q, want %q", text, got, want)
		}
	}
}

// The renderer reads our own tags directly, which has to give the same HTML as their public functions
func TestRenderer_PlainTagSameAsGetAttributes(t *testing.T) {
	t.Parallel()

	tag := T("div",
		Attrs{"id": `a"b`, "title": "<&>"},
		Class("one two"), ClassOff("one"), Class("three"),
		Style{"color": "red"},
		"text <b>", T("br"), HTML("<i>raw</i>"), 5, G("in ", T("span", Class("x"), "group")),
	)

	want := `<div`

	var attrs bytes.Buffer
	if err := NewRenderer().Attribute(tag.GetAttributes(), &attrs); err != nil {
		t.Fatal(err)
	}

	want += attrs.String() + `>text &lt;b&gt;<br><i>raw</i>5in <span class="x">group</span></div>`

	var got bytes.Buffer
	if err := NewRenderer().HTML(&got, tag); err != nil {
		t.Fatal(err)
	}

	if got.String() != want {
		t.Errorf("got  %s\nwant %s", got.String(), want)
	}

	if class := tag.GetAttributeValue("class"); class != "two three" {
		t.Errorf("class: got %q", class)
	}
}
