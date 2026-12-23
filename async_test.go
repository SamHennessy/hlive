package hlive_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	l "github.com/SamHennessy/hlive"
)

// syncBuffer is for reading logs while they're still being written
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()

	return b.buf.String()
}

// mountedPage connects a page with the elements, and returns the context that was given to Mount
func mountedPage(t *testing.T, elements ...any) (*testSession, context.Context) {
	t.Helper()

	var ctx context.Context

	c := l.CM("div", elements...)
	c.SetMount(func(mountCtx context.Context) { ctx = mountCtx })

	page := l.NewPage()
	page.DOM().Body().Add(c)

	return connect(t, page), ctx
}

func slowEventHandler(context.Context, l.Event) { time.Sleep(1200 * time.Millisecond) }

func slowDone(context.Context, int, error) { time.Sleep(1200 * time.Millisecond) }

// Not parallel as it replaces a global. Parallel tests are paused until this has finished.
func TestSlowHandlerWarning(t *testing.T) { //nolint:paralleltest
	logs := &syncBuffer{}
	original := l.LoggerDev
	l.LoggerDev = slog.New(slog.NewTextHandler(logs, nil))

	defer func() { l.LoggerDev = original }()

	slow := l.On("click", slowEventHandler)
	fast := l.On("click", func(context.Context, l.Event) {})
	s, ctx := mountedPage(t, l.C("button", slow), l.C("button", fast))

	s.event(fast, "")
	s.event(slow, "")
	l.Async(ctx, func(context.Context) (int, error) { return 0, nil }, slowDone)

	eventually(t, "both warnings", func() bool { return strings.Count(logs.String(), "slow handler") == 2 })

	// Wait for both to finish, as they could still use the logger
	finished := make(chan struct{})
	l.Do(ctx, func(context.Context) { close(finished) })
	<-finished

	for _, want := range []string{"slowEventHandler", "slowDone", "async_test.go:"} {
		if !strings.Contains(logs.String(), want) {
			t.Errorf("%s not in logs: %s", want, logs.String())
		}
	}
}

func TestDo_NeverOverlapsAndRenders(t *testing.T) {
	t.Parallel()

	const count = 200

	// No locks, the race detector will tell us if they're needed
	total := 0
	content := l.Box(0)
	add := func() {
		total++
		content.Set(total)
	}

	binding := l.On("click", func(context.Context, l.Event) { add() })
	s, ctx := mountedPage(t, l.C("button", binding), content)
	start := s.diffs.Load()

	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for j := 0; j < count; j++ {
				l.Do(ctx, func(context.Context) { add() })
			}
		}()
	}

	for i := 0; i < count; i++ {
		s.event(binding, "")
	}

	wg.Wait()

	eventually(t, "everything to run", func() bool { return content.Get() == 5*count })
	eventually(t, "render", func() bool { return s.diffs.Load() > start })
}

func TestDo_InOrderAfterTheHandler(t *testing.T) {
	t.Parallel()

	var got []string

	finished := make(chan struct{})

	binding := l.On("click", func(ctx context.Context, _ l.Event) {
		l.Do(ctx, func(ctx context.Context) {
			got = append(got, "first")

			l.Do(ctx, func(context.Context) {
				got = append(got, "nested")

				close(finished)
			})
		})
		l.Do(ctx, func(context.Context) { got = append(got, "second") })

		got = append(got, "handler")
	})

	s, _ := mountedPage(t, l.C("button", binding))
	s.event(binding, "")

	select {
	case <-finished:
	case <-time.After(5 * time.Second):
		t.Fatal("not run")
	}

	if want, got := "handler first second nested", strings.Join(got, " "); got != want {
		t.Errorf("want %q, got %q", want, got)
	}
}

func TestDo_OneRenderForABatch(t *testing.T) {
	t.Parallel()

	content := l.Box(0)
	binding := l.On("click", func(ctx context.Context, _ l.Event) {
		for i := 0; i < 50; i++ {
			l.Do(ctx, func(context.Context) { content.Lock(func(v int) int { return v + 1 }) })
		}
	})

	s, _ := mountedPage(t, l.C("button", binding), content)
	start := s.diffs.Load()
	s.event(binding, "")

	eventually(t, "render", func() bool { return s.diffs.Load() > start })
	time.Sleep(20 * time.Millisecond)

	if n := s.diffs.Load() - start; n != 1 || content.Get() != 50 {
		t.Errorf("want 50 calls and 1 render, got %d calls and %d renders", content.Get(), n)
	}
}

func TestDo_RenderPartWayThrough(t *testing.T) {
	t.Parallel()

	release := make(chan struct{})
	content := l.Box("idle")
	s, ctx := mountedPage(t, content)
	start := s.diffs.Load()

	l.Do(ctx, func(ctx context.Context) {
		content.Set("loading")
		l.Render(ctx)
		<-release
		content.Set("done")
	})

	eventually(t, "loading", func() bool { return s.diffs.Load() == start+1 })
	close(release)
	eventually(t, "done", func() bool { return s.diffs.Load() == start+2 })
}

func TestDo_FromMount(t *testing.T) {
	t.Parallel()

	content := l.Box("before")
	c := l.CM("div", content)
	c.SetMount(func(ctx context.Context) {
		l.Do(ctx, func(context.Context) { content.Set("after") })
	})

	page := l.NewPage()
	page.DOM().Body().Add(c)

	s := connect(t, page)

	eventually(t, "render", func() bool { return s.diffs.Load() > 0 && content.Get() == "after" })
}

func TestDo_ContextIsTheSessions(t *testing.T) {
	t.Parallel()

	_, ctx := mountedPage(t)
	cancelled, cancel := context.WithCancel(ctx)
	cancel()

	got := make(chan error, 1)
	l.Do(cancelled, func(ctx context.Context) { got <- ctx.Err() })

	select {
	case err := <-got:
		if err != nil {
			t.Error(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("not run")
	}
}

func TestDo_PanicEndsSession(t *testing.T) {
	t.Parallel()

	s, ctx := mountedPage(t)

	var after atomic.Bool

	started := make(chan struct{})
	l.Do(ctx, func(ctx context.Context) {
		<-started
		panic("boom")
	})
	l.Do(ctx, func(context.Context) { after.Store(true) })
	close(started)

	select {
	case err := <-s.done:
		if !errors.Is(err, l.ErrSessionPanic) {
			t.Errorf("unexpected error: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("session didn't end")
	}

	l.Do(ctx, func(context.Context) { after.Store(true) })
	time.Sleep(20 * time.Millisecond)

	if after.Load() {
		t.Error("ran after the session ended")
	}
}

func TestDoAndAsync_WithoutASession(t *testing.T) {
	t.Parallel()

	// Must not panic, or run anything
	l.Do(context.Background(), func(context.Context) { t.Error("do ran") })
	l.Async(context.Background(),
		func(context.Context) (int, error) {
			t.Error("work ran")

			return 0, nil
		},
		func(context.Context, int, error) { t.Error("done ran") },
	)
	time.Sleep(10 * time.Millisecond)
}

func TestAsync_DoesNotHoldUpTheSession(t *testing.T) {
	t.Parallel()

	release := make(chan struct{})
	content := l.Box("idle")
	clicks := l.Box(0)

	load := l.On("click", func(ctx context.Context, _ l.Event) {
		content.Set("loading")

		l.Async(ctx,
			func(context.Context) (string, error) {
				<-release

				return "loaded", nil
			},
			func(_ context.Context, result string, err error) {
				if err != nil {
					t.Error(err)
				}

				content.Set(result)
			},
		)
	})
	other := l.On("click", func(context.Context, l.Event) { clicks.Lock(func(v int) int { return v + 1 }) })

	s, _ := mountedPage(t, l.C("button", load, content), l.C("button", other, clicks))
	start := s.diffs.Load()

	s.event(load, "")
	eventually(t, "loading", func() bool { return s.diffs.Load() == start+1 })

	s.event(other, "")
	eventually(t, "other event", func() bool { return s.diffs.Load() == start+2 && content.Get() == "loading" })

	close(release)
	eventually(t, "loaded", func() bool { return s.diffs.Load() == start+3 && content.Get() == "loaded" })
}

func TestAsync_Errors(t *testing.T) {
	t.Parallel()

	errWork := errors.New("work failed")

	for name, tc := range map[string]struct {
		work func(ctx context.Context) (int, error)
		want error
	}{
		"returned": {func(context.Context) (int, error) { return 0, errWork }, errWork},
		"panic":    {func(context.Context) (int, error) { panic("boom") }, l.ErrAsyncPanic},
		"timeout": {func(ctx context.Context) (int, error) {
			<-ctx.Done()

			return 0, ctx.Err()
		}, context.DeadlineExceeded},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			content := l.Box("before")
			s, ctx := mountedPage(t, content)
			start := s.diffs.Load()

			ctx, cancel := context.WithTimeout(ctx, 30*time.Millisecond)
			defer cancel()

			l.Async(ctx, tc.work, func(ctx context.Context, _ int, err error) {
				if !errors.Is(err, tc.want) {
					t.Errorf("want %v, got %v", tc.want, err)
				}

				if ctx.Err() != nil {
					t.Error("done can't use its context:", ctx.Err())
				}

				content.Set("failed")
			})

			// The session is still working
			eventually(t, "error to render", func() bool { return s.diffs.Load() == start+1 })
		})
	}
}

func TestAsync_WorkIsCancelledWhenTheSessionEnds(t *testing.T) {
	t.Parallel()

	s, ctx := mountedPage(t)
	started, stopped := make(chan struct{}), make(chan struct{})

	l.Async(ctx,
		func(ctx context.Context) (int, error) {
			close(started)
			<-ctx.Done()
			close(stopped)

			return 0, ctx.Err()
		},
		func(context.Context, int, error) { t.Error("done ran") },
	)

	<-started
	close(s.receive)

	select {
	case <-stopped:
	case <-time.After(5 * time.Second):
		t.Fatal("work not cancelled")
	}

	time.Sleep(20 * time.Millisecond)
}

// Work can be running at the same time as the handler that started it, so it must not render as if it was that handler
func TestAsync_RenderFromWorkIsLeftToTheLoop(t *testing.T) {
	t.Parallel()

	content := l.Box("before")
	rendered, finished := make(chan struct{}), make(chan struct{})

	var s *testSession

	var start int64

	binding := l.On("click", func(ctx context.Context, _ l.Event) {
		defer close(finished)

		l.Async(ctx,
			func(ctx context.Context) (int, error) {
				content.Set("after")
				l.Render(ctx)
				close(rendered)

				return 0, nil
			},
			func(context.Context, int, error) {},
		)

		<-rendered
		time.Sleep(20 * time.Millisecond)

		if s.diffs.Load() != start {
			t.Error("rendered during the handler")
		}
	})

	s, _ = mountedPage(t, l.C("button", binding), content)
	start = s.diffs.Load()
	s.event(binding, "")

	<-finished
	eventually(t, "render", func() bool { return s.diffs.Load() == start+1 })
}
