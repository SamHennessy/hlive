package page

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGuideComputer(t *testing.T) {
	handler := Guide(Tutorial)

	get := func(userAgent, sessionID string) string {
		r := httptest.NewRequest(http.MethodGet, "/tutorial", nil)
		r.Header.Set("User-Agent", userAgent)

		if sessionID != "" {
			r.AddCookie(&http.Cookie{Name: computerCookie, Value: sessionID})
		}

		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)

		return w.Body.String()
	}

	computers.set("chose-linux", computerLinux)
	computers.set("chose-all", computerAll)

	for _, test := range []struct{ name, userAgent, sessionID, want string }{
		{"mac", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)", "", computerMac},
		{"windows", "Mozilla/5.0 (Windows NT 10.0; Win64; x64)", "", computerWindows},
		{"linux", "Mozilla/5.0 (X11; Linux x86_64)", "", computerLinux},
		{"android phone", "Mozilla/5.0 (Linux; Android 16)", "", computerMac},
		{"choice wins", "Mozilla/5.0 (Windows NT 10.0)", "chose-linux", computerLinux},
		{"show all", "Mozilla/5.0 (Windows NT 10.0)", "chose-all", computerAll},
	} {
		if body := get(test.userAgent, test.sessionID); !strings.Contains(body, `data-computer="`+test.want+`"`) {
			t.Errorf("%s: the page isn't for %s", test.name, test.want)
		}
	}
}
