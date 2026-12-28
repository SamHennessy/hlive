package mobiletest

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

// fakeDevice has a control server, but no phone.
type fakeDevice struct {
	device

	address string
	picture []byte
}

func (d *fakeDevice) control() (string, error)    { return d.address, nil }
func (d *fakeDevice) screenshot() ([]byte, error) { return d.picture, nil }

// newPhone gives every script the same answer.
func newPhone(t *testing.T, status int, answer string) *Phone {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// hlivewails refuses a request without it
		if r.Header.Get("X-Mobiletest") == "" {
			w.WriteHeader(http.StatusForbidden)

			return
		}

		w.WriteHeader(status)
		_, _ = io.WriteString(w, answer)
	}))
	t.Cleanup(server.Close)

	return &Phone{platform: IOS, device: &fakeDevice{address: server.Listener.Addr().String()}, url: server.URL}
}

func TestEval(t *testing.T) {
	t.Parallel()

	var got int
	if err := newPhone(t, http.StatusOK, `{"id": "a", "value": 3}`).Eval("return 3", &got); err != nil || got != 3 {
		t.Errorf("got %d, %v", got, err)
	}

	if err := newPhone(t, http.StatusOK, `{"id": "a", "error": "TypeError"}`).Eval("x()", nil); !errors.Is(err, errAnswer) {
		t.Errorf("a script that failed: %v", err)
	}

	if err := newPhone(t, http.StatusGatewayTimeout, "").Eval("return 1", nil); !errors.Is(err, errAnswer) {
		t.Errorf("no answer: %v", err)
	}
}

// refusedURL is an address that nothing is listening on.
func refusedURL() string {
	server := httptest.NewServer(http.NotFoundHandler())
	server.Close()

	return server.URL
}

func TestEvalAfterLosingTheConnection(t *testing.T) {
	t.Parallel()

	phone := newPhone(t, http.StatusOK, `{"id": "a", "value": true}`)
	phone.url = refusedURL()

	// The device's new address isn't the one that was lost
	if err := phone.WaitFor("true"); err != nil {
		t.Error(err)
	}
}

func TestSnapshot(t *testing.T) {
	t.Parallel()

	var picture bytes.Buffer
	if err := png.Encode(&picture, image.NewGray(image.Rect(0, 0, 4, 8))); err != nil {
		t.Fatal(err)
	}

	phone := newPhone(t, http.StatusOK, `{"id": "a", "value": null}`)
	device, _ := phone.device.(*fakeDevice)
	path := filepath.Join(t.TempDir(), "new-folder", "a.png")

	device.picture = []byte("Note: no display specified")
	if err := phone.Snapshot(path); !errors.Is(err, errPicture) {
		t.Errorf("not a picture: %v", err)
	}

	device.picture = picture.Bytes()
	if err := phone.Snapshot(path); err != nil {
		t.Fatal(err)
	}

	if saved, err := os.ReadFile(path); err != nil || !bytes.Equal(saved, picture.Bytes()) {
		t.Errorf("saved %d bytes, %v", len(saved), err)
	}
}

func TestFileName(t *testing.T) {
	t.Parallel()

	for name, want := range map[string]string{
		"tap .filled-button":               "tap-filled-button",
		"swipe li:nth-child(8) .title":     "swipe-li-nth-child-8-title",
		"type A title, with “punctuation”": "type-A-title-with-punctuation",
	} {
		if got := fileName(name); got != want {
			t.Errorf("%q: got %q, want %q", name, got, want)
		}
	}
}
