// Android's back button goes back in the history, so there needs to be something there while there's an element to click.
// Register plugin
if (hlive.afterMessage.get("hwback") === undefined) {
    hlive.afterMessage.set("hwback", function () {
        const selector = "[data-hlivewails-back]";
        // We've added to the history
        let added = false;
        // We're taking that off again, which isn't done straight away
        let removing = false;

        function update() {
            if (removing) {
                return;
            }

            const wanted = document.querySelector(selector) !== null;

            if (wanted && !added) {
                added = true;
                history.pushState({hlivewailsBack: true}, "");
            } else if (!wanted && added) {
                added = false;
                removing = true;
                history.back();
            }
        }

        window.addEventListener("popstate", function () {
            if (removing) {
                removing = false;
                // Something else could have been opened by now
                update();

                return;
            }

            if (added) {
                added = false;
                [...document.querySelectorAll(selector)].at(-1)?.click();
            }
        });

        return update;
    }());
}
