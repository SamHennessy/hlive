package hliveobserver

import (
	"fmt"
	"strings"
	"time"
)

// ring keeps the last len(items) things added to it. It's not safe for concurrent use.
type ring[T any] struct {
	items []T
	next  int
	count int
}

func newRing[T any](size int) ring[T] {
	return ring[T]{items: make([]T, size)}
}

func (r *ring[T]) add(item T) {
	r.items[r.next] = item
	r.next = (r.next + 1) % len(r.items)
	r.count = min(r.count+1, len(r.items))
}

// list is a copy of what's in the ring, oldest first.
func (r *ring[T]) list() []T {
	out := make([]T, r.count)
	start := (r.next - r.count + len(r.items)) % len(r.items)

	for i := range out {
		out[i] = r.items[(start+i)%len(r.items)]
	}

	return out
}

// clip shortens a string to no more than size bytes, not counting the mark that shows that it was.
func clip(s string, size int) string {
	if len(s) <= size {
		return s
	}

	// A copy, so that all of a long one isn't kept
	return strings.ToValidUTF8(s[:size], "") + "…"
}

// contains is true if any of the values contain the query, which must be lower case. An empty query matches everything.
func contains(query string, values ...string) bool {
	if query == "" {
		return true
	}

	for _, value := range values {
		if strings.Contains(strings.ToLower(value), query) {
			return true
		}
	}

	return false
}

func formatBytes(b uint64) string {
	const unit = 1024

	if b < unit {
		return fmt.Sprintf("%d B", b)
	}

	div, exp := uint64(unit), 0
	for n := b / unit; n >= unit && exp < 4; n /= unit {
		div *= unit
		exp++
	}

	return fmt.Sprintf("%.1f %ciB", float64(b)/float64(div), "KMGTP"[exp])
}

func formatDuration(d time.Duration) string {
	switch {
	case d <= 0:
		return "0µs"
	case d < time.Millisecond:
		return fmt.Sprintf("%dµs", d.Microseconds())
	case d < time.Second:
		return fmt.Sprintf("%.1fms", float64(d.Microseconds())/1000) //nolint:mnd
	case d < time.Minute:
		return fmt.Sprintf("%.2fs", d.Seconds())
	}

	return formatAge(d)
}

// formatAge is for how long something has been around, so seconds are as small as it gets.
func formatAge(d time.Duration) string {
	const day = 24 * time.Hour

	d = max(d, 0).Truncate(time.Second)
	days, hours := int(d/day), int(d%day/time.Hour)
	minutes, seconds := int(d%time.Hour/time.Minute), int(d%time.Minute/time.Second)

	switch {
	case days > 0:
		return fmt.Sprintf("%dd %dh %dm", days, hours, minutes)
	case hours > 0:
		return fmt.Sprintf("%dh %dm %ds", hours, minutes, seconds)
	case minutes > 0:
		return fmt.Sprintf("%dm %ds", minutes, seconds)
	}

	return fmt.Sprintf("%ds", seconds)
}
