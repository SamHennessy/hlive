package systemtests_test

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivetest"
	"github.com/playwright-community/playwright-go"
)

// network is between the browser and the server, so that we can break it
type network struct {
	URL string

	mu     sync.Mutex
	server string
	conns  []net.Conn
	down   bool
	// Connections stay open but nothing gets through
	frozen atomic.Bool
}

func newNetwork(t *testing.T, handler http.Handler) *network {
	t.Helper()

	ln, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	hlivetest.FatalOnErr(t, err)
	t.Cleanup(func() { ln.Close() })

	n := &network{URL: "http://" + ln.Addr().String()}
	n.setHandler(t, handler)

	go func() {
		for {
			browser, err := ln.Accept()
			if err != nil {
				return
			}

			n.mu.Lock()
			address, down := n.server, n.down
			n.mu.Unlock()

			if down {
				browser.Close()

				continue
			}

			server, err := (&net.Dialer{}).DialContext(t.Context(), "tcp", address)
			if err != nil {
				browser.Close()

				continue
			}

			n.mu.Lock()
			n.conns = append(n.conns, browser, server)
			n.mu.Unlock()

			frozen := n.frozen.Load
			// Only those that were open at the time are frozen
			var stuck atomic.Bool

			pipe := func(to, from net.Conn) {
				defer to.Close()

				buf := make([]byte, 32*1024)

				for {
					size, err := from.Read(buf)
					if err != nil {
						return
					}

					if frozen() {
						stuck.Store(true)
					}

					if stuck.Load() {
						continue
					}

					if _, err := to.Write(buf[:size]); err != nil {
						return
					}
				}
			}

			go pipe(server, browser)
			go pipe(browser, server)
		}
	}()

	return n
}

// setHandler is like starting a new version of the server
func (n *network) setHandler(t *testing.T, handler http.Handler) {
	t.Helper()

	server := httptest.NewServer(handler)

	n.mu.Lock()
	n.server = server.Listener.Addr().String()
	n.mu.Unlock()
}

func (n *network) drop() {
	n.mu.Lock()
	defer n.mu.Unlock()

	for _, conn := range n.conns {
		conn.Close()
	}

	n.conns = nil
}

func (n *network) setDown(down bool) {
	n.mu.Lock()
	n.down = down
	n.mu.Unlock()

	if down {
		n.drop()
	}
}

func openPage(t *testing.T, url string) playwright.Page {
	t.Helper()

	if testing.Short() {
		t.Skip("skipping test in short mode.")
	}

	page := hlivetest.NewBrowserPage()
	t.Cleanup(func() { page.Close() })

	_, err := page.Goto(url)
	hlivetest.FatalOnErr(t, err)
	waitForJS(t, page, `hlive.ready`)

	return page
}

func waitForJS(t *testing.T, page playwright.Page, js string) {
	t.Helper()

	_, err := page.WaitForFunction("!!("+js+")", nil, playwright.PageWaitForFunctionOptions{Timeout: playwright.Float(8000)})
	if err != nil {
		t.Fatalf("waiting for %s: %v\n%v", js, err, eval(t, page, "document.body.outerHTML"))
	}
}

func hasText(selector, want string) string {
	return fmt.Sprintf(`(document.querySelector(%q) || {}).textContent === %q`, selector, want)
}

const covered = `document.getElementById("hlive-disconnected")`

func counterPage(started func(ctx context.Context, add func())) func() *l.Page {
	return func() *l.Page {
		count, typed := l.Box(0), l.Box("")
		add := func() { count.Lock(func(v int) int { return v + 1 }) }

		page := l.NewPage()
		page.DOM().Body().Add(
			l.T("div", l.Attrs{"id": "count"}, count),
			l.C("button", l.Attrs{"id": "add"}, "Add", l.On("click", func(context.Context, l.Event) { add() })),
			l.C("input", l.Attrs{"id": "in"}, l.On("input", func(_ context.Context, e l.Event) { typed.Set(e.Value) })),
			l.T("div", l.Attrs{"id": "typed"}, typed),
			l.C("button", l.Attrs{"id": "panic"}, l.On("click", func(context.Context, l.Event) { panic("test panic") })),
		)

		if started != nil {
			page.HookMountAdd(func(ctx context.Context, _ *l.Page) { started(ctx, add) })
		}

		return page
	}
}

func TestReconnect_Resumes(t *testing.T) {
	t.Parallel()

	var urls sync.Map

	server := l.NewPageServer(counterPage(nil))
	n := newNetwork(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		urls.Store(r.URL.String(), true)
		server.ServeHTTP(w, r)
	}))
	page := openPage(t, n.URL)

	hlivetest.Click(t, page, "#add")
	waitForJS(t, page, hasText("#count", "1"))
	eval(t, page, `window.sameLoad = true`)

	id, _ := eval(t, page, `hlive.sessID`).(string)

	for i := 2; i < 6; i++ {
		n.drop()
		hlivetest.Click(t, page, "#add")
		waitForJS(t, page, hasText("#count", strconv.Itoa(i)))
	}

	if eval(t, page, `window.sameLoad === true`) != true {
		t.Error("page was reloaded")
	}

	if eval(t, page, covered+` === null`) != true {
		t.Error("page is still covered")
	}

	if id == "" || eval(t, page, `hlive.sessID`) != id {
		t.Error("the session has changed")
	}

	// It's a secret, and URLs are often logged
	urls.Range(func(url, _ any) bool {
		if s, _ := url.(string); strings.Contains(s, id) {
			t.Error("the session ID is in the URL:", s)
		}

		return true
	})
}

// Nothing that's sent by either side while disconnected can be lost, or be done twice
func TestReconnect_NothingLost(t *testing.T) {
	t.Parallel()

	n := newNetwork(t, l.NewPageServer(counterPage(nil)))
	page := openPage(t, n.URL)

	stop := make(chan struct{})

	var wg sync.WaitGroup

	wg.Go(func() {
		for {
			select {
			case <-stop:
				return
			case <-time.After(70 * time.Millisecond):
				n.drop()
			}
		}
	})

	const clicks = 300

	eval(t, page, fmt.Sprintf(`async () => {
		for (let i = 0; i < %d; i++) {
			document.getElementById("add").click();
			await new Promise((r) => setTimeout(r, 5));
		}
	}`, clicks))
	close(stop)
	wg.Wait()

	waitForJS(t, page, hasText("#count", strconv.Itoa(clicks)))
	time.Sleep(200 * time.Millisecond)
	hlivetest.Diff(t, strconv.Itoa(clicks), hlivetest.TextContent(t, page, "#count"))
}

func TestReconnect_ServerChangesWhileDisconnected(t *testing.T) {
	t.Parallel()

	var add atomic.Value

	n := newNetwork(t, l.NewPageServer(counterPage(func(ctx context.Context, f func()) {
		add.Store(func() { l.Do(ctx, func(context.Context) { f() }) })
	})))
	page := openPage(t, n.URL)

	n.setDown(true)

	for range 50 {
		add.Load().(func())()
		time.Sleep(time.Millisecond)
	}

	waitForJS(t, page, covered+` && `+covered+`.dataset.state === "reconnecting"`)

	// Focus isn't lost, so the user can still type
	hlivetest.FatalOnErr(t, page.Locator("#in").Focus())
	hlivetest.FatalOnErr(t, page.Keyboard().Type("typed"))
	n.setDown(false)

	waitForJS(t, page, hasText("#count", "50"))
	waitForJS(t, page, hasText("#typed", "typed"))
	waitForJS(t, page, covered+` === null`)
}

// The server hasn't noticed that the old connection has gone
func TestReconnect_TakesOverFromOldConnection(t *testing.T) {
	t.Parallel()

	var add atomic.Value

	n := newNetwork(t, l.NewPageServer(counterPage(func(ctx context.Context, f func()) {
		add.Store(func() { l.Do(ctx, func(context.Context) { f() }) })
	})))
	page := openPage(t, n.URL)

	n.frozen.Store(true)

	for range 5 {
		add.Load().(func())()
		time.Sleep(5 * time.Millisecond)
	}

	hlivetest.Click(t, page, "#add")
	time.Sleep(50 * time.Millisecond)
	n.frozen.Store(false)
	hlivetest.Diff(t, "0", hlivetest.TextContent(t, page, "#count"))
	// What a browser does when the network changes
	eval(t, page, `() => { const old = hlive.conn; hlive.conn = null; old.onclose = null; hlive.conn = old;
		hlive.onclose({target: old, code: 1006, reason: "", wasClean: false}) }`)
	waitForJS(t, page, hasText("#count", "6"))
}

func TestReconnect_ReloadsWhenServerIsRestarted(t *testing.T) {
	t.Parallel()

	n := newNetwork(t, l.NewPageServer(counterPage(nil)))
	page := openPage(t, n.URL)

	hlivetest.Click(t, page, "#add")
	waitForJS(t, page, hasText("#count", "1"))
	hlivetest.FatalOnErr(t, page.Locator("#in").Fill("typed"))
	waitForJS(t, page, hasText("#typed", "typed"))

	n.setDown(true)
	n.setHandler(t, l.NewPageServer(counterPage(nil)))
	waitForJS(t, page, covered)
	n.setDown(false)

	waitForJS(t, page, hasText("#count", "0")+` && hlive.received > 1`)
	// It's put back, and sent to the new session
	waitForJS(t, page, hasText("#typed", "typed"))
	hlivetest.Click(t, page, "#add")
	waitForJS(t, page, hasText("#count", "1"))
}

func TestReconnect_ReloadKeepsFields(t *testing.T) {
	t.Parallel()

	newServer := func() http.Handler {
		return l.NewPageServer(func() *l.Page {
			page := l.NewPage()

			option := func(value string) *l.Tag { return l.T("option", l.Attrs{"value": value}, value) }
			field := func(name string, attrs l.Attrs, kids ...any) *l.Component {
				return l.C(name, attrs, l.On("change", func(context.Context, l.Event) {}), kids)
			}

			page.DOM().Body().Add(
				field("input", l.Attrs{"name": "row", "value": "first"}), field("input", l.Attrs{"name": "row"}),
				field("textarea", l.Attrs{"id": "area"}),
				field("input", l.Attrs{"type": "checkbox", "id": "check"}),
				field("input", l.Attrs{"type": "radio", "name": "r", "value": "1", "checked": ""}),
				field("input", l.Attrs{"type": "radio", "name": "r", "value": "2"}),
				field("select", l.Attrs{"id": "one"}, option("a"), option("b")),
				field("select", l.Attrs{"id": "many", "multiple": ""}, option("a"), option("b"), option("c")),
				field("input", l.Attrs{"type": "password", "id": "password"}),
				field("input", l.Attrs{"autocomplete": "cc-number", "id": "card"}),
			)

			return page
		})
	}

	n := newNetwork(t, newServer())
	page := openPage(t, n.URL)

	const values = `[...document.querySelectorAll("input, textarea, select")].map((el) =>
		el.options ? [...el.selectedOptions].map((o) => o.value).join("+") : ["checkbox", "radio"].includes(el.type) ? el.checked : el.value).join("|")`

	eval(t, page, `() => {
		const all = document.querySelectorAll("input, textarea, select");
		all[1].value = "second"; all[2].value = "line 1"; all[3].checked = true; all[5].checked = true;
		all[6].value = "b"; all[7].options[0].selected = all[7].options[2].selected = true;
		all[8].value = "secret"; all[9].value = "4242";
	}`)
	hlivetest.DiffFatal(t, "first|second|line 1|true|false|true|b|a+c|secret|4242", eval(t, page, values))

	n.setHandler(t, newServer())
	eval(t, page, `window.old = true`)
	n.drop()
	waitForJS(t, page, `!window.old && hlive.received > 1`)
	hlivetest.Diff(t, "first|second|line 1|true|false|true|b|a+c||", eval(t, page, values))
	hlivetest.Diff(t, nil, eval(t, page, `sessionStorage.getItem("hlive-fields")`))
}

func TestReconnect_PanicDoesNotReload(t *testing.T) {
	t.Parallel()

	n := newNetwork(t, l.NewPageServer(counterPage(nil)))
	page := openPage(t, n.URL)

	hlivetest.Click(t, page, "#panic")
	waitForJS(t, page, covered+` && `+covered+`.dataset.state === "failed"`)
	time.Sleep(700 * time.Millisecond)
	waitForJS(t, page, covered+`.dataset.state === "failed"`)

	hlivetest.Click(t, page, "#hlive-disconnected button")
	waitForJS(t, page, covered+` === null && hlive.received > 1`)
}

func TestReconnect_DoesNotReloadForever(t *testing.T) {
	t.Parallel()

	var loads atomic.Int64

	server := l.NewPageServer(func() *l.Page { return l.NewPage() })
	n := newNetwork(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("hlive") == "" {
			loads.Add(1)
		}

		server.ServeHTTP(w, r)
	}))
	page := openPage(t, n.URL)

	// Every session is lost
	eval(t, page, `hlive.sessID = "wrong"`)
	n.drop()
	waitForJS(t, page, `hlive.sessID !== "wrong" && hlive.received > 1`)
	eval(t, page, `hlive.sessID = "wrong"`)
	n.drop()
	waitForJS(t, page, covered+` && `+covered+`.dataset.state === "failed"`)

	if got := loads.Load(); got != 2 {
		t.Errorf("want 2 loads, got %d", got)
	}
}

func TestPageHash_ReplacesOldPage(t *testing.T) {
	t.Parallel()

	var renders atomic.Int64

	n := newNetwork(t, l.NewPageServer(func() *l.Page {
		page := counterPage(nil)()

		if renders.Add(1) > 1 {
			// Moves everything else
			page.DOM().HTML().Add(l.Attrs{"lang": "fr"})
			page.DOM().Head().Add(l.T("style", "h1 { color: rgb(1, 2, 3) }"))

			box := l.T("section", l.T("h1", "New"))
			page.DOM().Body().Add(box)
		} else {
			page.DOM().HTML().Add(l.Attrs{"data-old": "1"})
			page.DOM().Body().Add(l.T("p", l.Attrs{"id": "old"}, "Old"), l.T("p", "Old"))
		}

		return page
	}))
	page := openPage(t, n.URL)

	hlivetest.Click(t, page, "#add")
	waitForJS(t, page, hasText("#count", "1"))
	hlivetest.Diff(t, "fr|false|1|rgb(1, 2, 3)", eval(t, page, `[document.documentElement.lang,
		document.documentElement.hasAttribute("data-old") || !!document.getElementById("old"),
		document.querySelectorAll("section").length, getComputedStyle(document.querySelector("h1")).color].join("|")`))

	if got := renders.Load(); got != 2 {
		t.Errorf("want 2 renders, got %d", got)
	}
}

func TestPageHash_ReloadsWhenScriptsChange(t *testing.T) {
	t.Parallel()

	var renders atomic.Int64

	n := newNetwork(t, l.NewPageServer(func() *l.Page {
		version := min(renders.Add(1), 2)
		page := counterPage(nil)()
		page.DOM().Head().Add(l.T("script", l.HTML(fmt.Sprintf("window.version = %d", version))))

		return page
	}))
	page := openPage(t, n.URL)

	waitForJS(t, page, `window.version === 2 && hlive.received > 1`)
	hlivetest.Click(t, page, "#add")
	waitForJS(t, page, hasText("#count", "1"))
}

func TestPageHash_SamePageIsNotReplaced(t *testing.T) {
	t.Parallel()

	n := newNetwork(t, l.NewPageServer(func() *l.Page {
		page := counterPage(nil)()
		// These are in a random order
		page.DOM().Body().Add(l.T("p", l.Style{"a": "1", "b": "2", "c": "3", "d": "4", "e": "5"},
			l.ClassBool{"a": true, "b": true, "c": true, "d": true}, l.Attrs{"x": "1", "y": "2", "z": "3"}))

		return page
	}))

	for range 5 {
		page := openPage(t, n.URL)
		// The ID of the session, and that it's ready
		if got := fmt.Sprint(eval(t, page, `hlive.received`)); strings.TrimSpace(got) != "2" {
			t.Errorf("want 2 messages, got %s", got)
		}
	}
}

type mapCache struct{ values sync.Map }

func (c *mapCache) Get(key any) (any, bool) { return c.values.Load(key) }
func (c *mapCache) Set(key any, value any)  { c.values.Store(key, value) }

// We still have the old page in the cache, so it's updated instead of being replaced
func TestPageHash_CachedOldPageIsUpdated(t *testing.T) {
	t.Parallel()

	var renders atomic.Int64

	cache := &mapCache{}
	n := newNetwork(t, l.NewPageServer(func() *l.Page {
		page := l.NewPage(l.PageOptionCache(cache))
		count := l.Box(0)

		if renders.Add(1) > 1 {
			page.DOM().Body().Add(l.T("h1", "New"))
		}

		page.DOM().Body().Add(l.T("p", l.Attrs{"id": "count"}, count),
			l.C("button", l.Attrs{"id": "add"}, l.On("click", func(context.Context, l.Event) {
				count.Lock(func(v int) int { return v + 1 })
			})))

		return page
	}))
	page := openPage(t, n.URL)

	hlivetest.Click(t, page, "#add")
	waitForJS(t, page, hasText("#count", "1")+` && `+hasText("h1", "New"))
}

func TestReconnect_ReloadButtonWhenItTakesTooLong(t *testing.T) {
	t.Parallel()

	n := newNetwork(t, l.NewPageServer(counterPage(nil)))
	page := openPage(t, n.URL)

	eval(t, page, `hlive.reconnectDelays = [100]`)
	n.setDown(true)
	waitForJS(t, page, covered+` && `+covered+`.dataset.state === "reconnecting"`)
	waitForJS(t, page, covered+`.querySelector("button")`)
	n.setDown(false)
	waitForJS(t, page, covered+` === null`)
}
