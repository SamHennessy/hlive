package hlive

import (
	"compress/gzip"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

// compressMinSize is in bytes, anything smaller fits in a single packet, so there's nothing to gain.
const compressMinSize = 1024

// The writers are large, and slow to make
var gzipWriters = sync.Pool{New: func() any {
	// The same level that's used for WebSocket messages. The others are a lot slower and not much smaller.
	gz, _ := gzip.NewWriterLevel(io.Discard, gzip.BestSpeed)

	return gz
}}

// compressResponse returns a writer that compresses the response, if the browser supports it. The returned function must be
// called when the response is complete.
func compressResponse(w http.ResponseWriter, r *http.Request) (http.ResponseWriter, func()) {
	// Caches need to know this, even when we don't compress it
	w.Header().Add("Vary", "Accept-Encoding")

	// Something else could have already said that it's going to do this
	if !acceptsGzip(r) || w.Header().Get("Content-Encoding") != "" {
		return w, func() {}
	}

	cw := &compressWriter{ResponseWriter: w}

	return cw, cw.close
}

type compressWriter struct {
	http.ResponseWriter

	// Nil until there's something to write
	gz *gzip.Writer
}

func (cw *compressWriter) Write(b []byte) (int, error) {
	if cw.gz == nil {
		header := cw.Header()
		header.Set("Content-Encoding", "gzip")
		header.Del("Content-Length")

		// This would normally be done by the server, but it can't once it's compressed
		if header.Get("Content-Type") == "" {
			header.Set("Content-Type", http.DetectContentType(b))
		}

		cw.gz, _ = gzipWriters.Get().(*gzip.Writer)
		cw.gz.Reset(cw.ResponseWriter)
	}

	return cw.gz.Write(b) //nolint:wrapcheck
}

func (cw *compressWriter) close() {
	if cw.gz == nil {
		return
	}

	// It only fails if the browser has gone
	if err := cw.gz.Close(); err != nil {
		LoggerDev.Debug("compress response: close", "error", err)
	}

	// Don't keep the response in memory
	cw.gz.Reset(io.Discard)
	gzipWriters.Put(cw.gz)
}

func acceptsGzip(r *http.Request) bool {
	for _, value := range r.Header.Values("Accept-Encoding") {
		for _, encoding := range strings.Split(value, ",") {
			name, params, _ := strings.Cut(encoding, ";")
			if !strings.EqualFold(strings.TrimSpace(name), "gzip") {
				continue
			}

			// Zero means that it must not be used
			weight, hasWeight := strings.CutPrefix(strings.ToLower(strings.TrimSpace(params)), "q=")
			q, err := strconv.ParseFloat(weight, bit64)

			return !hasWeight || (err == nil && q > 0)
		}
	}

	return false
}
