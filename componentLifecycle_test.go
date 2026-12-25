package hlive_test

import (
	"context"
	"fmt"
	"io"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivekit"
)

// eventLog is a list of things that happened
type eventLog struct {
	mu   sync.Mutex
	list []string
}

func (e *eventLog) add(s string) {
	e.mu.Lock()
	e.list = append(e.list, s)
	e.mu.Unlock()
}

func (e *eventLog) String() string {
	e.mu.Lock()
	defer e.mu.Unlock()

	return strings.Join(e.list, " ")
}

func (e *eventLog) want(t *testing.T, want string) {
	t.Helper()

	if got := e.String(); got != want {
		t.Errorf("want %q, got %q", want, got)
	}
}

func logged(log *eventLog, name string, elements ...any) *l.ComponentMountable {
	c := l.CM("div", elements...)
	c.SetMount(func(context.Context) { log.add("+" + name) })
	c.SetUnmount(func(context.Context) { log.add("-" + name) })

	return c
}

func receive[T any](t *testing.T, what string, c <-chan T) T {
	t.Helper()

	select {
	case v := <-c:
		return v
	case <-time.After(5 * time.Second):
		t.Fatal("timeout waiting for: " + what)
	}

	panic("unreachable")
}

// do runs f on the session and waits for the render that follows it
func do(t *testing.T, ctx context.Context, f func(ctx context.Context)) { //nolint:revive // t is always first
	t.Helper()

	done := make(chan struct{})

	l.Do(ctx, f)
	// These may share a render, so wait for one more
	l.Do(ctx, func(ctx context.Context) { l.Do(ctx, func(context.Context) { close(done) }) })
	waitFor(t, "session", done)
}

// removes is the ways that a component can be taken off a page
func removes() map[string]func(c *l.ComponentMountable) (parent any, add, remove func(ctx context.Context)) {
	return map[string]func(c *l.ComponentMountable) (any, func(context.Context), func(context.Context)){
		"page render": func(c *l.ComponentMountable) (any, func(context.Context), func(context.Context)) {
			box := l.Box(l.G(c))

			return l.C("section", box), func(context.Context) { box.Set(l.G(c)) }, func(context.Context) { box.Set(l.G()) }
		},
		"component render": func(c *l.ComponentMountable) (any, func(context.Context), func(context.Context)) {
			box := l.Box(l.G(c))
			parent := l.C("section", box)

			return parent,
				func(ctx context.Context) { box.Set(l.G(c)); l.RenderComponent(ctx, parent) },
				func(ctx context.Context) { box.Set(l.G()); l.RenderComponent(ctx, parent) }
		},
		"list": func(c *l.ComponentMountable) (any, func(context.Context), func(context.Context)) {
			list := hlivekit.List("section", c)

			return list, func(context.Context) { list.AddItem(c) }, func(context.Context) { list.RemoveItems(c) }
		},
	}
}

func TestLifecycle_RemoveAndAddBack(t *testing.T) {
	t.Parallel()

	for name, setup := range removes() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var clicks atomic.Int64

			log := &eventLog{}
			click := l.On("click", func(context.Context, l.Event) { clicks.Add(1) })
			other := l.On("click", func(context.Context, l.Event) { clicks.Add(100) })
			parent, add, remove := setup(logged(log, "parent", logged(log, "child"), click))

			s, ctx := mountedPage(t, parent, l.C("button", other))
			log.want(t, "+parent +child")

			do(t, ctx, remove)
			log.want(t, "+parent +child -child -parent")

			// The browser may have sent this before it knew
			s.event(click, "")
			s.event(other, "")
			eventually(t, "other event", func() bool { return clicks.Load() >= 100 })

			if n := clicks.Load(); n != 100 {
				t.Error("removed component's event handler was called")
			}

			do(t, ctx, add)
			log.want(t, "+parent +child -child -parent +parent +child")
			s.event(click, "")
			eventually(t, "event after adding it back", func() bool { return clicks.Load() == 101 })

			close(s.receive)
			if err := receive(t, "session to end", s.done); err != nil {
				t.Error(err)
			}

			s.page.Close(context.Background())
			s.page.Close(context.Background())
			log.want(t, "+parent +child -child -parent +parent +child -child -parent")
		})
	}
}

func TestLifecycle_MovedIsNotUnmounted(t *testing.T) {
	t.Parallel()

	log := &eventLog{}
	c := logged(log, "c")
	left, right := l.Box(l.G(c)), l.Box(l.G())

	_, ctx := mountedPage(t, l.C("div", left), l.C("div", right))
	do(t, ctx, func(context.Context) {
		left.Set(l.G())
		right.Set(l.G(c))
	})
	log.want(t, "+c")
}

func TestLifecycle_StillElsewhereOnThePage(t *testing.T) {
	t.Parallel()

	log := &eventLog{}
	c := logged(log, "c")
	left := l.Box(l.G(c))
	parent := l.C("div", left)

	page := l.NewPage()
	page.DOM().Body().Add(parent, l.C("div", c))

	var ctx context.Context

	page.HookMountAdd(func(c context.Context, _ *l.Page) { ctx = c })
	connect(t, page)
	do(t, ctx, func(ctx context.Context) {
		left.Set(l.G())
		l.RenderComponent(ctx, parent)
	})
	log.want(t, "+c")
}

func TestLifecycle_MountContext(t *testing.T) {
	t.Parallel()

	type key struct{}

	mounted := make(chan context.Context, 2)
	unmounted := make(chan context.Context, 2)

	c := l.CM("div")
	c.SetMount(func(ctx context.Context) { mounted <- ctx })
	c.SetUnmount(func(ctx context.Context) { unmounted <- ctx })

	box := l.Box(l.G())
	s, ctx := mountedPage(t, box)

	// Mounted by a render that was asked for with a context that has already ended
	do(t, ctx, func(ctx context.Context) {
		ctx, cancel := context.WithCancel(context.WithValue(ctx, key{}, "value"))
		cancel()
		box.Set(l.G(c))
		l.Render(ctx)
	})

	first := receive(t, "mount", mounted)
	if first.Err() != nil {
		t.Error("context cancelled while mounted")
	}

	if first.Value(key{}) != "value" {
		t.Error("context value missing")
	}

	do(t, ctx, func(context.Context) { box.Set(l.G()) })

	if first.Err() == nil {
		t.Error("context not cancelled after being removed")
	}

	if ctx := receive(t, "unmount", unmounted); ctx.Err() != nil {
		t.Error("unmount context cancelled")
	}

	do(t, ctx, func(context.Context) { box.Set(l.G(c)) })

	second := receive(t, "mount after being added back", mounted)
	if second.Err() != nil {
		t.Error("context cancelled after being added back")
	}

	close(s.receive)
	if err := receive(t, "session to end", s.done); err != nil {
		t.Error(err)
	}

	waitFor(t, "context to be cancelled with the session", second.Done())
}

func TestLifecycle_RemovedBinding(t *testing.T) {
	t.Parallel()

	var clicks atomic.Int64

	first := l.On("click", func(context.Context, l.Event) { clicks.Add(1) })
	second := l.On("click", func(context.Context, l.Event) { clicks.Add(100) })
	btn := l.C("button", first, second)

	s, ctx := mountedPage(t, btn)
	do(t, ctx, func(context.Context) { btn.RemoveEventBinding(first.ID) })
	s.event(first, "")
	s.event(second, "")
	eventually(t, "second", func() bool { return clicks.Load() >= 100 })

	if clicks.Load() != 100 {
		t.Error("removed event handler was called")
	}
}

func TestLifecycle_UnmountPanicWhileConnected(t *testing.T) {
	t.Parallel()

	log := &eventLog{}
	bad := l.CM("div")
	bad.SetUnmount(func(context.Context) { panic("boom") })

	box := l.Box(l.G(logged(log, "a"), bad, logged(log, "b")))
	_, ctx := mountedPage(t, box)

	do(t, ctx, func(context.Context) { box.Set(l.G()) })
	log.want(t, "+a +b -b -a")
	// Still works
	do(t, ctx, func(context.Context) {})
}

func TestLifecycle_UnmountCanRender(t *testing.T) {
	t.Parallel()

	status := l.Box("here")
	c := l.CM("div")
	c.SetUnmount(func(ctx context.Context) {
		status.Set("gone")
		l.Render(ctx)
	})

	box := l.Box(l.G(c))
	s, ctx := mountedPage(t, box, l.C("p", status))
	start := s.diffs.Load()
	do(t, ctx, func(context.Context) { box.Set(l.G()) })
	eventually(t, "both renders", func() bool { return s.diffs.Load() == start+2 })
}

func TestLifecycle_BindingsAreNotKept(t *testing.T) {
	t.Parallel()

	bindings := &sync.Map{}
	box := l.Box(l.G())
	page := l.NewPage(l.PageOptionEventBindingCache(bindings))
	page.DOM().Body().Add(box)

	var ctx context.Context

	page.HookMountAdd(func(c context.Context, _ *l.Page) { ctx = c })
	connect(t, page)

	for i := 0; i < 20; i++ {
		do(t, ctx, func(context.Context) {
			box.Set(l.G(l.C("button", fmt.Sprint(i), l.On("click", func(context.Context, l.Event) {}))))
		})
	}

	count := 0

	bindings.Range(func(any, any) bool {
		count++

		return true
	})

	if count != 1 {
		t.Errorf("want 1 binding, got %d", count)
	}
}

// The page thinks that the browser has every change, so none of them can be skipped
func TestRender_CancelledContextIsStillSent(t *testing.T) {
	t.Parallel()

	for name, render := range map[string]func(context.Context, l.Componenter){
		"page":      func(ctx context.Context, _ l.Componenter) { l.Render(ctx) },
		"component": func(ctx context.Context, c l.Componenter) { l.RenderComponent(ctx, c) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			content := l.Box(0)
			c := l.C("div", content)
			s, ctx := mountedPage(t, c)
			start := s.diffs.Load()

			ctx, cancel := context.WithCancel(ctx)
			cancel()

			for i := 1; i <= 20; i++ {
				content.Set(i)
				render(ctx, c)
				eventually(t, fmt.Sprintf("change %d", i), func() bool { return s.diffs.Load() == start+int64(i) })
			}
		})
	}
}

func TestLifecycle_RendersWhileRemoving(t *testing.T) {
	t.Parallel()

	var mounts, unmounts atomic.Int64

	box := l.Box(l.G())
	_, ctx := mountedPage(t, box)

	for i := 0; i < 200; i++ {
		l.Do(ctx, func(ctx context.Context) {
			tick := l.Box(0)
			c := l.CM("div", tick)
			c.SetMount(func(ctx context.Context) {
				mounts.Add(1)

				go func() {
					for ctx.Err() == nil {
						tick.Lock(func(v int) int { return v + 1 })
						l.RenderComponent(ctx, c)
						time.Sleep(100 * time.Microsecond)
					}
				}()
			})
			c.SetUnmount(func(context.Context) { unmounts.Add(1) })
			box.Set(l.G(c))
			l.Render(ctx)
		})
	}

	do(t, ctx, func(context.Context) { box.Set(l.G()) })

	// Another goroutine may be doing the last render
	eventually(t, "everything to be unmounted", func() bool {
		return mounts.Load() != 0 && mounts.Load() == unmounts.Load()
	})
}

// Renders can be done by any goroutine that has the context of an event handler that's still running
func TestLifecycle_NeverMountedTwice(t *testing.T) {
	t.Parallel()

	var mounted, count, wrong atomic.Int64

	c := l.CM("div")
	c.SetMount(func(context.Context) {
		count.Add(1)

		if mounted.Add(1) != 1 {
			wrong.Add(1)
		}
	})
	c.SetUnmount(func(context.Context) {
		time.Sleep(50 * time.Microsecond)

		if mounted.Add(-1) != 0 {
			wrong.Add(1)
		}
	})

	box := l.Box(l.G())
	_, ctx := mountedPage(t, box)

	do(t, ctx, func(ctx context.Context) {
		var wg sync.WaitGroup

		for range 4 {
			wg.Add(1)

			go func() {
				defer wg.Done()

				for range 100 {
					box.Set(l.G(c))
					l.Render(ctx)
					box.Set(l.G())
					l.Render(ctx)
				}
			}()
		}

		wg.Wait()
	})

	if count.Load() < 2 || wrong.Load() != 0 {
		t.Errorf("mounted %d times, %d in the wrong order", count.Load(), wrong.Load())
	}
}

func TestLifecycle_NotMountedAfterClose(t *testing.T) {
	t.Parallel()

	log := &eventLog{}
	page := l.NewPage()
	page.DOM().Body().Add(logged(log, "a"))

	if _, err := page.RunDiffPipeline(context.Background(), io.Discard); err != nil {
		t.Fatal(err)
	}

	page.Close(context.Background())
	page.DOM().Body().Add(logged(log, "b"))

	if _, err := page.RunDiffPipeline(context.Background(), io.Discard); err != nil {
		t.Fatal(err)
	}

	log.want(t, "+a -a")
}
