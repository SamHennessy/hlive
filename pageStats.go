package hlive

import (
	"cmp"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"time"
)

// What can be seen about the sessions of a running app.
//
// Everything here is kept in atomics, so that reading it never has to wait for a page or a session. That means it's safe
// to do from anywhere, but the values of a snapshot may not have all been read at exactly the same time.

// pathMaxSize is how much of a session's URL path we keep.
const pathMaxSize = 256

// Used to give each session a number that can be shown, as its ID has to be kept secret
var lastSessionNumber atomic.Uint64

// SessionState is where a session's connection is up to.
type SessionState uint32

const (
	// SessionConnecting is a session that doesn't have a connection yet.
	SessionConnecting SessionState = iota
	SessionConnected
	// SessionDisconnected is waiting for its browser to reconnect.
	SessionDisconnected
)

func (s SessionState) String() string {
	switch s {
	case SessionConnected:
		return "connected"
	case SessionDisconnected:
		return "disconnected"
	case SessionConnecting:
	}

	return "connecting"
}

// SessionSnapshot is a session at a point in time.
type SessionSnapshot struct {
	// Number identifies the session, use it with PageSessionStore.End
	Number uint64
	// LogID is the start of the session's ID, as used in the logs. The rest of it is a secret, so it's not here.
	LogID string
	// Path of the page's URL, without the query
	Path        string
	State       SessionState
	ConnectedAt time.Time
	LastActive  time.Time
	// Waiting is the number of browser messages, and functions passed to Do, that haven't been started
	Waiting int
	// BusySince is when the event handler, or other work, that's running now started. It's zero if the session is idle.
	BusySince time.Time
	// Handler is the name of the event handler that's running now
	Handler string
	// Events is the number of event handlers that have been called
	Events  uint64
	Renders uint64
	// LastEvent is how long the last event handler took
	LastEvent  time.Duration
	LastRender time.Duration
	Components int
	// Sizes are before any compression
	MessagesSent  uint64
	BytesSent     uint64
	BytesReceived uint64
	// What's being kept in case the browser has to reconnect
	OutboxMessages int
	OutboxBytes    int
}

// StoreSnapshot is a PageSessionStore, and its sessions, at a point in time.
type StoreSnapshot struct {
	Limit uint32
	Count int
	// Waiting is the number of new sessions waiting for there to be room
	Waiting int
	// InboxLimit is how many browser messages can be waiting before a session stops reading
	InboxLimit int
	// Totals since the store was made
	Started  uint64
	Ended    uint64
	TimedOut uint64
	Resumed  uint64
	Panics   uint64
	Events   uint64
	Renders  uint64
	// Sessions in the order they were started
	Sessions []SessionSnapshot
}

// storeTotals are the counts for all of a store's sessions, including those that have ended.
type storeTotals struct {
	waiting  atomic.Int64
	started  atomic.Uint64
	ended    atomic.Uint64
	timedOut atomic.Uint64
	resumed  atomic.Uint64
	panics   atomic.Uint64
	events   atomic.Uint64
	renders  atomic.Uint64
}

// sessionStats is what we know about a session. A Page that doesn't belong to one has its own, that nothing reads.
type sessionStats struct {
	// These are set before anything else can see them
	number uint64
	logID  string
	// Nil if there's no store
	totals *storeTotals

	path  atomic.Pointer[string]
	state atomic.Uint32
	// Times are in Unix nanoseconds, zero if there isn't one
	connectedAt atomic.Int64
	lastActive  atomic.Int64
	busySince   atomic.Int64
	// The page loop's queue of browser messages
	inbox     atomic.Pointer[chan MessageWS]
	pendingDo atomic.Int64
	// Program counter of the running event handler, its name is only looked up if someone asks
	handler        atomic.Uintptr
	events         atomic.Uint64
	renders        atomic.Uint64
	lastEvent      atomic.Int64
	lastRender     atomic.Int64
	components     atomic.Int64
	messagesSent   atomic.Uint64
	bytesSent      atomic.Uint64
	bytesReceived  atomic.Uint64
	outboxMessages atomic.Int64
	outboxBytes    atomic.Int64
}

func (s *sessionStats) setState(state SessionState) {
	s.state.Store(uint32(state))
}

func (s *sessionStats) setPath(path string) {
	if len(path) > pathMaxSize {
		path = path[:pathMaxSize]
	}

	// We may have cut a character in two
	path = strings.ToValidUTF8(path, "")
	// A copy, so that we don't keep the whole of a long one
	path = strings.Clone(path)

	s.path.Store(&path)
}

func (s *sessionStats) eventDone(took time.Duration) {
	s.handler.Store(0)
	s.lastEvent.Store(int64(took))
	s.events.Add(1)

	if s.totals != nil {
		s.totals.events.Add(1)
	}
}

func (s *sessionStats) renderDone(took time.Duration, components int) {
	s.lastRender.Store(int64(took))
	s.components.Store(int64(components))
	s.renders.Add(1)

	if s.totals != nil {
		s.totals.renders.Add(1)
	}
}

func (s *sessionStats) panicked() {
	if s.totals != nil {
		s.totals.panics.Add(1)
	}
}

func (s *sessionStats) snapshot() SessionSnapshot {
	snap := SessionSnapshot{
		Number:         s.number,
		LogID:          s.logID,
		State:          SessionState(s.state.Load()),
		ConnectedAt:    timeFromNano(s.connectedAt.Load()),
		LastActive:     timeFromNano(s.lastActive.Load()),
		Waiting:        int(s.pendingDo.Load()),
		BusySince:      timeFromNano(s.busySince.Load()),
		Events:         s.events.Load(),
		Renders:        s.renders.Load(),
		LastEvent:      time.Duration(s.lastEvent.Load()),
		LastRender:     time.Duration(s.lastRender.Load()),
		Components:     int(s.components.Load()),
		MessagesSent:   s.messagesSent.Load(),
		BytesSent:      s.bytesSent.Load(),
		BytesReceived:  s.bytesReceived.Load(),
		OutboxMessages: int(s.outboxMessages.Load()),
		OutboxBytes:    int(s.outboxBytes.Load()),
	}

	if path := s.path.Load(); path != nil {
		snap.Path = *path
	}

	if inbox := s.inbox.Load(); inbox != nil {
		snap.Waiting += len(*inbox)
	}

	if pc := s.handler.Load(); pc != 0 {
		if fn := runtime.FuncForPC(pc); fn != nil {
			snap.Handler = fn.Name()
		}
	}

	return snap
}

func timeFromNano(nano int64) time.Time {
	if nano == 0 {
		return time.Time{}
	}

	return time.Unix(0, nano)
}

// Snapshot returns what's happening with the store and its sessions. It's safe to call at any time, including from a
// page function or an event handler.
func (pss *PageSessionStore) Snapshot() StoreSnapshot {
	snap := StoreSnapshot{
		Limit:      pss.SessionLimit,
		Count:      pss.GetSessionCount(),
		Waiting:    int(pss.totals.waiting.Load()),
		InboxLimit: pageLoopInboxSize,
		Started:    pss.totals.started.Load(),
		Ended:      pss.totals.ended.Load(),
		TimedOut:   pss.totals.timedOut.Load(),
		Resumed:    pss.totals.resumed.Load(),
		Panics:     pss.totals.panics.Load(),
		Events:     pss.totals.events.Load(),
		Renders:    pss.totals.renders.Load(),
	}

	pss.sessions.Range(func(_, value any) bool {
		if sess, ok := value.(*PageSession); ok {
			snap.Sessions = append(snap.Sessions, sess.stats.snapshot())
		}

		return true
	})

	slices.SortFunc(snap.Sessions, func(a, b SessionSnapshot) int { return cmp.Compare(a.Number, b.Number) })

	return snap
}

// End ends the session with this number, from a SessionSnapshot. It returns false if there isn't one. The browser will
// load the page again, which starts a new session.
//
// Like Delete, it doesn't wait for a running event handler to finish.
func (pss *PageSessionStore) End(number uint64) bool {
	var id string

	pss.sessions.Range(func(_, value any) bool {
		sess, ok := value.(*PageSession)
		if ok && sess.stats.number == number {
			// Set when it was made, and never changed
			id = sess.id
		}

		return id == ""
	})

	if id == "" {
		return false
	}

	pss.Delete(id)

	return true
}
