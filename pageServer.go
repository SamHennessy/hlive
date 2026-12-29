package hlive

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
	"github.com/vmihailenco/msgpack/v5"
)

func NewPageServer(pf func() *Page) *PageServer {
	return NewPageServerWithSessionStore(pf, NewPageSessionStore())
}

func NewPageServerWithSessionStore(pf func() *Page, sess *PageSessionStore) *PageServer {
	return &PageServer{
		pageFunc:       pf,
		Sessions:       sess,
		MaxMessageSize: WebSocketMaxMessageSizeDefault,
	}
}

type PageServer struct {
	Sessions *PageSessionStore
	Upgrader websocket.Upgrader
	// MaxMessageSize is the largest message, in bytes, that a browser can send. It's disconnected if it sends a larger one.
	// A file upload is a single message, so this also limits the size of those. Zero means there's no limit.
	MaxMessageSize int64
	// Compress makes pages, and the messages sent to the browser, much smaller. That's faster unless the network is very fast,
	// but uses more CPU and memory. Leave it off if something in front of the server already does this for pages, you can still
	// use Upgrader.EnableCompression for the messages.
	//
	// It's possible to work out a secret from the size of compressed data, if someone can also choose some of what's on the page
	// (see the BREACH and CRIME attacks). Don't use this for pages that have both.
	Compress bool

	pageFunc func() *Page
}

func (s *PageServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// WebSocket?
	flow := r.URL.Query().Get("hlive")

	if flow == "" {
		if s.Compress {
			var done func()
			w, done = compressResponse(w, r)

			defer done()
		}

		s.pageFunc().ServeHTTP(w, r)

		return
	}

	if flow == "1" {
		s.serveConnect(w, r)

		return
	}

	s.serveReconnect(w, r)
}

// serveConnect starts a new session.
func (s *PageServer) serveConnect(w http.ResponseWriter, r *http.Request) {
	sess, err := s.Sessions.NewWithContext(r.Context())
	if err != nil {
		// Gave up waiting for room, most likely the browser has gone
		w.WriteHeader(http.StatusServiceUnavailable)

		return
	}

	// Locked while making the page, so that the session isn't removed if that's slow
	sess.muSess.Lock()
	page := s.pageFunc()
	sess.page = page
	sess.connectedAt = time.Now()
	sess.lastActive = sess.connectedAt
	page.stats = sess.stats
	sess.stats.setPath(r.URL.Path)
	sess.stats.connectedAt.Store(sess.connectedAt.UnixNano())
	sess.stats.lastActive.Store(sess.connectedAt.UnixNano())
	sess.ctxInitial, sess.ctxInitialCancel = context.WithCancel(r.Context())
	sess.ctxPage, sess.ctxPageCancel = context.WithCancel(sess.ctxInitial) //nolint:gosec // ended by ctxInitialCancel
	sess.muSess.Unlock()

	// A session can't be resumed, so once we're done with it make room for another
	defer s.Sessions.Delete(sess.GetID())

	hhash := r.URL.Query().Get("hhash")

	logger := page.logger
	logger.Debug("ws start", "sess", sessionLogID(sess.GetID()), "hash", hhash)

	// If this isn't the page we're about to render then it will need to be replaced
	page.browserHash = hhash
	page.loadBrowserTree(hhash)

	ws, err := s.upgrade(w, r)
	if err != nil {
		// The upgrader has sent the response
		return
	}

	conn := newSessionConn(ws)

	sess.muSess.Lock()
	sess.conn = conn
	sess.connected = true
	sess.lastActive = time.Now()
	sess.stats.setState(SessionConnected)
	sess.stats.lastActive.Store(sess.lastActive.UnixNano())
	sess.muSess.Unlock()

	if !sess.start() {
		sess.closeConn(websocket.CloseGoingAway, "session ended")

		return
	}

	// Zero is no limit
	ws.SetReadLimit(max(s.MaxMessageSize, 0))

	go sess.writePump(conn)
	go sess.readPump(conn)

	ctx := sess.GetContextPage()

	err = page.serveWS(ctx, sess.GetID(), sess.Send, sess.Receive, func() {
		// Do this first as unmounting could be slow. It's too late for an HTTP status, the connection is now a WebSocket. The
		// browser will show that it's disconnected.
		if ctx.Err() == nil {
			sess.closeConn(websocket.CloseInternalServerErr, "session ended")
		} else {
			sess.closeConn(websocket.CloseGoingAway, "session ended")
		}

		s.Sessions.Delete(sess.GetID())
		sess.closePage(ctx, page)
	})
	if err != nil {
		logger.Error("ws serve", "error", err)
	}
}

// loadBrowserTree gets the tree that the browser's page was made from, if it's in the cache.
func (p *Page) loadBrowserTree(hhash string) {
	if p.cache == nil || hhash == "" {
		return
	}

	val, hit := p.cache.Get(hhash)

	b, ok := val.([]byte)
	if !hit || !ok {
		return
	}

	p.logger.Debug("cache get", "hit", hit, "hhash", hhash, "size", len(b)/bytesPerKB)

	tree := G()
	if err := msgpack.Unmarshal(b, tree); err != nil {
		p.logger.Error("ServeHTTP: msgpack.Unmarshal", "error", err)

		return
	}

	p.SetDOMBrowser(tree)
}

func (s *PageServer) upgrade(w http.ResponseWriter, r *http.Request) (*websocket.Conn, error) {
	// A copy, as other requests are using it
	upgrader := s.Upgrader
	upgrader.EnableCompression = upgrader.EnableCompression || s.Compress

	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		// All that the user sees is that the page can't connect. It's often a proxy that changes the host, or doesn't pass on
		// WebSockets.
		Logger.Warn("websocket refused", "error", err, "origin", r.Header.Get("Origin"), "host", r.Host)
	}

	return ws, err //nolint:wrapcheck
}

// serveReconnect continues a session using a new connection.
//
// The browser can't see the status of a failed request, so we always accept the connection and then say what's wrong.
func (s *PageServer) serveReconnect(w http.ResponseWriter, r *http.Request) {
	ws, err := s.upgrade(w, r)
	if err != nil {
		// The upgrader has sent the response
		return
	}

	// The ID is in a message, and not the URL, to keep it out of the logs
	var resume struct {
		ID       string `json:"id"`
		Received uint64 `json:"received"`
	}

	ws.SetReadLimit(resumeMaxMessageSize)

	if err := ws.SetReadDeadline(time.Now().Add(resumeWait)); err != nil {
		LoggerDev.Debug("ws reconnect: set read deadline", "error", err)
	}

	_, message, err := ws.ReadMessage()
	if err == nil {
		err = json.Unmarshal(message, &resume)
	}

	if err != nil {
		LoggerDev.Debug("ws reconnect: read", "error", err)
		closeWebSocket(LoggerDev, ws, websocket.CloseProtocolError, "invalid resume message")

		return
	}

	conn := newSessionConn(ws)

	sess := s.Sessions.Get(resume.ID)
	if sess == nil || !sess.resume(conn, resume.Received) {
		closeWebSocket(LoggerDev, ws, closeSessionGone, "session ended")

		return
	}

	ws.SetReadLimit(max(s.MaxMessageSize, 0))

	sess.readPump(conn)
}
