package hlive_test

import (
	"context"
	"strings"
	"testing"
	"unicode/utf8"

	l "github.com/SamHennessy/hlive"
)

// A message ends at a line break, and a browser closes the connection if a text message isn't UTF-8
func TestPage_DiffContentEncoding(t *testing.T) {
	t.Parallel()

	text := l.NewLockBox("start")
	render := make(chan func(), 1)

	_, server := newPageServer(t, 10, func() *l.Page {
		page := l.NewPage()
		page.DOM().Body().Add(l.T("p", text))
		page.HookMountAdd(func(ctx context.Context, _ *l.Page) {
			render <- func() { l.Render(ctx) }
		})

		return page
	})

	conn, _ := dialPage(t, server)

	text.Set("a|b\\c\nd \xff 🙂")
	(<-render)()

	want := "|t|a|b\\\\c\\nd \uFFFD 🙂\n"

	for {
		msg := readString(t, conn)
		if !strings.HasPrefix(msg, "d|") {
			continue
		}

		if !utf8.ValidString(msg) {
			t.Fatalf("not UTF-8: %q", msg)
		}

		if !strings.HasSuffix(msg, want) || strings.Count(msg, "\n") != 1 {
			t.Fatalf("got %q, want it to end with %q", msg, want)
		}

		return
	}
}
