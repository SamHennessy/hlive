// Gives HLive a WebSocket that is really a Wails stream.
import {WailsSocket} from "/wails/runtime.js";

const decoder = new TextDecoder();
const pageID = document.querySelector('meta[name="hlivewails-page"]').content;

const NativeWebSocket = window.WebSocket;

window.WebSocket = function (url, ...rest) {
    // Only HLive's connection is swapped. When Wails is serving browsers its streams are WebSockets themselves.
    if (!new URL(url, location.href).searchParams.has("hlive")) {
        return new NativeWebSocket(url, ...rest);
    }

    const socket = new WailsSocket("hlive");
    const conn = {
        onopen: null,
        onmessage: null,
        onclose: null,
        get readyState() {
            return socket.readyState;
        },
        send: (data) => socket.send(data),
        close: () => socket.close(),
    };

    socket.onopen = () => {
        // Which page this is, so the server can find it
        socket.send(pageID);
        conn.onopen?.({target: conn});
    };
    socket.onmessage = (evt) => conn.onmessage?.({target: conn, data: decoder.decode(evt.data)});
    // The server doesn't keep a page once its connection has gone, so get a new one
    socket.onclose = () => hlive.reload() || hlive.showDisconnected("failed");

    return conn;
};

// HLive's own Wails support is for older versions of Wails, so have it use the socket instead
hlive.connectWails2 = hlive.connectWails3 = () => hlive.connect();
