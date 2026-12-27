// Gives HLive a WebSocket that is really a Wails stream.
import {WailsSocket} from "/wails/runtime.js";

const decoder = new TextDecoder();

window.WebSocket = function () {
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

    socket.onopen = () => conn.onopen?.({target: conn});
    socket.onmessage = (evt) => conn.onmessage?.({target: conn, data: decoder.decode(evt.data)});
    socket.onclose = (evt) => conn.onclose?.({target: conn, code: evt.code, reason: evt.reason, wasClean: evt.wasClean});

    return conn;
};

// HLive's own Wails support is for older versions of Wails, so have it use the socket instead
hlive.connectWails2 = hlive.connectWails3 = () => hlive.connect();
