package hlive_test

import (
	"context"
	"testing"

	l "github.com/SamHennessy/hlive"
)

func TestPage_CloseHookAddsHook(t *testing.T) {
	t.Parallel()

	called := false

	page := l.NewPage()
	page.HookCloseAdd(func(_ context.Context, page *l.Page) {
		page.HookCloseAdd(func(context.Context, *l.Page) { called = true })
	})

	page.Close(context.Background())

	if !called {
		t.Error("the hook added by a hook wasn't called")
	}
}
