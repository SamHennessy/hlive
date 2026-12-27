// Client side redirect
// Register plugin
if (hlive.afterMessage.get("hredi") === undefined) {
    const redirects = hlive.track("[data-redirect]");

    hlive.afterMessage.set("hredi", function () {
        redirects().forEach(function (el) {
            window.location.replace(el.getAttribute("data-redirect"));
        });
    });
}
