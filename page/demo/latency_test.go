package demo

import (
	"context"
	"testing"
	"time"

	l "github.com/SamHennessy/hlive"
)

func latencyChanged(d *latencyDemo) int {
	changed := 0

	for _, value := range d.values {
		if value.Get() != 0 {
			changed++
		}
	}

	return changed
}

func TestLatency_ChangeOne(t *testing.T) {
	t.Parallel()

	d := newLatencyDemo()
	d.changeOne(context.Background(), l.Event{})

	if got := latencyChanged(d); got != 1 {
		t.Fatalf("got %d cells changed, want 1", got)
	}

	if d.timing != d.small {
		t.Fatal("it's not timed as a small change")
	}
}

func TestLatency_ChangeAll(t *testing.T) {
	t.Parallel()

	d := newLatencyDemo()
	d.changeAll(context.Background(), l.Event{})

	if got := latencyChanged(d); got != latencyCells {
		t.Fatalf("got %d cells changed, want %d", got, latencyCells)
	}

	if d.timing != d.big {
		t.Fatal("it's not timed as a big change")
	}
}

func TestLatency_Times(t *testing.T) {
	t.Parallel()

	times := newLatencyTimes()

	// The first one is too old to be in the average
	times.add(time.Second)

	for range latencyKeep {
		times.add(250 * time.Microsecond)
	}

	times.add(2250 * time.Microsecond)

	if got := times.last.Get(); got != "2.25 ms" {
		t.Errorf("got last %q, want 2.25 ms", got)
	}

	if got := times.avg.Get(); got != "350 µs" {
		t.Errorf("got average %q, want 350 µs", got)
	}

	if got := times.count.Get(); got != "22" {
		t.Errorf("got count %q, want 22", got)
	}
}
