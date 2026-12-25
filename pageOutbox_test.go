package hlive //nolint:testpackage // for things that are private

import (
	"strconv"
	"testing"
)

func TestPageOutbox(t *testing.T) {
	t.Parallel()

	outbox := pageOutbox{maxSize: 10}

	check := func(after uint64, want string) {
		t.Helper()

		messages, ok := outbox.after(after)

		var all []byte
		for i := range messages {
			all = append(all, messages[i].Message...)
		}

		got := string(all)
		if !ok {
			got = "gone"
		}

		if got != want {
			t.Errorf("after %d: want %q, got %q", after, want, got)
		}
	}

	check(0, "")
	check(1, "gone")

	for i := 1; i <= 5; i++ {
		outbox.add(MessageWS{Message: []byte(strconv.Itoa(i))})
	}

	check(0, "12345")
	check(3, "45")
	check(5, "")
	check(6, "gone")

	outbox.received(2)
	outbox.received(1)
	check(1, "gone")
	check(2, "345")

	outbox.add(MessageWS{Message: []byte("66666666")})
	check(2, "gone")
	check(3, "4566666666")

	// Always keep the last one
	outbox.add(MessageWS{Message: []byte("larger than the max")})
	check(5, "gone")
	check(6, "larger than the max")

	outbox.received(100)
	check(7, "")

	if outbox.size != 0 {
		t.Errorf("want no size, got %d", outbox.size)
	}
}
