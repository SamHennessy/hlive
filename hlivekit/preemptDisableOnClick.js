// HLive Preempt Disable
function hlivePreDisable (e) {
    if (!e.currentTarget) {
        return
    }

    const el = e.currentTarget;

    // It's removed after an event that's only handled once
    if (!el.hasAttribute("data-hlive-pre-disable")) {
        return
    }

    // A disabled button can't submit its form, so let the browser do that first
    if (el.form && (el.type === "submit" || el.type === "image")) {
        setTimeout(function () {
            el.setAttribute("disabled", "");
        });

        return
    }

    el.setAttribute("disabled", "");
}

if (hlive.afterMessage.get("hpreDis") === undefined) {
    const disabled = hlive.track("[data-hlive-pre-disable]");

    hlive.afterMessage.set("hpreDis", function () {
        disabled().forEach(function (el) {
            el.addEventListener(el.getAttribute("data-hlive-pre-disable"), hlivePreDisable)
        });
    });
}
