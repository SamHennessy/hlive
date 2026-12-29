package admin //nolint:testpackage // the tests move the clock

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/SamHennessy/hlive/hliveobserver"
)

const testPassword = "a-test-password"

func request(h http.Handler, method, path string, change func(r *http.Request)) *httptest.ResponseRecorder {
	r := httptest.NewRequestWithContext(context.Background(), method, path, nil)
	if change != nil {
		change(r)
	}

	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)

	return w
}

func logIn(h http.Handler, password string, change func(r *http.Request)) *httptest.ResponseRecorder {
	r := httptest.NewRequestWithContext(context.Background(), http.MethodPost, loginPath, strings.NewReader(url.Values{"password": {password}}.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	if change != nil {
		change(r)
	}

	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)

	return w
}

func with(c *http.Cookie) func(*http.Request) {
	return func(r *http.Request) { r.AddCookie(c) }
}

func setup(t *testing.T) (*auth, http.Handler) {
	t.Helper()

	// Few iterations, so that the tests are quick
	h, err := hash(testPassword, 10)
	if err != nil {
		t.Fatal(err)
	}

	a, err := newAuth(h)
	if err != nil {
		t.Fatal(err)
	}

	return a, a.protect(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("secret"))
	}))
}

func TestHash(t *testing.T) {
	t.Parallel()

	if _, err := Hash("short"); err == nil {
		t.Error("a short password was accepted")
	}

	first, err := Hash(testPassword)
	if err != nil {
		t.Fatal(err)
	}

	second, err := Hash(testPassword)
	if err != nil {
		t.Fatal(err)
	}

	if first == second || strings.Contains(first, testPassword) {
		t.Error("the hash needs a salt, and mustn't have the password:", first)
	}

	// As it's read from a file
	parsed, err := parseHash(first + "\n")
	if err != nil {
		t.Fatal(err)
	}

	if !parsed.matches(testPassword) || parsed.matches(testPassword+"x") {
		t.Error("wrong match")
	}
}

func TestBadHash(t *testing.T) {
	t.Parallel()

	for _, bad := range []string{"", testPassword, "pbkdf2-sha256$0$AAAA$AAAA", "pbkdf2-sha256$10$$"} {
		if _, err := Handler(context.Background(), bad, hliveobserver.Config{}); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
}

func TestNotLoggedIn(t *testing.T) {
	t.Parallel()

	_, h := setup(t)

	for _, path := range []string{Path, Path + "logs"} {
		w := request(h, http.MethodGet, path, nil)
		if w.Code != http.StatusSeeOther || w.Header().Get("Location") != loginPath {
			t.Errorf("%s: %d %s", path, w.Code, w.Header().Get("Location"))
		}
	}

	w := request(h, http.MethodGet, Path+"?hlive=1", func(r *http.Request) { r.Header.Set("Upgrade", "websocket") })
	if w.Code != http.StatusUnauthorized {
		t.Error("WebSocket:", w.Code)
	}

	if w := request(h, http.MethodPost, Path, nil); w.Code != http.StatusUnauthorized {
		t.Error("POST:", w.Code)
	}

	forged := &http.Cookie{Name: cookieName, Value: "99999999999.forged"} //nolint:gosec // a request's cookie
	if w := request(h, http.MethodGet, Path, with(forged)); strings.Contains(w.Body.String(), "secret") {
		t.Error("a forged cookie was accepted")
	}
}

func TestLogIn(t *testing.T) {
	t.Parallel()

	a, h := setup(t)

	if w := logIn(h, "wrong", nil); w.Code != http.StatusUnauthorized || len(w.Result().Cookies()) != 0 {
		t.Fatal("wrong password:", w.Code)
	}

	w := logIn(h, testPassword, nil)
	if w.Code != http.StatusSeeOther || len(w.Result().Cookies()) != 1 {
		t.Fatal("right password:", w.Code)
	}

	c := w.Result().Cookies()[0]
	if !c.Secure || !c.HttpOnly || c.SameSite != http.SameSiteStrictMode || c.Path != Path {
		t.Errorf("cookie: %+v", c)
	}

	if w := request(h, http.MethodGet, Path, with(c)); w.Body.String() != "secret" {
		t.Error("logged in:", w.Code)
	}

	a.now = func() time.Time { return time.Now().Add(sessionAge + time.Minute) }

	if w := request(h, http.MethodGet, Path, with(c)); w.Code != http.StatusSeeOther {
		t.Error("expired:", w.Code)
	}
}

func TestTooManyTries(t *testing.T) {
	t.Parallel()

	a, h := setup(t)
	from := func(address string) func(*http.Request) {
		return func(r *http.Request) {
			r.RemoteAddr = "127.0.0.1:1000"
			r.Header.Set("X-Forwarded-For", address)
		}
	}

	for range maxFailures {
		logIn(h, "wrong", from("192.0.2.1"))
	}

	if w := logIn(h, testPassword, from("192.0.2.1")); w.Code != http.StatusTooManyRequests {
		t.Error("after too many:", w.Code)
	}

	// What the client wrote doesn't count, only what the proxy added
	if w := logIn(h, testPassword, from("198.51.100.7, 192.0.2.1")); w.Code != http.StatusTooManyRequests {
		t.Error("made up address:", w.Code)
	}

	if w := logIn(h, testPassword, from("192.0.2.2")); w.Code != http.StatusSeeOther {
		t.Error("someone else:", w.Code)
	}

	a.now = func() time.Time { return time.Now().Add(failureWindow + time.Minute) }

	if w := logIn(h, testPassword, from("192.0.2.1")); w.Code != http.StatusSeeOther {
		t.Error("later:", w.Code)
	}
}

func TestLogInFromAnotherSite(t *testing.T) {
	t.Parallel()

	_, h := setup(t)

	w := logIn(h, testPassword, func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") })
	if w.Code != http.StatusForbidden {
		t.Error(w.Code)
	}
}
