package hlive

import (
	"context"
	"crypto/rand"
	"fmt"
	"log/slog"
	"sync"
	"time"
)

func NewPageSessionStore() *PageSessionStore {
	pss := &PageSessionStore{
		DisconnectTimeout:     WebSocketDisconnectTimeoutDefault,
		SessionLimit:          PageSessionLimitDefault,
		GarbageCollectionTick: PageSessionGarbageCollectionTick,
		Done:                  make(chan bool),
		sessions:              &sync.Map{},
		slotFreed:             make(chan struct{}),
	}

	go pss.GarbageCollection()

	return pss
}

type PageSessionStore struct {
	sessions *sync.Map
	// DisconnectTimeout is how long a browser has to reconnect before its session ends. After that it has to reload the page.
	DisconnectTimeout     time.Duration
	SessionLimit          uint32
	GarbageCollectionTick time.Duration
	Done                  chan bool

	// Protects sessionCount and slotFreed
	muCount      sync.Mutex
	sessionCount uint32
	// Closed, and replaced, each time a session is removed to wake everything waiting for room
	slotFreed chan struct{}

	totals storeTotals
}

// New PageSession.
//
// Blocks until there is room for a new session. Use NewWithContext to be able to stop waiting.
func (pss *PageSessionStore) New() *PageSession {
	// The background context is never done, so there is never an error
	ps, _ := pss.NewWithContext(context.Background())

	return ps
}

// NewWithContext creates a PageSession, it blocks until there is room for a new session or the context is done.
func (pss *PageSessionStore) NewWithContext(ctx context.Context) (*PageSession, error) {
	if err := pss.reserveSlot(ctx); err != nil {
		return nil, fmt.Errorf("wait for a free session: %w", err)
	}

	ps := &PageSession{
		id:      rand.Text(),
		logger:  slog.New(slog.DiscardHandler),
		Send:    make(chan MessageWS),
		Receive: make(chan MessageWS),
		resumes: make(chan sessionResume),
		// Only needs to know that there was a change
		ackedChanged: make(chan struct{}, 1),
		// So that it isn't removed before it's had a chance to connect
		lastActive: time.Now(),
	}

	ps.stats = &sessionStats{number: lastSessionNumber.Add(1), logID: sessionLogID(ps.id), totals: &pss.totals}
	ps.stats.lastActive.Store(ps.lastActive.UnixNano())
	pss.totals.started.Add(1)

	pss.sessions.Store(ps.id, ps)

	return ps, nil
}

// reserveSlot counts a new session, waiting for room if we're at the limit.
func (pss *PageSessionStore) reserveSlot(ctx context.Context) error {
	waiting := false

	defer func() {
		if waiting {
			pss.totals.waiting.Add(-1)
		}
	}()

	for {
		pss.muCount.Lock()

		if pss.sessionCount < pss.SessionLimit {
			pss.sessionCount++
			pss.muCount.Unlock()

			return nil
		}

		slotFreed := pss.slotFreed
		pss.muCount.Unlock()

		if !waiting {
			waiting = true
			pss.totals.waiting.Add(1)
		}

		select {
		case <-ctx.Done():
			return ctx.Err() //nolint:wrapcheck // done by NewWithContext
		case <-slotFreed:
		}
	}
}

func (pss *PageSessionStore) Get(id string) *PageSession {
	return pss.mapGet(id)
}

func (pss *PageSessionStore) mapGet(id string) *PageSession {
	value, _ := pss.sessions.Load(id)
	ps, _ := value.(*PageSession)

	return ps
}

func (pss *PageSessionStore) mapDelete(id string) {
	if _, loaded := pss.sessions.LoadAndDelete(id); loaded {
		pss.muCount.Lock()
		pss.sessionCount--
		pss.totals.ended.Add(1)
		close(pss.slotFreed)
		pss.slotFreed = make(chan struct{})
		pss.muCount.Unlock()
	}
}

func (pss *PageSessionStore) GarbageCollection() {
	for {
		time.Sleep(pss.GarbageCollectionTick)

		select {
		case <-pss.Done:
			return
		default:
			now := time.Now()
			pss.sessions.Range(func(key, value any) bool {
				id, _ := key.(string)

				sess, ok := value.(*PageSession)
				if !ok || sess.IsConnected() {
					return true
				}

				// Keep until it exceeds the timeout
				sess.muSess.RLock()
				la := sess.lastActive
				sess.muSess.RUnlock()

				if now.Sub(la) > pss.DisconnectTimeout {
					pss.totals.timedOut.Add(1)
					sess.end()
					pss.mapDelete(id)
				}

				return true
			})
		}
	}
}

// Delete ends a session. It doesn't wait for a running event handler to finish, or for the page to be unmounted.
func (pss *PageSessionStore) Delete(id string) {
	ps := pss.mapGet(id)
	if ps == nil {
		return
	}

	ps.end()
	pss.mapDelete(id)
}

func (pss *PageSessionStore) GetSessionCount() int {
	pss.muCount.Lock()
	defer pss.muCount.Unlock()

	return int(pss.sessionCount)
}
