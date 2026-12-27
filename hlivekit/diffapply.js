// Register plugin
if (hlive.afterMessage.get("hdiffApply") === undefined) {
    const elements = hlive.track("[hon*=diffapply]");

    // Trigger diffapply, should always be last
    hlive.afterMessage.set("hdiffApply", function () {
        elements().forEach(function (el) {
            const ids = hlive.getEventHandlerIDs(el);

            if (!ids["diffapply"]) {
                return;
            }

            for (let i = 0; i < ids["diffapply"].length; i++) {
                hlive.sendMsg({
                    t: "e",
                    i: ids["diffapply"][i],
                });
            }
        });
    });
}
