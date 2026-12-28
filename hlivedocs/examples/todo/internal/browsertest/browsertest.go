// Package browsertest opens an app's page in a headless browser, for the tests of the three apps.
//
// It's a quick check of what a page does. It isn't a phone, so it can't tell you if a page looks right on one.
package browsertest

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivetest"
	"github.com/playwright-community/playwright-go"
)

// Page is a page that's open in a browser.
type Page struct {
	playwright.Page

	t *testing.T
}

// Site serves the page, and the files under /assets/, until the test ends.
func Site(t *testing.T, page func() *l.Page, assets fs.FS) string {
	t.Helper()

	if testing.Short() {
		t.Skip("needs a browser")
	}

	mux := http.NewServeMux()
	mux.Handle("/", l.NewPageServer(page))
	mux.Handle("/assets/", http.FileServer(http.FS(assets)))

	server := httptest.NewServer(mux)
	t.Cleanup(func() {
		server.CloseClientConnections()
		server.Close()
	})

	return server.URL
}

// Open opens the site in a new tab, and waits for HLive to connect.
func Open(t *testing.T, url string, width, height int) *Page {
	t.Helper()

	page := &Page{Page: hlivetest.NewBrowserPage(), t: t}
	page.SetDefaultTimeout(5000)

	t.Cleanup(func() {
		if err := page.Close(); err != nil {
			t.Error(err)
		}
	})

	if err := page.SetViewportSize(width, height); err != nil {
		t.Fatal(err)
	}

	if _, err := page.Goto(url); err != nil {
		t.Fatal(err)
	}

	page.WaitFor(`typeof hlive !== "undefined" && hlive.ready`)

	return page
}

// WaitFor waits until a JavaScript expression is true. Use it for everything that you expect to see, as the page changes
// a moment after an event is sent.
func (p *Page) WaitFor(expression string) {
	p.t.Helper()

	if _, err := p.WaitForFunction("() => "+expression, nil); err != nil {
		p.t.Fatalf("waiting for %s: %v", expression, err)
	}
}

func (p *Page) Click(selector string) {
	p.t.Helper()

	if err := p.Locator(selector).First().Click(); err != nil {
		p.t.Fatalf("click %s: %v", selector, err)
	}
}

func (p *Page) Fill(selector, text string) {
	p.t.Helper()

	if err := p.Locator(selector).First().Fill(text); err != nil {
		p.t.Fatalf("fill %s: %v", selector, err)
	}
}

func (p *Page) Press(key string) {
	p.t.Helper()

	if err := p.Keyboard().Press(key); err != nil {
		p.t.Fatalf("press %s: %v", key, err)
	}
}

// Snapshot saves a picture of the page in the folder named by UITEST_SNAPSHOTS, if it's set.
func (p *Page) Snapshot(name string) {
	p.t.Helper()

	folder := os.Getenv("UITEST_SNAPSHOTS")
	if folder == "" {
		return
	}

	if err := os.MkdirAll(folder, 0o700); err != nil {
		p.t.Fatal(err)
	}

	if _, err := p.Screenshot(playwright.PageScreenshotOptions{Path: playwright.String(filepath.Join(folder, name))}); err != nil {
		p.t.Error(err)
	}
}

// Type types into whatever has the focus.
func (p *Page) Type(text string) {
	p.t.Helper()

	if err := p.Keyboard().Type(text); err != nil {
		p.t.Fatalf("type %q: %v", text, err)
	}
}
