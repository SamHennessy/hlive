package hlive

import (
	"context"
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

	pageFunc func() *Page
}

func (s *PageServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// WebSocket?
	sessID := r.URL.Query().Get("hlive")

	if sessID == "" {
		s.pageFunc().ServeHTTP(w, r)

		return
	}

	var sess *PageSession
	// New
	if sessID == "1" {
		var err error

		sess, err = s.Sessions.NewWithContext(r.Context())
		if err != nil {
			// Gave up waiting for room, most likely the browser has gone
			w.WriteHeader(http.StatusServiceUnavailable)

			return
		}

		sess.muSess.Lock()
		sess.page = s.pageFunc()
		sess.connectedAt = time.Now()
		sess.lastActive = sess.connectedAt
		sess.ctxInitial, sess.ctxInitialCancel = context.WithCancel(r.Context())
		sess.ctxPage, sess.ctxPageCancel = context.WithCancel(sess.ctxInitial)
		sess.muSess.Unlock()

		// A session can't be resumed, so once we're done with it make room for another
		defer s.Sessions.Delete(sess.GetID())
	} else { // Reconnect
		// TODO: need to rethink reconnect and double check my assumptions
		//sess = s.Sessions.Get(sessID)
		//
		//if sess != nil && sess.IsConnected() {
		//	LoggerDev.Error().Str("sessID", sessID).
		//		Msg("ws connect: is connected: connection blocked as an active connection exists")
		//
		//	w.WriteHeader(http.StatusNotFound)
		//
		//	return
		//}

		//if sess != nil {
		//
		//	//sess.GetInitialContextCancel()()
		//
		//	//sess.muSess.Lock()
		//
		//	//sess.ctxInitial, sess.ctxInitialCancel = context.WithCancel(r.Context())
		//	//sess.ctxPage, sess.ctxPageCancel = context.WithCancel(sess.ctxInitial)
		//
		//	//sess.muSess.Unlock()
		//}
	}

	// LoggerDev.Debug().Str("sessID", sessID).Bool("success", sess != nil).Msg("ws connect")

	if sess == nil {
		w.WriteHeader(http.StatusNotFound)

		return
	}

	hhash := r.URL.Query().Get("hhash")

	logger := sess.GetPage().logger
	logger.Debug("ws start", "sessionID", sessID, "hash", hhash)

	if sess.GetPage().cache != nil && hhash != "" && sessID == "1" {
		val, hit := sess.GetPage().cache.Get(hhash)

		b, ok := val.([]byte)
		if hit && ok {
			logger.Debug("cache get", "hit", hit, "hhash", hhash, "size", len(b)/1024)
			newTree := G()
			if err := msgpack.Unmarshal(b, newTree); err != nil {
				logger.Error("ServeHTTP: msgpack.Unmarshal", "error", err)
			} else {
				sess.GetPage().domBrowser = newTree
			}
		}
	}

	sess.muSess.Lock()

	var err error
	sess.wsConn, err = s.Upgrader.Upgrade(w, r, nil)
	if err != nil {
		sess.muSess.Unlock()
		// The upgrader has sent the response
		logger.Error("ws upgrade", "error", err)

		return
	}

	sess.connected = true
	sess.lastActive = time.Now()

	sess.muSess.Unlock()

	if !sess.start() {
		sess.closeConn(websocket.CloseGoingAway, "session ended")

		return
	}

	if s.MaxMessageSize > 0 {
		sess.wsConn.SetReadLimit(s.MaxMessageSize)
	}

	go sess.writePump()
	go sess.readPump()

	page, ctx := sess.GetPage(), sess.GetContextPage()

	err = page.serveWS(ctx, sess.GetID(), sess.Send, sess.Receive, func() {
		// Do this first as unmounting could be slow. It's too late for an HTTP status, the connection is now a WebSocket. The
		// browser will show that it's disconnected.
		if ctx.Err() == nil {
			sess.closeConn(websocket.CloseInternalServerErr, "session ended")
		} else {
			sess.closeConn(websocket.CloseGoingAway, "session ended")
		}

		s.Sessions.Delete(sess.GetID())
		sess.closePage(page, ctx)
	})
	if err != nil {
		logger.Error("ws serve", "error", err)
	}
}
