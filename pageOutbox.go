package hlive

// pageOutbox keeps the messages that the browser may not have received, so that they can be sent again when it
// reconnects. They're numbered from 1, both sides count them so the number isn't part of the message.
//
// It's not safe for concurrent use.
type pageOutbox struct {
	messages []MessageWS
	// Number of the last message
	last uint64
	// In bytes
	size    int
	maxSize int
}

func (o *pageOutbox) add(message MessageWS) {
	o.last++
	o.messages = append(o.messages, message)
	o.size += len(message.Message)

	// Always keep one, as the first render of a page can be large
	for o.size > o.maxSize && len(o.messages) > 1 {
		o.removeFirst()
	}
}

func (o *pageOutbox) removeFirst() {
	o.size -= len(o.messages[0].Message)
	// The array is still in use, so let the message be garbage collected
	o.messages[0] = MessageWS{}
	o.messages = o.messages[1:]
}

// received is called when we know that the browser has this message, and every one before it.
func (o *pageOutbox) received(number uint64) {
	for len(o.messages) != 0 && o.last-uint64(len(o.messages)) < number {
		o.removeFirst()
	}
}

// after returns the messages after this number. It returns false if we don't have all of them.
func (o *pageOutbox) after(number uint64) ([]MessageWS, bool) {
	if number > o.last || o.last-number > uint64(len(o.messages)) {
		return nil, false
	}

	return o.messages[uint64(len(o.messages))-(o.last-number):], true
}
