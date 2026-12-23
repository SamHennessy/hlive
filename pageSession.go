package hlive

import (
	"context"
	"errors"
	"sync"
	"time"

	"log/slog"

	"github.com/gorilla/websocket"
)

type PageSession struct {
	// Buffered channel of outbound messages.
	Send chan MessageWS
	// Buffered channel of inbound messages.
	Receive chan MessageWS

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
	wsConn           *websocket.Conn
	logger           *slog.Logger
	muSess           sync.RWMutex
	muWrite          sync.RWMutex
	muRead           sync.RWMutex
}

type MessageWS struct {
	Message  []byte
	IsBinary bool
}

// readPump pumps messages from the websocket connection to the hub.
//
// The application runs readPump in a per-connection goroutine. The application
// ensures that there is at most one reader on a connection by executing all
// reads from this goroutine.
func (sess *PageSession) readPump() {
	defer func() {
		sess.SetConnected(false)

		sess.muWrite.Lock()
		if err := sess.wsConn.Close(); err != nil {
			sess.logger.Error("ws conn close", "error", err, "sess", sess.id)
		} else {
			sess.logger.Debug("ws conn close", "sess", sess.id)
		}
		sess.muWrite.Unlock()
	}()

	sess.muWrite.Lock()

	if err := sess.wsConn.SetReadDeadline(time.Now().Add(pongWait)); err != nil {
		sess.logger.Error("read pump set read deadline", "error", err)
	}

	sess.wsConn.SetPongHandler(func(string) error {
		sess.logger.Log(context.Background(), LevelTrace, "ws pong")

		sess.muWrite.Lock()

		if err := sess.wsConn.SetReadDeadline(time.Now().Add(pongWait)); err != nil {
			sess.logger.Error("pong handler: set read deadline", "error", err)
		}

		sess.muWrite.Unlock()

		return nil
	})

	sess.muWrite.Unlock()

	for {
		select {
		case <-sess.GetContextInitial().Done():
			return
		default:
			// We could have been waiting for an event handler to finish, don't count that time against the browser
			if err := sess.wsConn.SetReadDeadline(time.Now().Add(pongWait)); err != nil {
				sess.logger.Error("read pump set read deadline", "error", err)
			}

			sess.muRead.Lock()

			mt, message, err := sess.wsConn.ReadMessage()
			if err != nil {
				if errors.Is(err, websocket.ErrReadLimit) {
					// The browser has been told, and disconnected, but it isn't going to be clear why
					Logger.Warn("browser disconnected: message is larger than PageServer.MaxMessageSize", "sess", sess.id)
				} else if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
					sess.logger.Debug("unexpected close error", "error", err)
				}

				return
			}

			sess.muRead.Unlock()

			sess.muSess.Lock()
			sess.lastActive = time.Now()
			sess.muSess.Unlock()

			select {
			case <-sess.GetContextInitial().Done():
				return
			case sess.Receive <- MessageWS{Message: message, IsBinary: mt == websocket.BinaryMessage}:
			}
		}
	}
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
		go sess.closePage(sess.page, sess.ctxPage)
	}
}

// closePage gives the page a context that isn't cancelled, so that it can be used to save something.
func (sess *PageSession) closePage(page *Page, ctx context.Context) {
	if ctx == nil {
		ctx = context.Background()
	}

	page.Close(context.WithoutCancel(ctx))
}

// closeConn tells the browser why the connection is ending and then closes it. This will cause readPump to finish.
func (sess *PageSession) closeConn(code int, reason string) {
	msg := websocket.FormatCloseMessage(code, reason)

	// Doesn't need muWrite, it's safe to call these at the same time as any other method
	if err := sess.wsConn.WriteControl(websocket.CloseMessage, msg, time.Now().Add(writeWait)); err != nil {
		sess.logger.Debug("close conn: write close message", "error", err)
	}

	if err := sess.wsConn.Close(); err != nil {
		sess.logger.Debug("close conn", "error", err)
	}
}

// writePump sends messages to the browser. It's the only thing that does, other than closeConn.
//
// When a write fails we disconnect, as the browser has missed a change and a WebSocket can't be used after an error.
func (sess *PageSession) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer ticker.Stop()

	for {
		messageType, data := websocket.PingMessage, []byte(nil)

		select {
		case <-sess.GetContextInitial().Done():
			return
		case message, ok := <-sess.Send:
			if !ok {
				sess.closeConn(websocket.CloseNormalClosure, "")

				return
			}

			messageType, data = websocket.TextMessage, message.Message
			if message.IsBinary {
				messageType = websocket.BinaryMessage
			}
		case <-ticker.C:
			sess.logger.Log(context.Background(), LevelTrace, "ws ping")
		}

		if err := sess.write(messageType, data); err != nil {
			sess.logger.Debug("write pump", "error", err, "sess", sess.id)
			// readPump also does this, but it could be waiting for an event handler to finish
			sess.SetConnected(false)
			sess.closeConn(websocket.CloseGoingAway, "write failed")

			break
		}
	}

	// The page doesn't know that it's been disconnected, don't make it wait
	for {
		select {
		case <-sess.GetContextInitial().Done():
			return
		case _, ok := <-sess.Send:
			if !ok {
				return
			}
		}
	}
}

func (sess *PageSession) write(messageType int, data []byte) error {
	sess.muWrite.Lock()
	defer sess.muWrite.Unlock()

	if err := sess.wsConn.SetWriteDeadline(time.Now().Add(writeWait)); err != nil {
		return err
	}

	return sess.wsConn.WriteMessage(messageType, data)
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
	sess.muSess.Unlock()
}
