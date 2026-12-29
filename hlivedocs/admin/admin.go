// Package admin puts the observer on the site, behind a password.
package admin

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"html/template"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/SamHennessy/hlive/hliveobserver"
)

// Path is where the observer is.
const Path = "/debug/hlive/"

const (
	loginPath  = Path + "login"
	logoutPath = Path + "logout"
	cookieName = "hlive_admin"
	sessionAge = 12 * time.Hour
	// How many wrong passwords one address can give in a window
	maxFailures   = 5
	failureWindow = 15 * time.Minute
	maxAddresses  = 10_000
	maxFormSize   = 4096
)

//go:embed login.html
var loginHTML string

var loginPage = template.Must(template.New("login").Parse(loginHTML))

type auth struct {
	password passwordHash
	// Checking a password is slow on purpose, so only one is checked at a time
	checking chan struct{}
	// The key is new each time the server starts, which logs everyone out
	key []byte
	now func() time.Time

	mu       sync.Mutex
	failures map[string]failure
}

type failure struct {
	count int
	since time.Time
}

// Handler is the observer, behind the password that hash was made from, see Hash. Mount it at Path.
func Handler(ctx context.Context, hash string, config hliveobserver.Config) (http.Handler, error) {
	config.Links = append(config.Links, hliveobserver.Link{Label: "Log out", URL: logoutPath})

	a, err := newAuth(hash)
	if err != nil {
		return nil, err
	}

	return a.protect(hliveobserver.New(ctx, config)), nil
}

func newAuth(hash string) (*auth, error) {
	password, err := parseHash(hash)
	if err != nil {
		return nil, err
	}

	a := &auth{
		password: password,
		checking: make(chan struct{}, 1),
		key:      make([]byte, sha256.Size),
		now:      time.Now,
		failures: map[string]failure{},
	}
	// It never returns an error
	_, _ = rand.Read(a.key)

	return a, nil
}

func (a *auth) protect(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "frame-ancestors 'none'")

		switch {
		case r.URL.Path == loginPath:
			a.login(w, r)
		case r.URL.Path == logoutPath:
			http.SetCookie(w, cookie(r, "", -1))
			http.Redirect(w, r, loginPath, http.StatusSeeOther)
		case a.loggedIn(r):
			next.ServeHTTP(w, r)
		case r.Method == http.MethodGet && r.Header.Get("Upgrade") == "":
			http.Redirect(w, r, loginPath, http.StatusSeeOther)
		default:
			http.Error(w, "Log in first", http.StatusUnauthorized)
		}
	})
}

func (a *auth) login(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		show(w, http.StatusOK, "")
	case http.MethodPost:
		if err := http.NewCrossOriginProtection().Check(r); err != nil {
			http.Error(w, "Log in from this site", http.StatusForbidden)

			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, maxFormSize)
		address := clientAddress(r)

		if !a.allowed(address) {
			show(w, http.StatusTooManyRequests, "Too many wrong passwords. Try again later.")

			return
		}

		given := r.PostFormValue("password")

		select {
		case a.checking <- struct{}{}:
		case <-r.Context().Done():
			return
		}

		right := a.password.matches(given)
		<-a.checking

		if !right {
			slog.Warn("observer: wrong password", "address", address)
			show(w, http.StatusUnauthorized, "That's not the password.")

			return
		}

		a.forget(address)
		slog.Info("observer: logged in", "address", address)

		expires := strconv.FormatInt(a.now().Add(sessionAge).Unix(), 10)
		http.SetCookie(w, cookie(r, expires+"."+a.sign(expires), int(sessionAge.Seconds())))
		http.Redirect(w, r, Path, http.StatusSeeOther)
	default:
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func show(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)

	if err := loginPage.Execute(w, message); err != nil {
		slog.Error("observer: login page", "error", err)
	}
}

// allowed counts a try, and says if it can go ahead. Counting before checking the password means that many tries at once
// can't get past the limit.
func (a *auth) allowed(address string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()

	now := a.now()

	f, known := a.failures[address]
	if !known && len(a.failures) >= maxAddresses {
		for other, o := range a.failures {
			if now.Sub(o.since) >= failureWindow {
				delete(a.failures, other)
			}
		}

		if len(a.failures) >= maxAddresses {
			return false
		}
	}

	if !known || now.Sub(f.since) >= failureWindow {
		f = failure{since: now}
	}

	f.count++
	a.failures[address] = f

	return f.count <= maxFailures
}

func (a *auth) forget(address string) {
	a.mu.Lock()
	defer a.mu.Unlock()

	delete(a.failures, address)
}

// clientAddress is who's asking. The proxy in front of us is on the same machine, and it puts the address at the end of
// X-Forwarded-For. Anyone else could write what they like there, so it's only read for the proxy.
func clientAddress(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}

	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		forwarded := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
		if last := strings.TrimSpace(forwarded[len(forwarded)-1]); last != "" {
			return last
		}
	}

	return host
}

func (a *auth) sign(value string) string {
	mac := hmac.New(sha256.New, a.key)
	mac.Write([]byte(value))

	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func (a *auth) loggedIn(r *http.Request) bool {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return false
	}

	expires, signature, found := strings.Cut(c.Value, ".")
	if !found || !hmac.Equal([]byte(signature), []byte(a.sign(expires))) {
		return false
	}

	unix, err := strconv.ParseInt(expires, 10, 64)

	return err == nil && a.now().Unix() < unix
}

func cookie(r *http.Request, value string, maxAge int) *http.Cookie {
	host, _, err := net.SplitHostPort(r.Host)
	if err != nil {
		host = r.Host
	}

	return &http.Cookie{ //nolint:gosec // Secure is off only for localhost
		Name: cookieName, Value: value, Path: Path, MaxAge: maxAge, HttpOnly: true, SameSite: http.SameSiteStrictMode,
		// Only sent over HTTPS, unless it's someone's own computer
		Secure: host != "localhost" && host != "127.0.0.1",
	}
}
