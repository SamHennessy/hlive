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

// When the cursor is moved out of view a browser scrolls it to the middle, which is a jump of half a page. Editors move
// the text by as little as they can, so that's what we change it to, before it's drawn.
document.addEventListener("keydown", (evt) => {
    const el = evt.target;

    if (!isInput(el)) {
        return;
    }

    const before = el.scrollTop;

    requestAnimationFrame(() => {
        if (el.scrollTop === before) {
            return;
        }

        const style = getComputedStyle(el);
        const lineHeight = parseFloat(style.lineHeight);
        const cursor = el.selectionDirection === "backward" ? el.selectionStart : el.selectionEnd;
        const top = parseFloat(style.paddingTop) + (el.value.slice(0, cursor).split("\n").length - 1) * lineHeight;

        if (top < before) {
            el.scrollTop = top;
        } else if (top + lineHeight > before + el.clientHeight) {
            el.scrollTop = top + lineHeight - el.clientHeight;
        } else {
            el.scrollTop = before;
        }
    });
});
