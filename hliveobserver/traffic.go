package hliveobserver

// Based on github.com/jfyne/live/observer, see LICENSE-jfyne-live.txt

import (
	"bufio"
	"cmp"
	"fmt"
	"net"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	defaultTrafficCapacity = 200
	maxDistinctRoutes      = 100
	routeLatencyWindow     = 256
	rpsWindowSeconds       = 10
	maxMethodSize          = 16
	maxPathSize            = 256

	routeOther    = "other"
	routeNotFound = "(not found)"
)

// Request is an HTTP request that Traffic has seen.
type Request struct {
	Seq      uint64
	Time     time.Time
	Method   string
	Path     string
	Status   int
	Duration time.Duration
	Bytes    int
}

// Route is what Traffic knows about the requests for one route.
type Route struct {
	Route     string
	Count     uint64
	Status2xx uint64
	Status3xx uint64
	Status4xx uint64
	Status5xx uint64
	Average   time.Duration
	// P95 is for the most recent requests
	P95 time.Duration
}

// TrafficSnapshot is the HTTP traffic at a point in time.
type TrafficSnapshot struct {
	Total  uint64
	Errors uint64
	// PerSecond is the average over the last 10 seconds
	PerSecond float64
	// Recent requests, newest first
	Recent []Request
	// Routes with the most requests first
	Routes []Route
}

type routeStats struct {
	Route

	total     time.Duration
	latencies ring[time.Duration]
}

type secondBucket struct {
	second int64
	count  uint64
}

// Traffic records HTTP requests. WebSockets aren't included.
type Traffic struct {
	mu      sync.RWMutex
	recent  ring[Request]
	seq     uint64
	errors  uint64
	routes  map[string]*routeStats
	buckets [rpsWindowSeconds]secondBucket
}

// NewTraffic keeps up to capacity recent requests, or 200 if it's zero or less.
func NewTraffic(capacity int) *Traffic {
	if capacity <= 0 {
		capacity = defaultTrafficCapacity
	}

	return &Traffic{recent: newRing[Request](capacity), routes: map[string]*routeStats{}}
}

// Middleware records the requests handled by next. Put it around your router, so that routes are grouped by their pattern.
func (t *Traffic) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// They stay open for as long as the session does
		if strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
			next.ServeHTTP(w, r)

			return
		}

		start := time.Now()
		rec := &responseRecorder{ResponseWriter: w, status: http.StatusOK}
		done := false

		defer func() {
			status := rec.status
			// It panicked before saying
			if !done && !rec.wroteHeader {
				status = http.StatusInternalServerError
			}

			t.record(routeLabel(r, status), Request{
				Time: start, Method: clip(r.Method, maxMethodSize), Path: clip(r.URL.Path, maxPathSize), Status: status,
				Duration: time.Since(start), Bytes: rec.bytes,
			})
		}()

		next.ServeHTTP(rec, r)

		done = true
	})
}

func (t *Traffic) record(label string, req Request) {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.seq++
	req.Seq = t.seq
	t.recent.add(req)

	if req.Status >= http.StatusBadRequest {
		t.errors++
	}

	// Counted when it finishes, so that a slow one doesn't replace a newer bucket
	second := req.Time.Add(req.Duration).Unix()
	bucket := &t.buckets[second%rpsWindowSeconds]

	if bucket.second < second {
		*bucket = secondBucket{second: second}
	}

	if bucket.second == second {
		bucket.count++
	}

	route := t.route(clip(label, maxPathSize))
	route.Count++
	route.total += req.Duration
	route.latencies.add(req.Duration)

	switch {
	case req.Status >= http.StatusInternalServerError:
		route.Status5xx++
	case req.Status >= http.StatusBadRequest:
		route.Status4xx++
	case req.Status >= http.StatusMultipleChoices:
		route.Status3xx++
	default:
		route.Status2xx++
	}
}

// route finds or makes the stats for a route. There's a limit to how many there can be.
func (t *Traffic) route(label string) *routeStats {
	if route, ok := t.routes[label]; ok {
		return route
	}

	if len(t.routes) >= maxDistinctRoutes {
		label = routeOther

		if route, ok := t.routes[label]; ok {
			return route
		}
	}

	route := &routeStats{Route: Route{Route: label}, latencies: newRing[time.Duration](routeLatencyWindow)}
	t.routes[label] = route

	return route
}

// Snapshot returns a copy of what's been recorded.
func (t *Traffic) Snapshot() TrafficSnapshot {
	now := time.Now().Unix()

	t.mu.RLock()
	defer t.mu.RUnlock()

	var inWindow uint64

	for _, b := range t.buckets {
		if age := now - b.second; age >= 0 && age < rpsWindowSeconds {
			inWindow += b.count
		}
	}

	snap := TrafficSnapshot{
		Total:     t.seq,
		Errors:    t.errors,
		PerSecond: float64(inWindow) / rpsWindowSeconds,
		Recent:    t.recent.list(),
		Routes:    make([]Route, 0, len(t.routes)),
	}

	slices.Reverse(snap.Recent)

	for _, stats := range t.routes {
		route := stats.Route
		route.Average = stats.total / time.Duration(route.Count) //nolint:gosec // it's a count

		latencies := stats.latencies.list()
		slices.Sort(latencies)
		route.P95 = latencies[(len(latencies)-1)*95/100]

		snap.Routes = append(snap.Routes, route)
	}

	slices.SortFunc(snap.Routes, func(a, b Route) int {
		return cmp.Or(cmp.Compare(b.Count, a.Count), strings.Compare(a.Route, b.Route))
	})

	return snap
}

// Clear forgets all the requests.
func (t *Traffic) Clear() {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.recent = newRing[Request](len(t.recent.items))
	t.seq, t.errors = 0, 0
	t.buckets = [rpsWindowSeconds]secondBucket{}
	clear(t.routes)
}

// routeLabel is the ServeMux pattern, if there is a useful one. Otherwise, it's the path with anything that looks like an
// ID taken out, and paths that weren't found are counted together, so that there aren't too many of them.
func routeLabel(r *http.Request, status int) string {
	if p := r.Pattern; p != "" && p != "/" && !strings.HasSuffix(p, " /") {
		return normalizeRoute(p)
	}

	if status == http.StatusNotFound {
		return routeNotFound
	}

	return normalizeRoute(r.URL.Path)
}

func normalizeRoute(path string) string {
	parts := strings.Split(path, "/")
	for i, part := range parts {
		if isID(part) {
			parts[i] = ":id"
		}
	}

	return strings.Join(parts, "/")
}

// isID is true for a number, or something long that looks like a hex ID or a UUID.
func isID(s string) bool {
	const longID = 16

	if s == "" {
		return false
	}

	if strings.Trim(s, "0123456789") == "" {
		return true
	}

	return len(s) >= longID && strings.Trim(s, "0123456789abcdefABCDEF-") == ""
}

// responseRecorder notes the status and size of a response. It can still be flushed and hijacked.
type responseRecorder struct {
	http.ResponseWriter

	status      int
	wroteHeader bool
	bytes       int
}

func (r *responseRecorder) WriteHeader(code int) {
	if r.wroteHeader {
		return
	}

	// An informational status, the real one is still to come
	if code >= http.StatusOK || code == http.StatusSwitchingProtocols {
		r.status = code
		r.wroteHeader = true
	}

	r.ResponseWriter.WriteHeader(code)
}

func (r *responseRecorder) Write(p []byte) (int, error) {
	r.wroteHeader = true

	n, err := r.ResponseWriter.Write(p)
	r.bytes += n

	return n, err //nolint:wrapcheck // it's the response's
}

func (r *responseRecorder) Flush() {
	if f, ok := r.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (r *responseRecorder) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	conn, buf, err := http.NewResponseController(r.ResponseWriter).Hijack()
	if err != nil {
		return nil, nil, fmt.Errorf("hijack: %w", err)
	}

	return conn, buf, nil
}

func (r *responseRecorder) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}
