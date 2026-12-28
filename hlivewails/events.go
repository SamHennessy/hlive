package hlivewails

import (
	"encoding/json"
	"io"
	"sync"

	"github.com/SamHennessy/hlive"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// Android's web view doesn't let an app see the body, or the headers, of a request, so a Wails stream can't work there.
// Wails events can, so they're used instead. Once Wails passes both on to the app, this file can go, and connectEvents in
// socket.js with it.
//
// An event could overtake another one, so each message has a number.
const (
	eventUp   = "hlivewails:up"
	eventDown = "hlivewails:down"
)

// eventMessage is a message to or from a page.
type eventMessage struct {
	// The ID of the page
	Page string `json:"page"`
	// Counts the messages in each direction, from 0. The first one from a page has no data, it's asking to be connected.
	Seq int `json:"seq"`
	// Base64 in JSON. The text is made of more than ASCII, and not all of the ways to a web view can take that.
	Data []byte `json:"data,omitempty"`
	// The page isn't connected, or won't be from now on
	Closed bool `json:"closed,omitempty"`
}

func (b *Bridge) handleEvents(app *application.App) {
	b.emit = func(message eventMessage) { app.Event.Emit(eventDown, message) }

	app.Event.On(eventUp, func(event *application.CustomEvent) {
		// Wails has decoded it, but not to our type
		data, err := json.Marshal(event.Data)
		if err != nil {
			hlive.Logger.Error("hlivewails: event", "error", err)

			return
		}

		var message eventMessage
		if err := json.Unmarshal(data, &message); err != nil {
			hlive.Logger.Error("hlivewails: event", "error", err)

			return
		}

		b.receiveEvent(message)
	})
}

// receiveEvent is given each message from a page.
func (b *Bridge) receiveEvent(message eventMessage) {
	b.mu.Lock()
	conn := b.events
	b.mu.Unlock()

	if conn != nil && conn.page == message.Page {
		conn.receive(message)

		return
	}

	sp := b.claim(message.Page)
	if sp == nil {
		b.emit(eventMessage{Page: message.Page, Closed: true})

		return
	}

	next := newEventConn(message.Page, b.emit)
	next.receive(message)

	b.mu.Lock()
	last := b.events
	b.events = next
	b.mu.Unlock()

	// We aren't told when a page has gone, but these apps have one window, so a new page has replaced the last one
	if last != nil {
		last.close()
	}

	go func() {
		// The page loads a new one, if it's still there
		defer b.emit(eventMessage{Page: message.Page, Closed: true})
		defer next.close()

		// Asking to be connected
		if _, err := next.Receive(); err != nil {
			return
		}

		b.serve(sp, eventUp, next)
	}()
}

// eventConn is a transport that uses events.
type eventConn struct {
	page string
	emit func(message eventMessage)
	// The number of the last message sent
	sent int

	mu     sync.Mutex
	change *sync.Cond
	// Messages that haven't been read, by number
	waiting map[int][]byte
	next    int
	closed  bool
}

func newEventConn(page string, emit func(message eventMessage)) *eventConn {
	conn := &eventConn{page: page, emit: emit, waiting: make(map[int][]byte), sent: -1}
	conn.change = sync.NewCond(&conn.mu)

	return conn
}

func (c *eventConn) receive(message eventMessage) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// The page has already had an answer to one that's been read
	if message.Seq >= c.next {
		c.waiting[message.Seq] = message.Data
	}

	c.change.Broadcast()
}

func (c *eventConn) close() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.closed = true
	c.change.Broadcast()
}

// Send is only called by one goroutine.
func (c *eventConn) Send(message []byte) error {
	c.mu.Lock()
	closed := c.closed
	c.mu.Unlock()

	if closed {
		return io.ErrClosedPipe
	}

	c.sent++
	c.emit(eventMessage{Page: c.page, Seq: c.sent, Data: message})

	return nil
}

func (c *eventConn) Receive() ([]byte, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for {
		if c.closed {
			return nil, io.EOF
		}

		if message, found := c.waiting[c.next]; found {
			delete(c.waiting, c.next)
			c.next++

			return message, nil
		}

		c.change.Wait()
	}
}
