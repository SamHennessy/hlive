// Reset a field to what the server has
// Register plugin
if (hlive.afterMessage.get("hresetField") === undefined) {
    hlive.afterMessage.set("hresetField", function () {
        // The last reset done for each field
        const done = new WeakMap();
        const fields = hlive.track("[data-hlive-reset-field]");

        return function () {
            fields().forEach(function (el) {
                const id = el.getAttribute("data-hlive-reset-field");

                if (done.get(el) === id) {
                    return;
                }

                done.set(el, id);

                if (el.type === "checkbox" || el.type === "radio") {
                    el.checked = el.defaultChecked;
                } else if (el.type === "file") {
                    // It can only be emptied
                    el.value = "";
                } else if (hlive.values.has(el)) {
                    el.value = hlive.values.get(el);
                } else if (el.options) {
                    [...el.options].forEach((opt) => opt.selected = opt.defaultSelected);
                } else {
                    el.value = el.getAttribute("value") ?? el.defaultValue;
                }
            });
        }
    }());
}
