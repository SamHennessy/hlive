package hlive_test

import (
	"compress/gzip"
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	l "github.com/SamHennessy/hlive"
	"github.com/gorilla/websocket"
)

func newCompressServer(t *testing.T, compress bool) *httptest.Server {
	t.Helper()

	ps := l.NewPageServer(func() *l.Page {
		page := l.NewPage()
		for range 500 {
			page.DOM().Body().Add(l.C("p", "héllo", l.On("click", func(context.Context, l.Event) {})))
		}

		// Sent as a message when the browser connects
		list := l.CM("div")
		list.SetMount(func(context.Context) {
			for range 500 {
				list.Add(l.T("p", "héllo"))
			}
		})
		page.DOM().Body().Add(list)

		return page
	})
	ps.Compress = compress

	server := httptest.NewServer(ps)
	t.Cleanup(server.Close)

	return server
}

func TestPageServer_CompressPage(t *testing.T) {
	t.Parallel()

	get := func(server *httptest.Server, accept string) (http.Header, string) {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, server.URL, nil)
		if err != nil {
			t.Fatal(err)
		}

		// Setting this also stops the client from decompressing it for us
		req.Header.Set("Accept-Encoding", accept)

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatal(err)
		}

		return resp.Header, string(body)
	}

	_, want := get(newCompressServer(t, false), "gzip")
	if !strings.Contains(want, "héllo") {
		t.Fatal("compressed when it's turned off")
	}

	server := newCompressServer(t, true)

	for accept, compressed := range map[string]bool{
		"gzip": true, "br, GZIP;q=0.5": true, "deflate, gzip ; q=1.0": true,
		"identity": false, "br": false, "gzip;q=0": false, "gzip;q=0.0, br": false,
	} {
		header, got := get(server, accept)

		if header.Get("Vary") != "Accept-Encoding" {
			t.Errorf("%s: vary: %q", accept, header.Get("Vary"))
		}

		if contentType := header.Get("Content-Type"); contentType != "text/html; charset=utf-8" {
			t.Errorf("%s: content type: %q", accept, contentType)
		}

		if (header.Get("Content-Encoding") == "gzip") != compressed {
			t.Errorf("%s: content encoding: %q", accept, header.Get("Content-Encoding"))

			continue
		}

		if compressed {
			if len(got) > len(want)/2 {
				t.Errorf("%s: %d bytes, was %d", accept, len(got), len(want))
			}

			gz, err := gzip.NewReader(strings.NewReader(got))
			if err != nil {
				t.Fatal(err)
			}

			plain, err := io.ReadAll(gz)
			if err != nil {
				t.Fatal(err)
			}

			got = string(plain)
		}

		if got != want {
			t.Errorf("%s: the page is different", accept)
		}
	}
}

// countConn counts what's really sent by the server
type countConn struct {
	net.Conn

	read *atomic.Int64
}

func (c countConn) Read(b []byte) (int, error) {
	n, err := c.Conn.Read(b)
	c.read.Add(int64(n))

	return n, err
}

func TestPageServer_CompressMessages(t *testing.T) {
	t.Parallel()

	for _, compress := range []bool{false, true} {
		var read atomic.Int64

		dialer := websocket.Dialer{EnableCompression: true, NetDialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			conn, err := (&net.Dialer{}).DialContext(ctx, network, addr)

			return countConn{conn, &read}, err
		}}

		url := strings.Replace(newCompressServer(t, compress).URL, "http", "ws", 1) + "?hlive=1"

		conn, resp, err := dialer.Dial(url, nil)
		if err != nil {
			t.Fatal(err)
		}

		resp.Body.Close()

		if err := conn.SetReadDeadline(time.Now().Add(5 * time.Second)); err != nil {
			t.Fatal(err)
		}

		size := 0
		for isDiff := false; !isDiff; {
			_, message, err := conn.ReadMessage()
			if err != nil {
				t.Fatal(err)
			}

			size += len(message)
			isDiff = strings.HasPrefix(string(message), "d|")
		}

		conn.Close()

		if smaller := read.Load() < int64(size/2); smaller != compress {
			t.Errorf("compress %v: sent %d bytes for %d bytes of messages", compress, read.Load(), size)
		}
	}
}
