package hlive

import (
	"errors"
	"time"
)

// Public errors
var (
	ErrRenderElement = errors.New("attempted to render an unrecognised element")
)

// HLive special attributes
const (
	AttrID     = "hid"
	AttrOn     = "hon"
	AttrUpload = "data-hlive-upload"
	// AttrOwnElement is for a component that has to start with a new element in the browser. Without it a new component
	// can be given the element of the component it took the place of, which keeps what the user has done to that
	// element, like what they've typed into it and its undo history. The value isn't used.
	AttrOwnElement = "data-hlive-own-element"
	base10         = 10
	bit32          = 32
	bit64          = 64
)

// Defaults
const (
	HTML5DocType                      HTML = "<!doctype html>"
	WebSocketDisconnectTimeoutDefault      = time.Second * 5
	PageSessionLimitDefault                = 1000
	PageSessionGarbageCollectionTick       = time.Second
	WebSocketMaxMessageSizeDefault         = 32 * 1024 * 1024 // 32 MB
)

type CtxKey string

// Context keys
const (
	CtxRender          CtxKey = "render"
	CtxRenderComponent CtxKey = "render_comp"
	CtxDo              CtxKey = "do"
)

type DiffType string

// Diff types
const (
	DiffUpdate DiffType = "u"
	DiffCreate DiffType = "c"
	DiffDelete DiffType = "d"
	// DiffMove changes the position of a node among its siblings
	DiffMove DiffType = "m"
)

const (
	// Time allowed to write a message to the peer.
	writeWait = 10 * time.Second

	// Time allowed to read the next pong message from the peer.
	pongWait = 60 * time.Second

	// Send pings to peer with this period. Must be less than pongWait.
	pingPeriod = (pongWait * 9) / 10 //nolint:mnd

	// Time allowed for a browser that's reconnecting to say what it wants to resume
	resumeWait = 10 * time.Second
	// That message is small
	resumeMaxMessageSize = 1024

	// Total size of the messages to keep, for each session, in case the browser needs to reconnect
	outboxMaxSize = 1024 * 1024
	// Ask the browser what it's received after sending this much, so that we don't keep it for longer than we need to
	outboxCheckSize = 64 * 1024

	bytesPerKB = 1024

	// closeSessionGone is a WebSocket close code that tells the browser that its session can't be resumed, so it needs to
	// load the page again
	closeSessionGone = 4001
)
