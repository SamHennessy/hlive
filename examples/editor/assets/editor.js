// What HLive can't do, as the server doesn't know where the cursor is.

const isInput = (el) => el.matches && el.matches("textarea.input");

// The Tab key types a tab, instead of moving to the next field.
document.addEventListener("keydown", (evt) => {
    if (evt.key !== "Tab" || evt.shiftKey || evt.metaKey || evt.ctrlKey || evt.altKey || !isInput(evt.target)) {
        return;
    }

    evt.preventDefault();
    // Unlike setting the value, this keeps undo working and sends an input event
    document.execCommand("insertText", false, "\t");
});

// Keeps the cursor's line in view, moving the text by as little as possible like other editors. Left to itself a
// browser scrolls the cursor to the middle, which is a jump of half a page, and they don't all do it the same way.
document.addEventListener("keydown", (evt) => {
    const el = evt.target;

    if (!isInput(el)) {
        return;
    }

    const editor = el.closest(".editor");
    const before = {top: editor.scrollTop, start: el.selectionStart, end: el.selectionEnd, length: el.value.length};

    // After the key has done what it does, and before that's drawn
    requestAnimationFrame(() => {
        const moved = el.selectionStart !== before.start || el.selectionEnd !== before.end;

        if (!moved && el.value.length === before.length) {
            return;
        }

        const style = getComputedStyle(el);
        const lineHeight = parseFloat(style.lineHeight);
        // Keep the gap above the first line, and below the last
        const gap = parseFloat(style.paddingTop);
        const cursor = el.selectionDirection === "backward" ? el.selectionStart : el.selectionEnd;
        const top = gap + (el.value.slice(0, cursor).split("\n").length - 1) * lineHeight;

        if (top - gap < before.top) {
            editor.scrollTop = top - gap;
        } else if (top + lineHeight + gap > before.top + editor.clientHeight) {
            editor.scrollTop = top + lineHeight + gap - editor.clientHeight;
        } else {
            editor.scrollTop = before.top;
        }
    });
});

// A file that's just been opened starts with the cursor at its top. Left to itself a browser leaves the cursor where it
// was in the old text, or at the end, which can be far below what's shown.
hlive.afterMessage.set("editorOpened", function () {
    const done = new WeakMap();
    const fields = hlive.track("textarea.input[data-hlive-reset-field]");

    return function () {
        fields().forEach((el) => {
            const id = el.getAttribute("data-hlive-reset-field");

            if (done.get(el) === id) {
                return;
            }

            done.set(el, id);
            // Once HLive has put the new text in
            queueMicrotask(() => el.setSelectionRange(0, 0));
        });
    };
}());
