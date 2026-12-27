// Set scrollTop
// Register plugin
if (hlive.afterMessage.get("hscrollTop") === undefined) {
    const scrolled = hlive.track("[data-scrollTop]");

    hlive.afterMessage.set("hscrollTop", function () {
        scrolled().forEach(function (el) {
            el.scrollTop = Number(el.getAttribute("data-scrollTop"));
        });
    });
}
