package calculator

import (
	"net/http"
	"net/http/httptest"
	"runtime"
	"testing"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivetest"
	"github.com/playwright-community/playwright-go"
)

// open shows the page in a headless browser.
func open(t *testing.T, platform string, ready func(choose func(percent int))) playwright.Page {
	t.Helper()

	if testing.Short() {
		t.Skip("needs a browser")
	}

	mux := http.NewServeMux()
	mux.Handle("/", l.NewPageServer(func() *l.Page { return Page(platform, ready) }))
	mux.Handle("/assets/", http.FileServerFS(Assets))

	server := httptest.NewServer(mux)
	t.Cleanup(func() {
		server.CloseClientConnections()
		server.Close()
	})

	page := hlivetest.NewBrowserPage()
	page.SetDefaultTimeout(5000)
	t.Cleanup(func() { _ = page.Close() })

	if _, err := page.Goto(server.URL); err != nil {
		t.Fatal(err)
	}

	waitFor(t, page, `typeof hlive !== "undefined" && hlive.ready`)

	return page
}

func waitFor(t *testing.T, page playwright.Page, expression string) {
	t.Helper()

	if _, err := page.WaitForFunction("() => "+expression, nil); err != nil {
		t.Fatalf("waiting for %s: %v", expression, err)
	}
}

func waitForTip(t *testing.T, page playwright.Page, tip, total string) {
	t.Helper()
	waitFor(t, page, `[...document.querySelectorAll("dd")].map((el) => el.textContent).join() === "`+tip+","+total+`"`)
}

func TestTip(t *testing.T) {
	page := open(t, "web", nil)

	if err := page.Locator("input").Fill("80.50"); err != nil {
		t.Fatal(err)
	}

	waitForTip(t, page, "12.08", "92.58")

	if err := page.Locator("button:nth-child(3)").Click(); err != nil {
		t.Fatal(err)
	}

	waitForTip(t, page, "16.10", "96.60")
}

// The menu uses this
func TestChooseFromOutside(t *testing.T) {
	chooser := make(chan func(int), 1)
	page := open(t, runtime.GOOS, func(choose func(int)) { chooser <- choose })

	if err := page.Locator("input").Fill("80.50"); err != nil {
		t.Fatal(err)
	}

	waitForTip(t, page, "12.08", "92.58")

	(<-chooser)(10)
	waitForTip(t, page, "8.05", "88.55")
}

func TestStylesheets(t *testing.T) {
	for _, platform := range []string{"app", "web", "darwin", "windows", "linux", "ios", "android"} {
		if _, err := Assets.Open("assets/" + platform + ".css"); err != nil {
			t.Error(err)
		}
	}
}
