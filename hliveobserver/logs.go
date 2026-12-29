package hliveobserver

// Based on github.com/jfyne/live/observer, see LICENSE-jfyne-live.txt

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	defaultLogCapacity = 500
	maxLogMessageSize  = 1024
	maxLogAttrsSize    = 2048
)

// LogEntry is a log record kept by a LogBuffer.
type LogEntry struct {
	// Seq numbers the entries, from 1
	Seq     uint64
	Time    time.Time
	Level   slog.Level
	Message string
	Attrs   string
}

// LogBuffer keeps the most recent log records, so that they can be shown.
type LogBuffer struct {
	mu      sync.RWMutex
	entries ring[LogEntry]
	seq     uint64
}

// NewLogBuffer keeps up to capacity records, or 500 if it's zero or less.
func NewLogBuffer(capacity int) *LogBuffer {
	if capacity <= 0 {
		capacity = defaultLogCapacity
	}

	return &LogBuffer{entries: newRing[LogEntry](capacity)}
}

// Wrap returns a handler that keeps each record, and also passes it to next, which can be nil.
//
// Don't use slog.Default().Handler() as next if you then pass the result to slog.SetDefault. The default handler writes
// using the log package, which SetDefault sends back to the new handler, and it deadlocks. Use a handler of your own, like
// slog.NewTextHandler(os.Stderr, nil).
func (b *LogBuffer) Wrap(next slog.Handler) slog.Handler {
	return &bufferHandler{buf: b, next: next}
}

func (b *LogBuffer) record(at time.Time, level slog.Level, message, attrs string) {
	if at.IsZero() {
		at = time.Now()
	}

	message = clip(message, maxLogMessageSize)
	attrs = clip(attrs, maxLogAttrsSize)

	b.mu.Lock()
	defer b.mu.Unlock()

	b.seq++
	b.entries.add(LogEntry{Seq: b.seq, Time: at, Level: level, Message: message, Attrs: attrs})
}

// Entries returns the records at minLevel or above that contain query, ignoring case, newest first. No more than limit are
// returned, unless it's zero or less.
func (b *LogBuffer) Entries(minLevel slog.Level, query string, limit int) []LogEntry {
	query = strings.ToLower(strings.TrimSpace(query))

	b.mu.RLock()
	defer b.mu.RUnlock()

	var out []LogEntry

	for _, entry := range slices.Backward(b.entries.list()) {
		if entry.Level < minLevel || !contains(query, entry.Message, entry.Attrs) {
			continue
		}

		out = append(out, entry)

		if len(out) == limit {
			break
		}
	}

	return out
}

// Total is the number of records since the buffer was made, or cleared.
func (b *LogBuffer) Total() uint64 {
	b.mu.RLock()
	defer b.mu.RUnlock()

	return b.seq
}

// Clear removes all the records.
func (b *LogBuffer) Clear() {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.entries = newRing[LogEntry](len(b.entries.items))
	b.seq = 0
}

type bufferHandler struct {
	buf    *LogBuffer
	next   slog.Handler
	groups []string
	// Attributes from WithAttrs, already formatted with the groups that were open
	prefix string
}

func (h *bufferHandler) Enabled(ctx context.Context, level slog.Level) bool {
	if h.next != nil {
		return h.next.Enabled(ctx, level)
	}

	return true
}

func (h *bufferHandler) Handle(ctx context.Context, r slog.Record) error {
	var attrs strings.Builder

	attrs.WriteString(h.prefix)
	r.Attrs(func(a slog.Attr) bool {
		appendAttr(&attrs, h.groups, a)

		return attrs.Len() <= maxLogAttrsSize
	})

	h.buf.record(r.Time, r.Level, r.Message, attrs.String())

	if h.next != nil {
		if err := h.next.Handle(ctx, r); err != nil {
			return fmt.Errorf("next handler: %w", err)
		}
	}

	return nil
}

func (h *bufferHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	if len(attrs) == 0 {
		return h
	}

	var prefix strings.Builder

	prefix.WriteString(h.prefix)

	for i := range attrs {
		appendAttr(&prefix, h.groups, attrs[i])
	}

	next := h.next
	if next != nil {
		next = next.WithAttrs(attrs)
	}

	return &bufferHandler{buf: h.buf, next: next, groups: h.groups, prefix: clip(prefix.String(), maxLogAttrsSize)}
}

func (h *bufferHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}

	next := h.next
	if next != nil {
		next = next.WithGroup(name)
	}

	return &bufferHandler{buf: h.buf, next: next, groups: append(slices.Clip(h.groups), name), prefix: h.prefix}
}

// appendAttr adds "group.key=value" to sb.
func appendAttr(sb *strings.Builder, groups []string, a slog.Attr) {
	if sb.Len() > maxLogAttrsSize {
		return
	}

	a.Value = a.Value.Resolve()
	if a.Equal(slog.Attr{}) {
		return
	}

	if a.Value.Kind() == slog.KindGroup {
		if a.Key != "" {
			groups = append(slices.Clip(groups), a.Key)
		}

		for _, sub := range a.Value.Group() {
			appendAttr(sb, groups, sub)
		}

		return
	}

	if sb.Len() > 0 {
		sb.WriteByte(' ')
	}

	for _, group := range groups {
		sb.WriteString(group)
		sb.WriteByte('.')
	}

	sb.WriteString(a.Key)
	sb.WriteByte('=')
	sb.WriteString(clip(a.Value.String(), maxLogAttrsSize))
}
