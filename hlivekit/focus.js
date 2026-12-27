// Give focus
// Register plugin
if (hlive.afterMessage.get("hfocus") === undefined) {
    const focused = hlive.track("[data-hlive-focus]");

    hlive.afterMessage.set("hfocus", function () {
        focused().forEach(function (el) {
            el.focus();
            if (el.selectionStart !== undefined) {
                setTimeout(function () {
                    el.selectionStart = el.selectionEnd = 10000;
                }, 0);
            }
        });
    });
}
