let hlive = {
    debug: false,
    // Number of times to try to reconnect, each time that we're disconnected
    reconnectLimit: Infinity,
    reconnectCount: 0,
    // How long to wait before each try, in milliseconds. The last one is repeated.
    reconnectDelays: [0, 500, 1000, 2000, 5000],
    // Shown to the user when we're disconnected
    text: {
        reconnecting: "Reconnecting…",
        failed: "You've been disconnected.",
        reload: "Reload the page",
    },
    conn: null,
    initSyncDone: false,
    // The page is up to date, and the server is ready for events
    ready: false,
    // It's 1 until we have a session. This is all that's needed to resume it, so keep it out of URLs and logs.
    sessID: 1,

    resuming: false,
    // Number of messages. Both sides count them, to know what was lost when we're disconnected.
    received: 0,
    sentCount: 0,
    // The last messages we sent, in case they need to be sent again
    sent: [],
    // Values that the server has set for fields, the user may have changed them since
    values: new WeakMap(),
    // Every element needs its event handlers set. It's slow to look for them all, so that's only done for a whole page.
    bindingsChanged: true,
    // The elements that are new, or have new event bindings. Only these, and what's inside them, are looked at.
    newBindings: [],
    // What's been changed since afterMessage was last called, for hlive.track. The elements that were added, and those that
    // had an attribute changed.
    addedElements: [],
    changedElements: [],
    // Everything could have changed
    changedAll: true,
    connectTimer: null,
    savedFields: null,
    reconnectTimer: null,
    coverTimer: null,

    afterMessage: new Map(),
    beforeRemoveEventHandlers: new Map(),
    afterRemoveEventHandlers: new Map(),
    beforeSendEvent: new Map(),
    beforeProcessMessage: new Map(),
};

hlive.msgPart = {
    Type: 0,
}

hlive.diffParts = {
    DiffType: 1, Root: 2, Path: 3, ContentType: 4, Content: 5,
}

// Split a message into at most count parts. The last part is the content, which can have a | in it.
hlive.splitMsg = (msg, count) => {
    const parts = msg.split("|", count - 1);

    let start = parts.length;
    for (let i = 0; i < parts.length; i++) {
        start += parts[i].length;
    }

    if (parts.length === count - 1 && start <= msg.length) {
        parts.push(msg.substring(start));
    }

    return parts;
}

// The content of a message has its line breaks and backslashes escaped, as a line break ends a message
hlive.msgContent = (str) => {
    if (str.indexOf("\\") === -1) {
        return str;
    }

    // What's between two escaped backslashes can only have escaped line breaks in it
    return str.split("\\\\").map((part) => part.replaceAll("\\n", "\n")).join("\\");
}

hlive.eventHandler = (e) => {
    if (!e.currentTarget || !e.currentTarget.getAttribute) {
        return
    }

    const pairs = e.currentTarget.getAttribute("hon").split(",");
    for (let i = 0; i < pairs.length; i++) {
        const parts = pairs[i].split("|");
        if (parts[1].toLowerCase() === e.type.toLowerCase()) {
            hlive.eventHandlerHelper(e, parts[0], false);
        }
    }
}

hlive.removeEventHandlers = (el) => {
    hlive.beforeRemoveEventHandlers.forEach(function (fn) {
        fn(el);
    })

    hlive.removeHLiveEventHandlers(el);

    hlive.afterRemoveEventHandlers.forEach(function (fn) {
        fn(el);
    })
}

hlive.removeHLiveEventHandlers = (el) => {
    if (!el.getAttribute) {
        return;
    }

    const val = el.getAttribute("hon");

    if (val === null || val === "") {
        return;
    }

    const pairs = val.split(",");
    for (let i = 0; i < pairs.length; i++) {
        const parts = pairs[i].split("|");
        el.removeEventListener(parts[1].toLowerCase(), hlive.eventHandler);
    }
}

hlive.eventHandlerHelper = (e, handlerID, isInitial) => {
    const el = e.currentTarget;

    let msg = {
        t: "e", i: handlerID,
    };

    let d = {};
    if (el.value !== undefined) {
        d.value = String(el.value);
        if (isInitial) {
            d.init = "true";
        }
    }

    if (el.selected) {
        msg.s = true;
    }

    if (el.checked) {
        msg.s = true;
    }

    if (el.selectedOptions && el.selectedOptions.length !== 0) {
        msg.vm = [];
        for (let i = 0; i < el.selectedOptions.length; i++) {
            const opt = el.selectedOptions[i]
            msg.vm.push(opt.value || opt.text);
        }
    }

    if (e.key !== undefined) {
        d.key = e.key;
        d.charCode = String(e.charCode);
        d.keyCode = String(e.keyCode);
        d.code = e.code;
        if (e.repeat) {
            d.repeat = "true";
        }
    }

    ["shiftKey", "altKey", "ctrlKey", "metaKey"].forEach((name) => {
        if (e[name]) {
            d[name] = "true";
        }
    });

    // This includes pointer, wheel, and drag events
    if (e instanceof MouseEvent) {
        const box = el.getBoundingClientRect();
        msg.mouse = {
            button: e.button,
            buttons: e.buttons,
            clientX: Math.round(e.clientX),
            clientY: Math.round(e.clientY),
            offsetX: Math.round(e.clientX - box.left),
            offsetY: Math.round(e.clientY - box.top),
            pointerType: e.pointerType || "",
        };
    }

    if (d.length !== 0) {
        msg.d = d;
    }

    // File
    if (el.files) {
        // No files
        msg.file = {
            "name": "", "size": 0, "type": "", "index": 0, "total": 0,
        };
        // Single file
        if (el.files.length === 1) {
            msg.file = {
                "name": el.files[0].name, "size": el.files[0].size, "type": el.files[0].type, "index": 0, "total": 1,
            };
        }
        // Multiple files
        // Need to send multiple messages
        if (el.files.length > 1) {
            for (let i = 0; i < el.files.length; i++) {
                msg.file = {
                    "name": el.files[i].name,
                    "size": el.files[i].size,
                    "type": el.files[i].type,
                    "index": i,
                    "total": el.files.length,
                };

                hlive.sendMsg(msg);
            }

            return
        }
    }

    hlive.beforeSendEvent.forEach(function (fn) {
        msg = fn(e, msg);
    });

    hlive.sendMsg(msg);
}

hlive.sendMsg = (msg) => {
    queueMicrotask(function () {
        hlive.send(JSON.stringify(msg));
    });
}

const sentLimit = 100;

// If we're disconnected then it's sent when we reconnect
hlive.send = (data) => {
    hlive.sentCount++;
    hlive.sent.push(data);
    if (hlive.sent.length > sentLimit) {
        hlive.sent.shift();
    }

    // https://developer.mozilla.org/en-US/docs/Web/API/WebSocket/readyState
    if (hlive.conn && hlive.conn.readyState === 1 && !hlive.resuming) {
        hlive.conn.send(data);
    }
}

// Send what the server doesn't have
hlive.sendMissed = (serverReceived) => {
    const missed = Math.min(Math.max(hlive.sentCount - serverReceived, 0), hlive.sent.length);

    hlive.sent = missed === 0 ? [] : hlive.sent.slice(-missed);
    // If there was too much to keep then we have to carry on from what the server has
    hlive.sentCount = serverReceived + missed;
    hlive.sent.forEach((data) => hlive.conn.send(data));
}

hlive.log = (message) => {
    if (hlive.debug) {
        console.log(message);
    }

    if (hlive.conn && hlive.conn.readyState === 1) {
        let msg = {
            t: "l", d: {m: message},
        };
        hlive.sendMsg(msg);
    }
}

hlive.setEventHandlers = () => {
    // Adding the same handler again does nothing
    const set = (el) => {
        const pairs = el.getAttribute("hon").split(",");
        for (let i = 0; i < pairs.length; i++) {
            const parts = pairs[i].split("|");
            el.addEventListener(parts[1].toLowerCase(), hlive.eventHandler);
        }
    };

    const changed = hlive.newBindings;
    hlive.newBindings = [];

    if (hlive.bindingsChanged) {
        hlive.bindingsChanged = false;
        document.querySelectorAll("[hon]").forEach(set);

        return;
    }

    changed.forEach((el) => {
        if (!el.isConnected) {
            return;
        }

        if (el.hasAttribute("hon")) {
            set(el);
        }

        el.querySelectorAll("[hon]").forEach(set);
    });
}

// Keeps a list of the elements that match a selector, without looking through the whole document after every message.
// It returns a function that gives the current list, in document order. Call that once from an afterMessage function.
//
// The selector can only be about the element's own attributes, like "[data-example]", as that's all that's checked when an
// element changes.
hlive.track = (selector) => {
    let found = new Set();
    let first = true;

    return () => {
        if (first || hlive.changedAll) {
            first = false;
            found = new Set(document.querySelectorAll(selector));

            return [...found];
        }

        const before = found.size;

        hlive.addedElements.forEach((el) => {
            if (el.matches(selector)) {
                found.add(el);
            }

            el.querySelectorAll(selector).forEach((kid) => found.add(kid));
        });

        hlive.changedElements.forEach((el) => {
            if (el.matches(selector)) {
                found.add(el);
            }
        });

        // Removed from the page, or no longer matches
        found.forEach((el) => {
            if (!el.isConnected || !el.matches(selector)) {
                found.delete(el);
            }
        });

        const list = [...found];

        // New ones are at the end, wherever they are in the document
        if (found.size > 1 && found.size !== before) {
            list.sort((a, b) => a.compareDocumentPosition(b) & Node.DOCUMENT_POSITION_FOLLOWING ? -1 : 1);
            found = new Set(list);
        }

        return list;
    };
}

// An element that was added
hlive.elementAdded = (node) => {
    if (node && node.nodeType === Node.ELEMENT_NODE) {
        hlive.addedElements.push(node);
        hlive.newBindings.push(node);
    }
}

// An element that has new event bindings
hlive.bindingsFor = (node) => {
    if (node && node.nodeType === Node.ELEMENT_NODE) {
        hlive.newBindings.push(node);
    }
}

// Sync Initial Input Values
// Looks at the current value of the input and if needed triggers events to sync that value to the backend
hlive.initSync = () => {
    document.querySelectorAll("[hon]").forEach(function (el) {
        // Radio
        const elType = el.getAttribute("type");

        if (elType === "radio" || elType === "checkbox") {
            // No sync needed
            if (el.checked === el.hasAttribute("checked")) {
                return;
            }
        } else if (elType === "select") {
            let hit = false;
            for (let i = 0; i < el.selectedOptions.length; i++) {
                if (el.selectedOptions[i].selected && el.hasAttribute("checked") === false) {
                    hit = true;
                    break;
                }
            }
            // No sync needed
            if (hit === false) {
                return;
            }
        } else {
            // How'd this happen :)
            if (el.value === undefined) {
                return;
            }
            // At default
            const aV = el.getAttribute("value")
            // Empty
            if (aV === null && el.value === "") {
                return;
            }
            // Match
            if (aV === el.value) {
                return;
            }
        }

        const pairs = el.getAttribute("hon").split(",");
        for (let i = 0; i < pairs.length; i++) {
            const parts = pairs[i].split("|");
            const name = parts[1].toLowerCase();

            if (name === "keyup" || name === "keydown" || name === "keypress" || name === "input" || name === "change") {
                const evt = {
                    currentTarget: el
                }

                hlive.eventHandlerHelper(evt, parts[0], true);
            }
        }
    });
}

// Fields that the user has changed, by what we'll use to find them again. Leaves out anything that shouldn't be stored.
hlive.changedFields = () => {
    const changed = {};

    hlive.eachField((el, key) => {
        const secret = el.type === "password" || /^(off|cc-|one-time-code|.*password)/.test(el.autocomplete);

        if (!secret && !hlive.fieldAtDefault(el)) {
            changed[key] = hlive.fieldValue(el);
        }
    });

    return changed;
}

// Put them back, unless the user has already changed them again
hlive.restoreFields = (changed) => {
    hlive.eachField((el, key) => {
        if (!(key in changed) || !hlive.fieldAtDefault(el)) {
            return;
        }

        if (el.type === "checkbox" || el.type === "radio") {
            el.checked = changed[key];
        } else if (el.options) {
            [...el.options].forEach((opt) => opt.selected = changed[key].includes(opt.value));
        } else {
            el.value = changed[key];
        }

        delete changed[key];
    });
}

hlive.eachField = (fn) => {
    const seen = {};

    document.querySelectorAll("input, textarea, select").forEach((el) => {
        if (["hidden", "file", "button", "submit", "reset", "image"].includes(el.type) || (!el.id && !el.name)) {
            return;
        }

        const isChoice = el.type === "checkbox" || el.type === "radio";
        const key = [el.type, el.id, el.name, isChoice ? el.value : ""].join("|");
        seen[key] = (seen[key] || 0) + 1;

        fn(el, key + "|" + seen[key]);
    });
}

hlive.fieldValue = (el) => {
    if (el.type === "checkbox" || el.type === "radio") {
        return el.checked;
    }

    return el.options ? [...el.selectedOptions].map((opt) => opt.value) : el.value;
}

hlive.fieldAtDefault = (el) => {
    if (el.type === "checkbox" || el.type === "radio") {
        return el.checked === el.defaultChecked;
    }

    if (el.options) {
        const options = [...el.options];
        // The browser selects the first one if there's no default
        const isDefault = (opt, i) => options.some((o) => o.defaultSelected) ? opt.defaultSelected : !el.multiple && i === 0;

        return options.every((opt, i) => opt.selected === isDefault(opt, i));
    }

    return el.value === el.defaultValue;
}

const fieldsKey = "hlive-fields";

// What was saved before we loaded the page again
hlive.loadFields = () => {
    try {
        const saved = JSON.parse(sessionStorage.getItem(fieldsKey));
        sessionStorage.removeItem(fieldsKey);

        if (saved && saved.url === window.location.href) {
            hlive.savedFields = saved.fields;
        }
    } catch (e) {
        // Can be turned off by the user
    }
}

hlive.uploads = hlive.track("[data-hlive-upload]");

hlive.postMessage = () => {
    // The HTML has event bindings in it, but values could be about to change
    if (!hlive.ready) {
        return;
    }

    if (hlive.bindingsChanged || hlive.newBindings.length !== 0) {
        hlive.setEventHandlers();
    }

    // Before the sync, so that the server gets them
    if (hlive.savedFields && !hlive.initSyncDone) {
        hlive.restoreFields(hlive.savedFields);
    }

    if (!hlive.initSyncDone && document.querySelectorAll("[hon]").length !== 0) {
        hlive.initSyncDone = true;
        hlive.initSync();
    }

    // Start file upload
    hlive.uploads().forEach(function (el) {
        const ids = hlive.getEventHandlerIDs(el);

        if (!ids["upload"]) {
            return
        }

        if (el.files.length !== 0) {
            let i = 0;
            const file = el.files[0];

            const fileMeta = {
                "name": file.name, "size": file.size, "type": file.type, "index": i, "total": el.files.length,
            };

            let msg = {
                t: "e", file: fileMeta,
            };

            queueMicrotask(function () {
                for (let j = 0; j < ids["upload"].length; j++) {
                    msg.i = ids["upload"][j];

                    hlive.send(new Blob([JSON.stringify(msg) + "\n\n", el.files[i]], {type: el.files[i].type}));
                }
            });
        }
    });

    hlive.afterMessage.forEach(function (fn) {
        fn();
    })

    hlive.addedElements = [];
    hlive.changedElements = [];
    hlive.changedAll = false;
}

hlive.getEventHandlerIDs = (el) => {
    let map = {};

    if (el.getAttribute && el.getAttribute("hon") !== null) {
        const pairs = el.getAttribute("hon").split(",");
        for (let i = 0; i < pairs.length; i++) {
            const parts = pairs[i].split("|");
            const eventName = parts[1].toLowerCase();
            const eventID = parts[0];

            if (!map[eventName]) {
                map[eventName] = [eventID];
            } else {
                map[eventName].push(eventID);
            }
        }
    }

    return map;
}

// Components by ID, only kept while we process a message
hlive.roots = new Map();

// Searching the page is slow, and a message can have thousands of changes
hlive.findRoot = (id) => {
    let el = hlive.roots.get(id);
    if (!el || !el.isConnected || el.getAttribute("hid") !== id) {
        el = document.querySelector('[hid="' + id + '"]');
        hlive.roots.set(id, el);
    }

    return el;
}

// Takes the parts of a diff message, see hlive.splitMsg
hlive.findDiffTarget = (parts) => {
    let target = document;
    if (parts[hlive.diffParts.Root] !== "doc") {
        target = hlive.findRoot(parts[hlive.diffParts.Root]);
    }

    if (!target) {
        hlive.log("root element not found: " + parts[hlive.diffParts.Root]);
        return null
    }

    const path = parts[hlive.diffParts.Path].split(">");

    for (let j = 0; j < path.length; j++) {
        // Doesn't exist
        if (parts[1] === "c" && (parts[4] === "h" || parts[4] === "t") && j === path.length - 1) {
            continue;
        }

        // Happens when we start the path for a new component
        if (path[j] === "") {
            continue;
        }

        // Skip and child nodes found above the head.
        // Often added by browser plugins
        if (target.tagName !== undefined && target.tagName === "HTML") {
            for (let i = 0; i < target.childNodes.length; i++) {
                if (target.childNodes[i].tagName === undefined || target.childNodes[i].tagName !== "HEAD") {
                    path[j]++
                } else {
                    break;
                }
            }
        }

        if (path[j] >= target.childNodes.length) {
            hlive.log("child not found at section : " + j + " : for: " + parts.join("|"));

            target = null;
            break;
        }

        target = target.childNodes[path[j]];
    }

    return target;
}

// Move a node to a different position in the same parent
hlive.moveNode = (el, from, to) => {
    const parent = el.parentNode;
    // Our own position is counted until we've moved
    const before = parent.childNodes[to > from ? to + 1 : to] || null;

    // Keeps focus, animations, iframes, etc.
    if (parent.moveBefore) {
        parent.moveBefore(el, before);

        return;
    }

    const active = document.activeElement;
    const hasFocus = el.contains(active);
    // These are null, or missing, when it's not a text input
    const start = hasFocus ? active.selectionStart : null;
    const end = hasFocus ? active.selectionEnd : null;

    parent.insertBefore(el, before);

    if (hasFocus) {
        active.focus({preventScroll: true});

        if (typeof start === "number") {
            active.setSelectionRange(start, end);
        }
    }
}

// The server has a different page to us, use that one. Our scripts have already been run, so if those are different then we
// have to load the page again.
hlive.replacePage = (html) => {
    const next = new DOMParser().parseFromString(html, "text/html");
    const scripts = (doc) => [...doc.querySelectorAll("script")].map((el) => el.src + el.text).join();

    if (scripts(document) !== scripts(next) && hlive.reload()) {
        return;
    }

    const changed = hlive.changedFields();

    hlive.bindingsChanged = true;
    hlive.changedAll = true;

    ["documentElement", "head", "body"].forEach((name) => {
        const from = next[name];
        const to = document[name];

        [...to.attributes].forEach((attr) => {
            if (!from.hasAttribute(attr.name)) {
                to.removeAttribute(attr.name);
            }
        });
        [...from.attributes].forEach((attr) => to.setAttribute(attr.name, attr.value));

        if (to !== document.documentElement) {
            to.replaceChildren(...from.childNodes);
        }
    });

    hlive.restoreFields(changed);
}

// The attribute is only the default, the browser ignores it once the user has changed the field
hlive.setChoice = (el, attrName, on) => {
    if ((attrName === "checked" || attrName === "selected") && attrName in el) {
        el[attrName] = on;
    }
}

hlive.processMsg = (evt) => {
    let messages = evt.data.split('\n');
    hlive.roots.clear();

    for (let i = 0; i < messages.length; i++) {
        let msg = messages[i];

        if (msg === "") {
            continue;
        }

        hlive.beforeProcessMessage.forEach(function (fn) {
            msg = fn(msg);
        })

        if (msg === "") {
            continue;
        }

        const parts = hlive.splitMsg(msg, 6);

        // DOM Diffs
        if (parts[hlive.msgPart.Type] === "d") {
            if (parts.length !== 6) {
                hlive.log("invalid diff message format");
                continue;
            }

            const target = hlive.findDiffTarget(parts);

            if (target === null) {
                return;
            }

            const path = parts[hlive.diffParts.Path].split(">");

            // Text
            if (parts[hlive.diffParts.ContentType] === "t") {
                if (parts[hlive.diffParts.DiffType] === "c") {
                    let element = document.createTextNode(hlive.msgContent(parts[hlive.diffParts.Content]));

                    const index = path[path.length - 1];
                    if (index < target.childNodes.length) {
                        target.insertBefore(element.cloneNode(true), target.childNodes[index]);
                    } else {
                        target.appendChild(element.cloneNode(true));
                    }
                } else {
                    target.textContent = hlive.msgContent(parts[hlive.diffParts.Content]);
                }
            }

            // Tag / HTML
            if (parts[hlive.diffParts.DiffType] === "c" && parts[hlive.diffParts.ContentType] === "h") {
                // Only a single root element is allowed
                let template = document.createElement('template');
                template.innerHTML = hlive.msgContent(parts[hlive.diffParts.Content]);

                exJS(template.content);

                const node = template.content.firstChild;
                const index = path[path.length - 1];
                if (index < target.childNodes.length) {
                    target.insertBefore(node, target.childNodes[index]);
                } else {
                    target.appendChild(node);
                }

                hlive.elementAdded(node);
            } else if (parts[hlive.diffParts.DiffType] === "u" && parts[hlive.diffParts.ContentType] === "h") {
                let template = document.createElement('template');
                template.innerHTML = hlive.msgContent(parts[hlive.diffParts.Content]);
                // Keep a node when the new HTML is empty, so the position of its siblings doesn't change
                const node = template.content.firstChild || document.createTextNode("");
                target.replaceWith(node);
                hlive.elementAdded(node);
            }

            // Attributes
            if (parts[hlive.diffParts.ContentType] === "a") {
                const attrData = hlive.msgContent(parts[hlive.diffParts.Content]);

                // We strictly control this Attribute data format
                const index = attrData.indexOf("=");
                const attrName = attrData.substring(0, index).trim();
                const attrValue = attrData.substring(index + 2, attrData.length - 1);

                hlive.changedElements.push(target);

                if (parts[hlive.diffParts.DiffType] === "c" || parts[hlive.diffParts.DiffType] === "u") {
                    if (attrName === "hon") {
                        if (parts[hlive.diffParts.DiffType] === "u") {
                            // They'll be set again if only some were removed
                            hlive.removeEventHandlers(target);
                        }

                        hlive.bindingsFor(target);
                    }

                    if (attrName === "value") {
                        hlive.values.set(target, attrValue);

                        if (target === document.activeElement && attrValue !== "") {
                            // Don't update when someone is typing
                        } else {
                            target.value = attrValue;
                        }
                    } else {
                        target.setAttribute(attrName, attrValue);
                        hlive.setChoice(target, attrName, true);
                        if (attrName === "hid") {
                            hlive.roots.set(attrValue, target);
                        }
                    }
                } else if (parts[hlive.diffParts.DiffType] === "d") {
                    if (attrName === "hon") {
                        hlive.removeEventHandlers(target);
                    }

                    target.removeAttribute(attrName);
                    hlive.setChoice(target, attrName, false);

                    if (attrName === "value") {
                        hlive.values.delete(target);
                    }
                }
            }

            // Move
            if (parts[hlive.diffParts.DiffType] === "m") {
                hlive.moveNode(target, Number(path[path.length - 1]), Number(hlive.msgContent(parts[hlive.diffParts.Content])));
            }

            // Generic delete
            if (parts[hlive.diffParts.DiffType] === "d" && parts[hlive.diffParts.ContentType] !== "a") {
                hlive.removeEventHandlers(target);
                target.remove();
            }
            // Sessions
        } else if (parts[hlive.msgPart.Type] === "s") {
            if (parts.length === 3 && parts[1] === "id") {
                hlive.sessID = parts[2];
            } else if (parts.length >= 3 && parts[1] === "page") {
                hlive.replacePage(hlive.msgContent(parts.slice(2).join("|")));
            } else if (parts[1] === "ready") {
                hlive.ready = true;
            }
        }
    }
}

hlive.onopen = (evt) => {
    if (evt.target !== hlive.conn) {
        return;
    }

    if (hlive.sessID !== 1) {
        // The server will answer with what it has received, or close the connection if we need to start again
        hlive.conn.send(JSON.stringify({id: hlive.sessID, received: hlive.received}));

        return;
    }

    hlive.connected();
    hlive.sendMissed(0);
    hlive.log("con: open");
}

hlive.onmessage = (evt) => {
    if (evt.target !== hlive.conn) {
        return;
    }

    // About the connection, not part of the session, so they aren't counted
    if (typeof evt.data === "string" && evt.data.startsWith("r|")) {
        const parts = evt.data.split("|");

        if (parts[1] === "ok") {
            hlive.resuming = false;
            hlive.connected();
            hlive.sendMissed(Number(parts[2]));
            hlive.log("con: resumed");
        }

        return;
    }

    hlive.received++;
    hlive.processMsg(evt);
    hlive.postMessage();
}

// WebSocket close codes
const closeTooBig = 1009, closeServerError = 1011, closeSessionGone = 4001;

hlive.onclose = (evt) => {
    if (evt.target !== hlive.conn) {
        return;
    }

    if (hlive.debug) {
        console.log("con: closed: " + evt.reason + " (" + evt.code + ") Clean: " + evt.wasClean);
    }

    if (evt.code === closeSessionGone) {
        if (!hlive.reload()) {
            hlive.showDisconnected("failed");
        }

        return;
    }

    // It would only happen again
    const final = evt.code === closeTooBig || evt.code === closeServerError;

    if (final || hlive.reconnectCount >= hlive.reconnectLimit) {
        hlive.showDisconnected("failed");

        return;
    }

    const delays = hlive.reconnectDelays;
    const delay = delays[Math.min(hlive.reconnectCount, delays.length - 1)];

    // Start again if we never got anything, the page hasn't changed
    hlive.resuming = hlive.sessID !== 1;
    hlive.reconnectCount++;
    // Not all at the same time, after a server has been restarted
    hlive.reconnectTimer = setTimeout(hlive.reconnect, delay * (0.5 + Math.random() / 2));

    // Most of the time we'll reconnect before anyone notices
    if (document.getElementById("hlive-disconnected")) {
        hlive.showDisconnected("reconnecting");
    } else if (hlive.coverTimer === null) {
        hlive.coverTimer = setTimeout(() => hlive.showDisconnected("reconnecting"), 500);
    }
}

hlive.reconnect = () => {
    clearTimeout(hlive.reconnectTimer);
    hlive.reconnectTimer = null;
    hlive.connect();
}

// Don't wait if there's a good chance that it will work now
const reconnectNow = () => {
    if (hlive.reconnectTimer !== null && document.visibilityState === "visible") {
        hlive.reconnect();
    }
}

window.addEventListener("online", reconnectNow);
document.addEventListener("visibilitychange", reconnectNow);

hlive.connected = () => {
    clearTimeout(hlive.connectTimer);
    clearTimeout(hlive.coverTimer);
    hlive.coverTimer = null;
    hlive.reconnectCount = 0;

    const cover = document.getElementById("hlive-disconnected");
    if (cover) {
        cover.remove();
    }
}

// Covers the page, state is "reconnecting" or "failed". Use the ID and data-state to change how it looks.
hlive.showDisconnected = (state) => {
    clearTimeout(hlive.coverTimer);

    let cover = document.getElementById("hlive-disconnected");
    if (!cover) {
        cover = document.createElement("div");
        cover.id = "hlive-disconnected";
        cover.setAttribute("role", "status");
        cover.setAttribute("style", "position:fixed;top:0;left:0;z-index:1000;width:100%;height:100%;display:flex;"
            + "align-items:center;justify-content:center;background:rgba(0,0,0,0.4)");
        document.body.appendChild(cover);
    }

    const box = document.createElement("div");
    box.setAttribute("style", "padding:1em 1.5em;border-radius:0.5em;background:#fff;color:#222;font:16px sans-serif");
    box.append(hlive.text[state]);

    // Give them a way out if it's taking a long time
    if (state === "failed" || hlive.reconnectCount > 5) {
        const button = document.createElement("button");
        button.type = "button";
        button.setAttribute("style", "margin-left:1em");
        button.append(hlive.text.reload);
        button.addEventListener("click", () => window.location.reload());
        box.append(button);
    }

    cover.dataset.state = state;
    cover.replaceChildren(box);
}

// Load the page again, keeping what the user has typed. It returns false if we've only just done this, as it isn't helping.
hlive.reload = () => {
    const key = "hlive-reloaded", now = Date.now();

    try {
        if (now - Number(sessionStorage.getItem(key)) < 10000) {
            return false;
        }

        sessionStorage.setItem(key, String(now));
        sessionStorage.setItem(fieldsKey, JSON.stringify({url: window.location.href, fields: hlive.changedFields()}));
    } catch (e) {
        // Can be turned off by the user, and without it we can't tell
        return false;
    }

    window.location.reload();

    return true;
}

hlive.connect = () => {
    let ws = "ws";
    if (location.protocol === 'https:') {
        ws = "wss";
    }

    // Add Session ID to query params
    let q = window.location.search;
    if (q === "") {
        q = "?";
    } else {
        q += "&";
    }
    q += "hlive=" + (hlive.sessID === 1 ? "1" : "resume");

    const hhash = document.documentElement.getAttribute("data-hlive-hash")
    if (hhash != null) {
        if (q === "") {
            q = "?";
        } else {
            q += "&";
        }
        q += "hhash=" + hhash;
    }

    hlive.conn = new WebSocket(ws + "://" + window.location.host + window.location.pathname + q);
    hlive.conn.onopen = hlive.onopen;
    hlive.conn.onmessage = hlive.onmessage;
    hlive.conn.onclose = hlive.onclose;

    // It can take minutes to fail when there's no network
    if (hlive.reconnectCount > 0) {
        const conn = hlive.conn;
        clearTimeout(hlive.connectTimer);
        hlive.connectTimer = setTimeout(() => conn.close(), 10000);
    }
}

hlive.connectWails2 = () => {
    hlive.conn = {
        readyState: 1,
        send: function (msg) {
            runtime.EventsEmit("out", msg);
        }
    };

    runtime.EventsOn("in", function(evt){
        hlive.processMsg({"data":evt});
        hlive.postMessage();
    })

    runtime.EventsEmit("connect", true);
}

hlive.connectWails3 = () => {
    hlive.conn = {
        readyState: 1,
        send: function (msg) {
            console.log("send", msg);
            window.wails.Events.Emit({"name": "out", "data":msg, "sender": hlive.sessID.toString()});
        }
    };

    window.wails.Events.Emit({"name": "connect", "data":true, "sender": hlive.sessID.toString()});
}

document.addEventListener("DOMContentLoaded", function (evt) {
    hlive.loadFields();

    if (window.runtime !== undefined) {
        hlive.connectWails2()
    } else if (window.wails !== undefined) {
        hlive.connectWails3()
    } else if (window["WebSocket"]) {
        hlive.log("init");
        hlive.connect();
    } else {
        alert("Your browser does not support WebSockets");
    }
});

// Chrome and Safari can restore a page from the back/forward cache with its
// JavaScript state intact but its WebSocket closed. A session can't be resumed,
// and the server can't know what the old DOM looks like, so load a fresh page.
window.addEventListener("pageshow", function (evt) {
    if (evt.persisted) {
        window.location.reload();
    }
});

// Execute Script Elements
// https://stackoverflow.com/a/69190644/1269893
const exJS = (containerElement) => {
    Array.from(containerElement.querySelectorAll("script")).forEach((el) => {
        const clone = document.createElement("script");

        Array.from(el.attributes).forEach((attr) => {
            clone.setAttribute(attr.name, attr.value);
        });

        clone.text = el.text;

        el.parentNode.replaceChild(clone, el);
    });
}
