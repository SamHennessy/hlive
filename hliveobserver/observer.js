(function () {
    document.addEventListener("keydown", (e) => {
        if (e.metaKey || e.ctrlKey || e.altKey) {
            return;
        }

        if (e.key === "Escape") {
            const drawer = document.querySelector(".drawer:not([hidden])");
            if (drawer) {
                document.getElementById("drawer-close").click();
            }

            return;
        }

        // Don't take keys from someone who's typing
        if (/^(INPUT|TEXTAREA|SELECT)$/.test(e.target.tagName)) {
            return;
        }

        if (e.key === "/") {
            const input = document.querySelector(".search");
            if (input) {
                e.preventDefault();
                input.focus();
            }
        } else if (e.key === "p") {
            document.getElementById("pause").click();
        } else {
            const tab = document.querySelector('.tabs a[data-key="' + CSS.escape(e.key) + '"]');
            if (tab) {
                tab.click();
            }
        }
    });

    document.addEventListener("click", (e) => {
        const button = e.target.closest("[data-copy]");
        if (button && navigator.clipboard) {
            navigator.clipboard.writeText(document.getElementById(button.dataset.copy).textContent);
        }
    });

    // Show the value of the chart that's under the pointer
    document.addEventListener("pointermove", (e) => {
        const tooltip = document.getElementById("tooltip");
        const chart = e.target.closest && e.target.closest(".spark");
        const labels = chart && chart.dataset.labels ? chart.dataset.labels.split("|") : [];

        // The same number of points as the server keeps, with the newest on the right
        const points = 60;
        let index = -1;
        if (labels.length) {
            const box = chart.getBoundingClientRect();
            const slot = Math.round((e.clientX - box.left) / box.width * (points - 1));
            index = slot - (points - labels.length);
        }

        if (index < 0 || index >= labels.length) {
            tooltip.hidden = true;

            return;
        }

        tooltip.hidden = false;
        tooltip.textContent = labels[index];
        tooltip.style.left = (e.clientX + 12) + "px";
        tooltip.style.top = (e.clientY - 28) + "px";
    });
})();
