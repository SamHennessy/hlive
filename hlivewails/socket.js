// Gives HLive a WebSocket that is really a Wails stream, or Wails events where there aren't any streams.
import {Events, WailsSocket} from "/wails/runtime.js";

const decoder = new TextDecoder();
const pageMeta = document.querySelector('meta[name="hlivewails-page"]');
const pageID = pageMeta.content;

const NativeWebSocket = window.WebSocket;

// Android's web view hides the body of a request from the app, and a stream needs that
const useEvents = pageMeta.dataset.platform === "android";

// While the keyboard is up, iOS slides the page to show the field, and what's fixed to the top of it slides too. This is how
// far, for "top: var(--hlivewails-top, 0px)".
if (pageMeta.dataset.platform === "ios") {
    const update = () => document.documentElement.style.setProperty("--hlivewails-top", `${visualViewport.offsetTop}px`);

    visualViewport.addEventListener("scroll", update);
    visualViewport.addEventListener("resize", update);
}

// The page was loaded again while back.js had something in the history. What that was for has gone, so going back would do
// nothing. This is here because back.js isn't on the page until it's needed.
if (history.state?.hlivewailsBack) {
    history.back();
}

window.WebSocket = function (url, ...rest) {
    // Only HLive's connection is swapped. When Wails is serving browsers its streams are WebSockets themselves.
    if (!new URL(url, location.href).searchParams.has("hlive")) {
        return new NativeWebSocket(url, ...rest);
    }

    const conn = {
        onopen: null,
        onmessage: null,
        onclose: null,
    };

    const received = (data) => conn.onmessage?.({target: conn, data: decoder.decode(data)});
    // The server doesn't keep a page once its connection has gone, so get a new one
    const closed = () => hlive.reload() || hlive.showDisconnected("failed");

    if (useEvents) {
        connectEvents(conn, received, closed);
    } else {
        connectStream(conn, received, closed);
    }

    return conn;
};

function connectStream(conn, received, closed) {
    const socket = new WailsSocket("hlive");

    Object.defineProperty(conn, "readyState", {get: () => socket.readyState});
    conn.send = (data) => socket.send(data);
    conn.close = () => socket.close();

    socket.onopen = () => {
        // Which page this is, so the server can find it
        socket.send(pageID);
        conn.onopen?.({target: conn});
    };
    socket.onmessage = (evt) => received(evt.data);
    socket.onclose = closed;
}

// The other end of this is events.go, which says how it works
function connectEvents(conn, received, closed) {
    let sent = 0;
    let next = 0;
    // Messages that came before the one we need next
    const waiting = new Map();

    const emit = (data) => Events.Emit("hlivewails:up", {page: pageID, seq: sent++, data}).catch(shut);

    function shut() {
        if (conn.readyState === NativeWebSocket.CLOSED) {
            return;
        }

        conn.readyState = NativeWebSocket.CLOSED;
        off();
        closed();
    }

    const off = Events.On("hlivewails:down", ({data: message}) => {
        if (message.page !== pageID) {
            return;
        }

        if (message.closed) {
            shut();

            return;
        }

        waiting.set(message.seq, fromBase64(message.data ?? ""));

        while (waiting.has(next)) {
            const data = waiting.get(next);
            waiting.delete(next++);
            received(data);
        }
    });

    // A file is a Blob, or an ArrayBuffer, and reading that takes a moment. Later messages have to wait for it.
    let last = Promise.resolve();

    conn.readyState = NativeWebSocket.CONNECTING;
    conn.close = shut;
    conn.send = (data) => {
        last = last.then(async () => emit(toBase64(new Uint8Array(await new Blob([data]).arrayBuffer())))).catch(shut);
    };

    emit("").then(() => {
        if (conn.readyState === NativeWebSocket.CONNECTING) {
            conn.readyState = NativeWebSocket.OPEN;
            conn.onopen?.({target: conn});
        }
    });
}

function toBase64(bytes) {
    let text = "";

    // There's a limit to how many arguments a function can have
    for (let i = 0; i < bytes.length; i += 0x8000) {
        text += String.fromCharCode(...bytes.subarray(i, i + 0x8000));
    }

    return btoa(text);
}

function fromBase64(text) {
    return Uint8Array.from(atob(text), (c) => c.charCodeAt(0));
}
