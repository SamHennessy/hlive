// The Tab key types a tab, instead of moving to the next field. It's the only thing here that HLive can't do, as the
// server doesn't know where the cursor is.
document.addEventListener("keydown", (evt) => {
    if (evt.key !== "Tab" || evt.shiftKey || evt.metaKey || evt.ctrlKey || evt.altKey || !evt.target.matches("textarea.input")) {
        return;
    }

    evt.preventDefault();
    // Unlike setting the value, this keeps undo working and sends an input event
    document.execCommand("insertText", false, "\t");
});
