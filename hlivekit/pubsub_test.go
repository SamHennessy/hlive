package hlivekit_test

import (
	"context"
	"io"
	"sync"
	"testing"

	"github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivekit"
	"github.com/go-test/deep"
	"github.com/teris-io/shortid"
)

type testSubscriber struct {
	id          string
	called      bool
	calledTopic string
	calledValue any
	wait        sync.WaitGroup
}

func newSub() *testSubscriber {
	sub := &testSubscriber{id: shortid.MustGenerate()}
	sub.wait.Add(1)

	return sub
}

func (s *testSubscriber) OnMessage(message hlivekit.QueueMessage) {
	s.called = true
	s.calledTopic = message.Topic
	s.calledValue = message.Value
	s.wait.Done()
}

func (s *testSubscriber) GetID() string {
	return s.id
}

func TestNewPubSub(t *testing.T) {
	t.Parallel()

	if hlivekit.NewPubSub() == nil {
		t.Error("nil returned")
	}
}

func TestPubSub_PublishAndSubscribe(t *testing.T) {
	t.Parallel()

	sub := newSub()
	ps := hlivekit.NewPubSub()

	ps.SubscribeWait(sub, "topic_1")

	ps.Publish("topic_2", nil)

	if sub.called {
		t.Fatal("unexpected sub call")
	}

	ps.Publish("topic_1", "foo")

	if !sub.called {
		t.Fatal("expected sub call")
	}

	if diff := deep.Equal("foo", sub.calledValue); diff != nil {
		t.Error(diff)
	}
}

func TestPubSub_PublishAsync(t *testing.T) {
	t.Parallel()

	sub := newSub()
	ps := hlivekit.NewPubSub()

	ps.SubscribeWait(sub, "topic_1")

	go ps.Publish("topic_1", nil)

	sub.wait.Wait()

	if !sub.called {
		t.Fatal("expected sub call")
	}
}

func TestPubSub_SubscribeMultiTopic(t *testing.T) {
	t.Parallel()

	sub := newSub()
	ps := hlivekit.NewPubSub()

	ps.SubscribeWait(sub, "topic_1", "topic_2")

	ps.Publish("topic_1", nil)

	if !sub.called || sub.calledTopic != "topic_1" {
		t.Fatal("expected sub call")
	}

	sub.called = false
	sub.wait.Add(1)

	ps.Publish("topic_2", nil)

	if !sub.called || sub.calledTopic != "topic_2" {
		t.Fatal("expected sub call")
	}
}

func TestPubSub_Unsubscribe(t *testing.T) {
	t.Parallel()

	sub := newSub()
	ps := hlivekit.NewPubSub()

	ps.SubscribeWait(sub, "topic_1")

	ps.UnsubscribeWait(sub, "topic_1")

	ps.Publish("topic_1", nil)

	if sub.called {
		t.Fatal("unexpected sub call")
	}
}

func TestPubSub_UnsubscribeOneOfMulti(t *testing.T) {
	t.Parallel()

	sub := newSub()
	ps := hlivekit.NewPubSub()

	ps.SubscribeWait(sub, "topic_1", "topic_2")

	ps.UnsubscribeWait(sub, "topic_1")

	ps.Publish("topic_1", nil)

	if sub.called {
		t.Fatal("unexpected sub call")
	}

	ps.Publish("topic_2", nil)

	if !sub.called {
		t.Fatal("expected sub call")
	}
}

func TestPubSub_UnsubscribeMulti(t *testing.T) {
	t.Parallel()

	sub := newSub()
	ps := hlivekit.NewPubSub()

	ps.SubscribeWait(sub, "topic_1", "topic_2")

	ps.UnsubscribeWait(sub, "topic_1", "topic_2")

	ps.Publish("topic_1", nil)

	if sub.called {
		t.Fatal("unexpected sub call")
	}

	ps.Publish("topic_2", nil)

	if sub.called {
		t.Fatal("unexpected sub call")
	}
}

type componentSubscriber struct {
	*hlive.Component

	messages int
}

func (c *componentSubscriber) OnMessage(hlivekit.QueueMessage) { c.messages++ }

// Component IDs are only unique on a page
func TestPubSub_UnsubscribeComponentWithTheSameID(t *testing.T) {
	t.Parallel()

	a, b := &componentSubscriber{Component: hlive.C("div")}, &componentSubscriber{Component: hlive.C("div")}
	a.SetID("7")
	b.SetID("7")

	ps := hlivekit.NewPubSub()
	ps.SubscribeWait(a, "topic")
	ps.SubscribeWait(b, "topic")
	ps.UnsubscribeWait(a, "topic")
	ps.Publish("topic", nil)

	if a.messages != 0 || b.messages != 1 {
		t.Errorf("want 0 and 1 messages, got %d and %d", a.messages, b.messages)
	}
}

func TestPubSub_ComponentOnTwoPagesMountsOncePerPage(t *testing.T) {
	t.Parallel()

	mounts := 0
	c := hlivekit.CPS("div")
	c.SetMountPubSub(func(context.Context, *hlivekit.PubSub) { mounts++ })

	ps := hlivekit.NewPubSub()
	pages := []*hlive.Page{hlive.NewPage(), hlive.NewPage()}

	for _, page := range pages {
		page.DOM().HTML().Add(hlivekit.InstallPubSub(ps))
		page.DOM().Body().Add(c)
	}

	for i := 0; i < 3; i++ {
		for _, page := range pages {
			if _, err := page.RunDiffPipeline(context.Background(), io.Discard); err != nil {
				t.Fatal(err)
			}
		}
	}

	if mounts != 2 {
		t.Errorf("want 2 mounts, got %d", mounts)
	}
}
