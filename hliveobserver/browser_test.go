package hliveobserver_test

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hliveobserver"
	"github.com/SamHennessy/hlive/hlivetest"
	"github.com/playwright-community/playwright-go"
)

// HLive's loggers are global, so every test logs to this one
var devLogs = hliveobserver.NewLogBuffer(1000)

func TestMain(m *testing.M) {
	l.LoggerDev = slog.New(devLogs.Wrap(slog.DiscardHandler))
	l.Logger = slog.New(slog.DiscardHandler)

	m.Run()
}

type dashboard struct {
	app     *l.PageServer
	server  *httptest.Server
	logs    *hliveobserver.LogBuffer
	traffic *hliveobserver.Traffic
}

func newDashboard(t *testing.T, actions bool) *dashboard {
	t.Helper()

	d := &dashboard{logs: hliveobserver.NewLogBuffer(100), traffic: hliveobserver.NewTraffic(100)}

	d.app = l.NewPageServer(func() *l.Page {
		count := l.NewLockBox(0)
		page := l.NewPage()
		page.DOM().Body().Add(
			l.C("button", l.Attrs{"id": "add"}, "Add", l.On("click", func(context.Context, l.Event) {
				count.Lock(func(v int) int { return v + 1 })
			})),
			l.T("span", l.Attrs{"id": "count"}, count),
		)

		return page
	})

	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	mux := http.NewServeMux()
	mux.Handle("/", d.app)
	mux.Handle("/debug/hlive/", hliveobserver.New(ctx, hliveobserver.Config{
		Sessions:       []hliveobserver.Sessions{{Name: "app", Store: d.app.Sessions}},
		Logs:           d.logs,
		Traffic:        d.traffic,
		Actions:        actions,
		SampleInterval: 250 * time.Millisecond,
		Links:          []hliveobserver.Link{{Label: "Back to the app", URL: "/"}},
	}))

	d.server = httptest.NewServer(d.traffic.Middleware(mux))
	t.Cleanup(d.server.Close)

	return d
}

// open loads a path in a new browser tab, and waits for it to be connected.
func (d *dashboard) open(t *testing.T, path string) playwright.Page {
	t.Helper()

	if testing.Short() {
		t.Skip("skipping test in short mode.")
	}

	page := hlivetest.NewBrowserPage()
	t.Cleanup(func() { page.Close() })

	_, err := page.Goto(d.server.URL + path)
	hlivetest.FatalOnErr(t, err)

	_, err = page.WaitForFunction(`typeof hlive !== "undefined" && hlive.ready`, nil)
	hlivetest.FatalOnErr(t, err)

	return page
}

// see waits for the text to be in the element.
func see(t *testing.T, page playwright.Page, selector, text string) {
	t.Helper()

	if err := page.Locator(selector, playwright.PageLocatorOptions{HasText: text}).First().WaitFor(); err != nil {
		content, _ := page.Locator("body").InnerText()
		t.Fatalf("no %q in %s: %v\n%s", text, selector, err, content)
	}
}

func count(t *testing.T, page playwright.Page, selector string) int {
	t.Helper()

	n, err := page.Locator(selector).Count()
	hlivetest.FatalOnErr(t, err)

	return n
}

func TestBrowser_Tabs(t *testing.T) {
	t.Parallel()

	d := newDashboard(t, true)
	d.open(t, "/")
	for path, want := range map[string]string{
		"":           "Heap allocated",
		"sessions":   "Showing 1 of 1 sessions",
		"goroutines": "goroutines in",
		"logs":       "95th percentile",
		"system":     "Dependencies",
	} {
		page := d.open(t, "/debug/hlive/"+path)

		see(t, page, "main", want)
		see(t, page, "header", "Updated ")

		if got := count(t, page, "nav a.on"); got != 1 {
			t.Errorf("%s: %d tabs are selected", path, got)
		}
	}

	// The first render must be the same each time
	if got := devLogs.Entries(slog.LevelDebug, "page has changed", 0); len(got) != 0 {
		t.Error("the whole page was sent again:", len(got))
	}
}

func TestBrowser_Overview(t *testing.T) {
	t.Parallel()

	d := newDashboard(t, true)
	d.open(t, "/")
	page := d.open(t, "/debug/hlive/")

	see(t, page, "main", "1 of 1000")

	// There are lines on the charts, once there's been more than one sample
	_, err := page.WaitForFunction(
		`[...document.querySelectorAll(".spark polyline")].every(p => p.getAttribute("points").includes(" "))`, nil)
	hlivetest.FatalOnErr(t, err)

	box, err := page.Locator(".spark").First().BoundingBox()
	hlivetest.FatalOnErr(t, err)
	hlivetest.FatalOnErr(t, page.Mouse().Move(box.X+box.Width-1, box.Y+box.Height/2))
	see(t, page, "#tooltip", "B")

	hlivetest.Click(t, page, "text=Run garbage collection")
	see(t, page, ".notice", "Garbage collected.")
}

func TestBrowser_EndSession(t *testing.T) {
	t.Parallel()

	d := newDashboard(t, true)
	app := d.open(t, "/")

	hlivetest.Click(t, app, "#add")
	see(t, app, "#count", "1")

	page := d.open(t, "/debug/hlive/sessions")
	_, err := page.Locator("#interval").SelectOption(playwright.SelectOptionValues{Values: &[]string{"1s"}})
	hlivetest.FatalOnErr(t, err)

	see(t, page, "tbody tr", "connected")

	// The button must still work after the table has been refreshed
	time.Sleep(2500 * time.Millisecond)

	hlivetest.Click(t, page, "button.danger")
	see(t, page, ".notice", "Click again to end session")

	time.Sleep(1500 * time.Millisecond)

	hlivetest.Click(t, page, "text=Confirm end")
	see(t, page, ".notice", "Ended session")
	see(t, page, "main", "Showing 1 of 1 sessions")

	// Its browser loads the page again, with a new session
	see(t, app, "#count", "0")

	if got := d.app.Sessions.Snapshot(); got.Ended != 1 || got.Started != 2 {
		t.Errorf("unexpected: %+v", got)
	}
}

func TestBrowser_ReadOnly(t *testing.T) {
	t.Parallel()

	d := newDashboard(t, false)
	d.open(t, "/")

	page := d.open(t, "/debug/hlive/sessions")
	see(t, page, "tbody tr", "connected")

	if got := count(t, page, "button.danger"); got != 0 {
		t.Error("there are end buttons:", got)
	}

	page = d.open(t, "/debug/hlive/")
	see(t, page, "header", "Updated ")

	if got := count(t, page, "text=Run garbage collection"); got != 0 {
		t.Error("there's a button to collect garbage")
	}

	page = d.open(t, "/debug/hlive/logs")
	see(t, page, "header", "Updated ")

	if got := count(t, page, "text=Clear"); got != 0 {
		t.Error("there are clear buttons:", got)
	}
}

func TestBrowser_SearchSortAndPause(t *testing.T) {
	t.Parallel()

	d := newDashboard(t, false)
	d.open(t, "/")
	d.open(t, "/")

	page := d.open(t, "/debug/hlive/sessions")
	see(t, page, "main", "Showing 2 of 2 sessions")

	number := func() string {
		text, err := page.Locator("tbody tr td").First().InnerText()
		hlivetest.FatalOnErr(t, err)

		return text
	}

	first := number()
	hlivetest.Click(t, page, "th >> text=Session")
	see(t, page, "th", "Session ▼")

	if number() == first {
		t.Error("the order didn't change")
	}

	hlivetest.FatalOnErr(t, page.Locator(".search").Fill("no such session"))
	see(t, page, "main", "Showing 0 of 2 sessions")
	hlivetest.FatalOnErr(t, page.Locator(".search").Fill(""))
	see(t, page, "main", "Showing 2 of 2 sessions")

	// The keyboard pauses, when not typing
	hlivetest.FatalOnErr(t, page.Locator("h1").Click())
	hlivetest.FatalOnErr(t, page.Keyboard().Press("p"))
	see(t, page, "#pause", "Resume")

	updated := func() string {
		text, err := page.Locator("header .muted").InnerText()
		hlivetest.FatalOnErr(t, err)

		return text
	}

	before := updated()

	time.Sleep(3 * time.Second)

	if after := updated(); after != before {
		t.Error("refreshed while paused:", before, after)
	}

	hlivetest.FatalOnErr(t, page.Keyboard().Press("p"))
	see(t, page, "#pause", "Pause")

	hlivetest.FatalOnErr(t, page.Keyboard().Press("5"))
	see(t, page, "main", "Dependencies")
}

func TestBrowser_Goroutines(t *testing.T) {
	t.Parallel()

	d := newDashboard(t, false)
	page := d.open(t, "/debug/hlive/goroutines")

	see(t, page, "tbody tr", "Stack")
	hlivetest.Click(t, page, "tbody button")
	see(t, page, ".drawer pre", ".go:")

	hlivetest.FatalOnErr(t, page.Keyboard().Press("Escape"))
	hlivetest.FatalOnErr(t, page.Locator(".drawer").WaitFor(playwright.LocatorWaitForOptions{
		State: playwright.WaitForSelectorStateHidden,
	}))

	_, err := page.Locator("select[aria-label=Category]").
		SelectOption(playwright.SelectOptionValues{Values: &[]string{"hlive"}})
	hlivetest.FatalOnErr(t, err)
	_, err = page.WaitForFunction(`(() => {
		const rows = [...document.querySelectorAll("tbody tr")];
		return rows.length > 0 && rows.every(row => row.cells[3].textContent === "hlive");
	})()`, nil)
	hlivetest.FatalOnErr(t, err)
}

func TestBrowser_Logs(t *testing.T) {
	t.Parallel()

	d := newDashboard(t, true)
	logger := slog.New(d.logs.Wrap(nil))
	logger.Info("an ordinary thing", "user", "ann")
	logger.Error("<b>a bad thing</b>")

	d.open(t, "/")
	page := d.open(t, "/debug/hlive/logs")

	see(t, page, "tbody tr", "an ordinary thing")
	see(t, page, "tbody tr.error", "<b>a bad thing</b>")
	see(t, page, "tbody tr", "user=ann")
	see(t, page, "tbody tr", "GET")

	_, err := page.Locator("select[aria-label=Level]").
		SelectOption(playwright.SelectOptionValues{Values: &[]string{"ERROR"}})
	hlivetest.FatalOnErr(t, err)
	see(t, page, "main", "Showing 1 of 2 records")

	hlivetest.Click(t, page, "text=Clear logs")
	// Clearing is logged, but below the level that's being shown
	see(t, page, "main", "Showing 0 of")

	hlivetest.Click(t, page, "text=Clear traffic")
	see(t, page, "main", "0 requests")
}

func TestObserver_NotFound(t *testing.T) {
	t.Parallel()

	handler := hliveobserver.New(t.Context(), hliveobserver.Config{})

	for path, want := range map[string]int{
		"/debug/hlive/":         http.StatusOK,
		"/debug/hlive/sessions": http.StatusOK,
		"/debug/hlive/nope":     http.StatusNotFound,
	} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))

		if w.Code != want {
			t.Errorf("%s: want %d, got %d", path, want, w.Code)
		}
	}
}

// The HTML that's sent first has no live data, so it's the same each time.
func TestObserver_SameHTML(t *testing.T) {
	t.Parallel()

	handler := hliveobserver.New(t.Context(), hliveobserver.Config{Actions: true, IncludeSelf: true})
	// The number that's different for each page
	number := regexp.MustCompile(`data-hlive-hash="[^"]*"`)

	for _, path := range []string{"/", "/sessions", "/goroutines", "/logs", "/system"} {
		get := func() string {
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))

			return number.ReplaceAllString(w.Body.String(), "")
		}

		first := get()

		time.Sleep(10 * time.Millisecond)

		if second := get(); first != second || !strings.Contains(first, "<main") {
			t.Error("not the same, or no content:", path)
		}
	}
}
