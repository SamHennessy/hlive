package hlive

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
)

type PageSession struct {
	// Buffered channel of outbound messages.
	Send chan MessageWS
	// Buffered channel of inbound messages.
	Receive chan MessageWS

	// A secret, it's all that a browser needs to resume the session. Use sessionLogID to log it.
	id               string
	connected        bool
	connectedAt      time.Time
	lastActive       time.Time
	page             *Page
	ctxInitial       context.Context //nolint:containedctx // we are a router and create new contexts from this one
	ctxPage          context.Context //nolint:containedctx // we are a router and create new contexts from this one
	ctxPageCancel    context.CancelFunc
	ctxInitialCancel context.CancelFunc
	started          bool
	ended            bool
	logger           *slog.Logger
	muSess           sync.RWMutex

	// The current connection. There can be another one that we haven't noticed has gone.
	conn *sessionConn
	// Number of messages received
	received uint64
	// Held while passing on a message, so that they stay in order when the connection changes
	muReceive sync.Mutex
	// New connections for writePump to use
	resumes chan sessionResume
	// Number of the last message we know the browser has
	acked atomic.Uint64
	// Tells writePump that acked has changed
	ackedChanged chan struct{}
	// Never changes, for PageSessionStore.Snapshot
	stats *sessionStats
}

// sessionConn is one of the connections used by a session.
type sessionConn struct {
	ws *websocket.Conn
	// Closed when it can't be used any more
	gone chan struct{}
}

type sessionResume struct {
	conn *sessionConn
	// Number of messages the browser has received
	browserReceived uint64
	// Number of messages we've received
	received uint64
}

// closed blocks forever when there isn't a connection.
func (conn *sessionConn) closed() <-chan struct{} {
	if conn == nil {
		return nil
	}

	return conn.gone
}

// sessionLogID is enough of a session's ID to find it in the logs, but not to use it.
func sessionLogID(id string) string {
	const size = 8

	return id[:min(len(id), size)]
}

func newSessionConn(ws *websocket.Conn) *sessionConn {
	return &sessionConn{ws: ws, gone: make(chan struct{})}
}

type MessageWS struct {
	Message  []byte
	IsBinary bool
}

// readPump passes on messages from the browser, until the connection ends. Each connection has its own.
func (sess *PageSession) readPump(conn *sessionConn) {
	defer func() {
		sess.disconnected(conn)
		close(conn.gone)

		if err := conn.ws.Close(); err != nil {
			sess.logger.Debug("ws conn close", "error", err, "sess", sessionLogID(sess.id))
		}
	}()

	// Called by ReadMessage
	conn.ws.SetPongHandler(func(number string) error {
		sess.logger.Log(context.Background(), LevelTrace, "ws pong")

		if n, err := strconv.ParseUint(number, base10, bit64); err == nil {
			sess.acked.Store(n)

			select {
			case sess.ackedChanged <- struct{}{}:
			default:
			}
		}

		return conn.ws.SetReadDeadline(time.Now().Add(pongWait))
	})

	for {
		// We could have been waiting for an event handler to finish, don't count that time against the browser
		if err := conn.ws.SetReadDeadline(time.Now().Add(pongWait)); err != nil {
			sess.logger.Error("read pump set read deadline", "error", err)
		}

		mt, message, err := conn.ws.ReadMessage()
		if err != nil {
			if errors.Is(err, websocket.ErrReadLimit) {
				// The browser has been told, and disconnected, but it isn't going to be clear why
				Logger.Warn("browser disconnected: message is larger than PageServer.MaxMessageSize", "sess", sessionLogID(sess.id))
			} else if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				sess.logger.Debug("unexpected close error", "error", err)
			}

			return
		}

		if !sess.receive(conn, MessageWS{Message: message, IsBinary: mt == websocket.BinaryMessage}) {
			return
		}
	}
}

// receive passes on a message. It returns false if the connection isn't in use any more.
func (sess *PageSession) receive(conn *sessionConn, message MessageWS) bool {
	sess.muReceive.Lock()
	defer sess.muReceive.Unlock()

	sess.muSess.Lock()

	// The browser has been told that we didn't get this one, so it will send it again
	if sess.conn != conn {
		sess.muSess.Unlock()

		return false
	}

	sess.received++
	sess.lastActive = time.Now()
	sess.stats.lastActive.Store(sess.lastActive.UnixNano())
	sess.stats.bytesReceived.Add(uint64(len(message.Message)))
	ctx := sess.ctxInitial
	sess.muSess.Unlock()

	select {
	case <-ctx.Done():
		return false
	case sess.Receive <- message:
		return true
	}
}

// disconnected starts the time that the browser has to reconnect.
func (sess *PageSession) disconnected(conn *sessionConn) {
	sess.muSess.Lock()
	defer sess.muSess.Unlock()

	// It may have already reconnected, or we already know
	if sess.conn == conn && sess.connected {
		sess.connected = false
		sess.lastActive = time.Now()
		sess.stats.setState(SessionDisconnected)
		sess.stats.lastActive.Store(sess.lastActive.UnixNano())
	}
}

// resume moves the session to a new connection. It returns false if that's not possible.
func (sess *PageSession) resume(conn *sessionConn, browserReceived uint64) bool {
	sess.muSess.Lock()

	if sess.ended || !sess.started {
		sess.muSess.Unlock()

		return false
	}

	old := sess.conn
	sess.conn = conn
	sess.connected = true
	sess.lastActive = time.Now()
	sess.stats.setState(SessionConnected)
	sess.stats.lastActive.Store(sess.lastActive.UnixNano())
	sess.stats.totals.resumed.Add(1)

	ctx := sess.ctxInitial
	next := sessionResume{conn: conn, browserReceived: browserReceived, received: sess.received}
	sess.muSess.Unlock()

	// writePump could be waiting for this to accept a message
	if err := old.ws.Close(); err != nil {
		sess.logger.Debug("resume: close old conn", "error", err)
	}

	select {
	case <-ctx.Done():
		return false
	case sess.resumes <- next:
		return true
	}
}

func (sess *PageSession) isCurrent(conn *sessionConn) bool {
	sess.muSess.RLock()
	defer sess.muSess.RUnlock()

	return sess.conn == conn
}

// start is called before serving the page, it returns false if the session has already ended.
func (sess *PageSession) start() bool {
	sess.muSess.Lock()
	defer sess.muSess.Unlock()

	sess.started = !sess.ended

	return sess.started
}

// end stops the session, it's safe to call more than once. It doesn't wait, the page is closed once the event handler
// that's running now has finished.
func (sess *PageSession) end() {
	sess.muSess.Lock()
	defer sess.muSess.Unlock()

	if sess.ended {
		return
	}

	sess.ended = true

	if sess.ctxInitialCancel != nil {
		sess.ctxInitialCancel()
	}

	// There's no PageServer to do this. In a goroutine as it could be slow, and we're used by the garbage collection.
	if !sess.started && sess.page != nil {
		go sess.closePage(sess.ctxPage, sess.page)
	}
}

// closePage gives the page a context that isn't canceled, so that it can be used to save something.
func (sess *PageSession) closePage(ctx context.Context, page *Page) {
	if ctx == nil {
		ctx = context.Background()
	}

	page.Close(context.WithoutCancel(ctx))
}

// closeConn tells the browser why the session is ending and then closes the connection. This will cause readPump to finish.
func (sess *PageSession) closeConn(code int, reason string) {
	sess.muSess.RLock()
	conn := sess.conn
	sess.muSess.RUnlock()

	closeWebSocket(sess.logger, conn.ws, code, reason)
}

func closeWebSocket(logger *slog.Logger, ws *websocket.Conn, code int, reason string) {
	msg := websocket.FormatCloseMessage(code, reason)

	// It's safe to call these at the same time as any other method
	if err := ws.WriteControl(websocket.CloseMessage, msg, time.Now().Add(writeWait)); err != nil {
		logger.Debug("close conn: write close message", "error", err)
	}

	if err := ws.Close(); err != nil {
		logger.Debug("close conn", "error", err)
	}
}

// writePump sends messages to the browser, for as long as the session lasts. It's the only thing that does, other than
// closeConn.
//
// The page doesn't know when the browser is disconnected. What it sends is kept, for when the browser reconnects. When a
// write fails we disconnect, as a WebSocket can't be used after an error.
func (sess *PageSession) writePump(conn *sessionConn) {
	ticker := time.NewTicker(pingPeriod)
	defer ticker.Stop()

	outbox := pageOutbox{maxSize: outboxMaxSize}
	// Bytes sent since we last asked if the browser has them
	unchecked := 0

	// A nil conn is used when disconnected
	write := func(messageType int, data []byte) {
		if conn == nil {
			return
		}

		if err := writeWebSocket(conn.ws, messageType, data); err != nil {
			sess.logger.Debug("write pump", "error", err, "sess", sessionLogID(sess.id))
			// readPump also does this, but it could be waiting for an event handler to finish
			sess.disconnected(conn)
			closeWebSocket(sess.logger, conn.ws, websocket.CloseGoingAway, "write failed")

			conn = nil
		}
	}

	// The browser answers this once it has everything we sent before it
	ping := func() {
		unchecked = 0

		sess.logger.Log(context.Background(), LevelTrace, "ws ping")
		write(websocket.PingMessage, strconv.AppendUint(nil, outbox.last, base10))
	}

	send := func(message MessageWS) {
		messageType := websocket.TextMessage
		if message.IsBinary {
			messageType = websocket.BinaryMessage
		}

		write(messageType, message.Message)

		if conn != nil {
			sess.stats.messagesSent.Add(1)
			sess.stats.bytesSent.Add(uint64(len(message.Message)))
		}
	}

	for {
		sess.stats.outboxMessages.Store(int64(len(outbox.messages)))
		sess.stats.outboxBytes.Store(int64(outbox.size))

		select {
		case <-sess.GetContextInitial().Done():
			return
		case <-conn.closed():
			conn = nil
		case <-sess.ackedChanged:
			outbox.received(sess.acked.Load())
		case <-ticker.C:
			ping()
		case next := <-sess.resumes:
			// The browser has already moved on to another connection, these can arrive in any order
			if !sess.isCurrent(next.conn) {
				continue
			}

			conn = next.conn

			missed, ok := outbox.after(next.browserReceived)
			if !ok {
				sess.disconnected(conn)
				closeWebSocket(sess.logger, conn.ws, closeSessionGone, "missed too much")

				conn = nil

				continue
			}

			write(websocket.TextMessage, []byte("r|ok|"+strconv.FormatUint(next.received, base10)))

			for i := range missed {
				send(missed[i])
			}

			ping()
		case message, ok := <-sess.Send:
			if !ok {
				sess.closeConn(websocket.CloseNormalClosure, "")

				return
			}

			outbox.add(message)
			send(message)

			unchecked += len(message.Message)
			if unchecked > outboxCheckSize {
				ping()
			}
		}
	}
}

func writeWebSocket(ws *websocket.Conn, messageType int, data []byte) error {
	if err := ws.SetWriteDeadline(time.Now().Add(writeWait)); err != nil {
		return fmt.Errorf("set write deadline: %w", err)
	}

	// Does nothing if the connection doesn't use compression
	ws.EnableWriteCompression(len(data) >= compressMinSize)

	if err := ws.WriteMessage(messageType, data); err != nil {
		return fmt.Errorf("write message: %w", err)
	}

	return nil
}

func (sess *PageSession) GetPage() *Page {
	sess.muSess.RLock()
	defer sess.muSess.RUnlock()

	return sess.page
}

func (sess *PageSession) SetPage(page *Page) {
	sess.muSess.Lock()
	sess.page = page
	sess.muSess.Unlock()
}

// GetID returns the session's ID. Keep it secret, as it can be used to take over the session.
func (sess *PageSession) GetID() string {
	sess.muSess.RLock()
	defer sess.muSess.RUnlock()

	return sess.id
}

func (sess *PageSession) GetContextInitial() context.Context {
	sess.muSess.RLock()
	defer sess.muSess.RUnlock()

	return sess.ctxInitial
}

func (sess *PageSession) GetContextPage() context.Context {
	sess.muSess.RLock()
	defer sess.muSess.RUnlock()

	return sess.ctxPage
}

func (sess *PageSession) GetPageContextCancel() context.CancelFunc {
	sess.muSess.RLock()
	defer sess.muSess.RUnlock()

	return sess.ctxPageCancel
}

func (sess *PageSession) GetInitialContextCancel() context.CancelFunc {
	sess.muSess.RLock()
	defer sess.muSess.RUnlock()

	return sess.ctxInitialCancel
}

func (sess *PageSession) SetContextPage(ctx context.Context) {
	sess.muSess.Lock()
	sess.ctxPage = ctx
	sess.muSess.Unlock()
}

func (sess *PageSession) SetContextCancel(cancel context.CancelFunc) {
	sess.muSess.Lock()
	sess.ctxPageCancel = cancel
	sess.muSess.Unlock()
}

func (sess *PageSession) IsConnected() bool {
	sess.muSess.RLock()
	defer sess.muSess.RUnlock()

	return sess.connected
}

func (sess *PageSession) SetConnected(connected bool) {
	sess.muSess.Lock()
	sess.connected = connected

	if connected {
		sess.stats.setState(SessionConnected)
	} else {
		sess.stats.setState(SessionDisconnected)
	}
	sess.muSess.Unlock()
}
