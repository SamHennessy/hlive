package systemtests_test

import (
	"context"
	"testing"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivetest"
	"github.com/playwright-community/playwright-go"
)

// A browser can restore a page from its back/forward cache with the WebSocket already closed. The page must load again
// to get a new session, otherwise it's left covered by the disconnect overlay.
func TestBrowser_BackForwardCache(t *testing.T) {
	t.Parallel()

	if testing.Short() {
		t.Skip("skipping test in short mode.")
	}

	server := hlivetest.NewServer(func() *l.Page {
		count := l.Box(0)

		page := l.NewPage()

		page.DOM().Body().Add(
			l.T("div", l.Attrs{"id": "content"}, count),
			l.C("button", l.Attrs{"id": "btn"}, "Click Me",
				l.On("click", func(ctx context.Context, e l.Event) {
					count.Lock(func(v int) int {
						return v + 1
					})
				})),
		)

		return page
	})
	defer func() { server.PageSessionStore.Done <- true }()

	pwpage := newBackForwardCachePage(t)

	// The restored page is replaced by a reload, so keep the evidence that it was restored outside the page
	hlivetest.FatalOnErr(t, pwpage.AddInitScript(playwright.Script{Content: playwright.String(
		`window.addEventListener("pageshow", (e) => { if (e.persisted) sessionStorage.setItem("restored", "1"); });`,
	)}))

	const connected = "() => typeof hlive !== \"undefined\" && hlive.sessID !== 1 && hlive.conn.readyState === 1"

	_, err := pwpage.Goto(server.HTTPServer.URL)
	hlivetest.FatalOnErr(t, err)
	_, err = pwpage.WaitForFunction(connected, nil)
	hlivetest.FatalOnErr(t, err)

	hlivetest.ClickAndWait(t, pwpage, "#btn")
	hlivetest.Diff(t, "1", hlivetest.TextContent(t, pwpage, "#content"))

	_, err = pwpage.Goto(server.HTTPServer.URL + "/other")
	hlivetest.FatalOnErr(t, err)

	// Not GoBack, it waits for a load event that a restored page doesn't send
	_, err = pwpage.Evaluate("() => { setTimeout(() => history.back(), 0) }")
	hlivetest.FatalOnErr(t, err)

	// Without this the test would pass when the browser simply loads the page again
	const cacheResult = `() => {
		if (location.pathname !== "/") return "";
		if (sessionStorage.getItem("restored") === "1") return "restored";
		const nav = performance.getEntriesByType("navigation")[0];
		if (!nav || !nav.notRestoredReasons) return "";
		return nav.notRestoredReasons.reasons.map((r) => r.reason).join(",");
	}`

	handle, err := pwpage.WaitForFunction(cacheResult, nil)
	hlivetest.FatalOnErr(t, err)
	result, err := handle.JSONValue()
	hlivetest.FatalOnErr(t, err)

	switch result {
	case "restored":
	case "websocket":
		t.Skip("this version of Chrome doesn't cache pages that have a WebSocket")
	default:
		t.Fatal("page was not restored from the back/forward cache:", result)
	}

	_, err = pwpage.WaitForFunction(connected, nil)
	if err != nil {
		t.Fatal("restored page did not reconnect:", err)
	}

	// New session, so the state starts again
	hlivetest.Diff(t, "0", hlivetest.TextContent(t, pwpage, "#content"))
	hlivetest.ClickAndWait(t, pwpage, "#btn")
	hlivetest.Diff(t, "1", hlivetest.TextContent(t, pwpage, "#content"))
}

// Playwright turns the back/forward cache off by default, and the Chromium it installs (143) doesn't cache pages that
// have a WebSocket, so this needs its own browser and an installed Chrome.
func newBackForwardCachePage(t *testing.T) playwright.Page {
	t.Helper()

	pw, err := playwright.Run(&playwright.RunOptions{SkipInstallBrowsers: true})
	hlivetest.FatalOnErr(t, err)

	t.Cleanup(func() {
		if err := pw.Stop(); err != nil {
			t.Error(err)
		}
	})

	browser, err := pw.Chromium.Launch(playwright.BrowserTypeLaunchOptions{
		Channel:           playwright.String("chrome"),
		IgnoreDefaultArgs: []string{"--disable-back-forward-cache"},
	})
	if err != nil {
		t.Skip("Chrome is needed for this test:", err)
	}

	t.Cleanup(func() {
		if err := browser.Close(); err != nil {
			t.Error(err)
		}
	})

	pwpage, err := browser.NewPage()
	hlivetest.FatalOnErr(t, err)

	pwpage.SetDefaultTimeout(5_000)

	return pwpage
}
