package hlive

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"runtime"
	"runtime/debug"
	"time"
)

// ErrAsyncPanic is passed to the done function of Async when the work function panics.
var ErrAsyncPanic = errors.New("async work panicked")

// slowHandlerAfter is how long something can hold up a session before we warn about it.
const slowHandlerAfter = time.Second

// Do runs f as part of the session that ctx belongs to, and then renders the page.
//
// It's never run at the same time as an event handler of that session, or another f, so it's a safe way to change a page
// from a goroutine or from another session. Calls made one after another are run in that order.
//
// Do doesn't wait for f to run. When called from an event handler f is run after the handler has finished. If the session
// ends first then f is never run.
//
// The context passed to f is the session's. It isn't affected by ctx being cancelled and doesn't have any values that
// were added to ctx later, by an event hook for example.
//
// Like an event handler, f holds up the session while it's running, and a panic ends the session. Use Async for slow work.
func Do(ctx context.Context, f func(ctx context.Context)) {
	do, ok := ctx.Value(CtxDo).(func(func(context.Context)))
	if !ok {
		LoggerDev.Error("do not found in context", "callers", CallerStackStr())

		return
	}

	do(func(ctx context.Context) {
		warnIfSlow(f, func() { f(ctx) })
	})
}

// Async runs work in a new goroutine, and then passes what it returned to done.
//
// This is how to do something slow, a database query for example, without holding up the session. The done function is run
// in the same way as with Do, so that's the place to change the page. Don't change the page in work, call Do from it if you want to show
// progress.
//
// The context passed to work is cancelled when the session ends, or when ctx is. The context passed to done is only
// cancelled when the session ends, so it can still be used to show that work timed out.
//
// A panic in work is logged and given to done as an ErrAsyncPanic error. If the session ends before work has finished then
// done is never run.
func Async[T any](
	ctx context.Context, work func(ctx context.Context) (T, error), done func(ctx context.Context, result T, err error),
) {
	do, ok := ctx.Value(CtxDo).(func(func(context.Context)))
	if !ok {
		LoggerDev.Error("do not found in context", "callers", CallerStackStr())

		return
	}

	go func() {
		// We could be started by an event handler that's still running, but we're not part of it
		result, err := asyncWork(context.WithValue(ctx, loopTurnKey{}, nil), work)

		// Not using Do so that a warning will have the name of done, not of our function
		do(func(ctx context.Context) {
			warnIfSlow(done, func() { done(ctx, result, err) })
		})
	}()
}

func asyncWork[T any](ctx context.Context, work func(ctx context.Context) (T, error)) (result T, err error) { //nolint:nonamedreturns // set after a panic
	defer func() {
		if r := recover(); r != nil {
			Logger.Error("panic: async work", "panic", fmt.Sprint(r), "stack", string(debug.Stack()))

			err = fmt.Errorf("%w: %v", ErrAsyncPanic, r)
		}
	}()

	return work(ctx)
}

// warnIfSlow calls run, and warns if it's still going after a while. The handler is the function to name in the warning.
func warnIfSlow(handler any, run func()) {
	timer := time.AfterFunc(slowHandlerAfter, func() {
		name, file, line := "unknown", "", 0

		if fn := runtime.FuncForPC(reflect.ValueOf(handler).Pointer()); fn != nil {
			name = fn.Name()
			file, line = fn.FileLine(fn.Entry())
		}

		LoggerDev.Warn("slow handler: the session can't do anything else until it finishes, consider using Async",
			"handler", name, "source", fmt.Sprintf("%s:%d", file, line), "running", slowHandlerAfter)
	})
	defer timer.Stop()

	run()
}
