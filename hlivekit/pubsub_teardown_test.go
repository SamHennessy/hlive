package hlivekit_test

import (
	"context"
	"io"
	"testing"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivekit"
)

type teardownCounter struct {
	*hlivekit.ComponentPubSub

	added int
}

func (c *teardownCounter) AddTeardown(teardown func()) {
	c.added++
	c.ComponentPubSub.AddTeardown(teardown)
}

func TestPubSub_TeardownAddedOncePerMount(t *testing.T) {
	t.Parallel()

	mounts := 0

	c := &teardownCounter{ComponentPubSub: hlivekit.CPS("div")}
	c.SetMountPubSub(func(context.Context, *hlivekit.PubSub) { mounts++ })

	page := l.NewPage()
	page.DOM().HTML().Add(hlivekit.InstallPubSub(hlivekit.NewPubSub()))
	page.DOM().Body().Add(c)

	render := func() {
		t.Helper()

		if _, err := page.RunDiffPipeline(context.Background(), io.Discard); err != nil {
			t.Fatal(err)
		}
	}

	render()

	added := c.added
	if added == 0 {
		t.Fatal("no teardown added")
	}

	for i := 0; i < 10; i++ {
		render()
	}

	if c.added != added {
		t.Errorf("teardowns grew from %d to %d by rendering", added, c.added)
	}

	if mounts != 1 {
		t.Errorf("expected 1 mount, got %d", mounts)
	}

	// Teardown must still let the component mount again
	c.Teardown()
	render()

	if mounts != 2 {
		t.Errorf("expected 2 mounts after teardown, got %d", mounts)
	}
}
