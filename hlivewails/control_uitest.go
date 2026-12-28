//go:build uitest && (ios || android)

package hlivewails

import (
	"cmp"
	"context"
	"crypto/rand"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"runtime"
	"sync"
	"time"

	"github.com/SamHennessy/hlive"
	"github.com/wailsapp/wails/v3/pkg/application"
)

const (
	// controlAddr is where an app that's built with the uitest tag listens for mobiletest. HLIVEWAILS_CONTROL changes it.
	controlAddr = "127.0.0.1:8717"

	eventResult = "hlivewails:result"

	evalTimeout = 10 * time.Second
	maxScript   = 1 << 20
)

// startControl lets mobiletest run JavaScript in the page. It's a way for any program on the same machine to control the
// app, so it's never in an app that's built without the uitest tag.
func startControl(app *application.App) {
	c := &control{app: app, waiting: make(map[string]chan json.RawMessage)}

	app.Event.On(eventResult, c.result)

	go func() {
		server := &http.Server{
			Addr: cmp.Or(os.Getenv("HLIVEWAILS_CONTROL"), controlAddr), Handler: http.HandlerFunc(c.eval), ReadHeaderTimeout: evalTimeout,
		}

		hlive.Logger.Error("hlivewails: control", "error", server.ListenAndServe())
	}()
}

type control struct {
	app *application.App

	mu sync.Mutex
	// Scripts that haven't answered, by ID
	waiting map[string]chan json.RawMessage
}

// eval runs the request's body as an async function. The answer is {"value": …} or {"error": "…"}.
func (c *control) eval(w http.ResponseWriter, r *http.Request) {
	// A web page can't set this header on a request to us without asking first, and we don't answer that
	if r.Method != http.MethodPost || r.Header.Get("X-Mobiletest") == "" {
		w.WriteHeader(http.StatusForbidden)

		return
	}

	script, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxScript))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)

		return
	}

	windows := c.app.Window.GetAll()
	if len(windows) == 0 {
		http.Error(w, "there's no window yet", http.StatusServiceUnavailable)

		return
	}

	id := rand.Text()
	answer := make(chan json.RawMessage, 1)

	c.mu.Lock()
	c.waiting[id] = answer
	c.mu.Unlock()

	defer func() {
		c.mu.Lock()
		delete(c.waiting, id)
		c.mu.Unlock()
	}()

	// As a string of ASCII, which every way to a web view can take. The promise is made by the script, so an error in
	// how it's written is an answer too.
	quoted, _ := json.Marshal(script)
	windows[0].ExecJS(`(async () => {
		const answer = {id: "` + id + `"};
		try {
			const bytes = Uint8Array.from(atob(` + string(quoted) + `), (c) => c.charCodeAt(0));
			const run = new (async () => {}).constructor(new TextDecoder().decode(bytes));
			answer.value = (await run()) ?? null;
		} catch (e) {
			answer.error = String(e);
		}
		(await import(new URL("` + runtimePath(runtime.GOOS) + `", location.href))).Events.Emit("` + eventResult + `", answer);
	})()`)

	ctx, cancel := context.WithTimeout(r.Context(), evalTimeout)
	defer cancel()

	select {
	case result := <-answer:
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(result)
	case <-ctx.Done():
		http.Error(w, "the page didn't answer", http.StatusGatewayTimeout)
	}
}

func (c *control) result(event *application.CustomEvent) {
	data, err := json.Marshal(event.Data)
	if err != nil {
		return
	}

	var answer struct {
		ID string `json:"id"`
	}

	if err := json.Unmarshal(data, &answer); err != nil {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if waiting := c.waiting[answer.ID]; waiting != nil {
		waiting <- data

		delete(c.waiting, answer.ID)
	}
}
