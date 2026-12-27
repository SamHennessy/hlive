// Set scrollTop
// Register plugin
if (hlive.afterMessage.get("hscrollIntoView") === undefined) {
    const scrolled = hlive.track("[data-scrollIntoView]");

    hlive.afterMessage.set("hscrollIntoView", function () {
        scrolled().forEach(function (el) {
            el.scrollIntoView(el.getAttribute("data-scrollIntoView") === "true");
        });
    });
}
