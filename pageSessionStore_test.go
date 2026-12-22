package hlive_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	l "github.com/SamHennessy/hlive"
)

func newStore(t *testing.T, limit uint32) *l.PageSessionStore {
	t.Helper()

	store := l.NewPageSessionStore()
	store.SessionLimit = limit

	t.Cleanup(func() { close(store.Done) })

	return store
}

func TestPageSessionStore_WaitsForRoom(t *testing.T) {
	t.Parallel()

	store := newStore(t, 1)
	first := store.New()

	got := make(chan *l.PageSession)
	go func() { got <- store.New() }()

	select {
	case <-got:
		t.Fatal("got a session when the store was full")
	case <-time.After(50 * time.Millisecond):
	}

	store.Delete(first.GetID())

	select {
	case <-got:
	case <-time.After(2 * time.Second):
		t.Fatal("still waiting after a session was removed")
	}

	if n := store.GetSessionCount(); n != 1 {
		t.Errorf("expected 1 session, got %d", n)
	}
}

func TestPageSessionStore_NeverOverLimit(t *testing.T) {
	t.Parallel()

	const limit = 5

	store := newStore(t, limit)

	var wg sync.WaitGroup
	for i := 0; i < 200; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			sess := store.New()

			if n := store.GetSessionCount(); n > limit {
				t.Errorf("over the limit: %d", n)
			}

			store.Delete(sess.GetID())
		}()
	}

	wg.Wait()

	if n := store.GetSessionCount(); n != 0 {
		t.Errorf("expected 0 sessions, got %d", n)
	}
}

func TestPageSessionStore_StopWaiting(t *testing.T) {
	t.Parallel()

	store := newStore(t, 1)
	store.New()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	if _, err := store.NewWithContext(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("expected deadline exceeded, got %v", err)
	}

	if n := store.GetSessionCount(); n != 1 {
		t.Errorf("expected 1 session, got %d", n)
	}
}

func TestPageServer_StopWaitingWhenRequestIsCancelled(t *testing.T) {
	t.Parallel()

	store := newStore(t, 1)
	store.New()

	server := l.NewPageServerWithSessionStore(func() *l.Page { return l.NewPage() }, store)

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/?hlive=1", nil).WithContext(ctx))

	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("expected 503, got %d", rec.Code)
	}
}
