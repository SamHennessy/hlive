// Times each click on Previous and Next, until the browser has painted the new page.
(() => {
    let clickedAt = null;
    let done = null;
    const runs = [];

    document.addEventListener("click", (e) => {
        if (e.target.id === "prev" || e.target.id === "next") {
            clickedAt = performance.now();
        }
    }, true);

    // Everything HLive does with a message happens in here
    const onmessage = hlive.onmessage;
    hlive.onmessage = (evt) => {
        const isDiff = clickedAt !== null && typeof evt.data === "string" && evt.data.startsWith("d|");
        const start = performance.now();
        onmessage(evt);
        const end = performance.now();

        if (!isDiff) {
            return;
        }

        const run = {
            server: start - clickedAt, script: end - start,
            diffs: evt.data.split("\n").length - 1, kb: evt.data.length / 1024,
        };
        const clicked = clickedAt;
        clickedAt = null;

        // The frame has been painted by the time the timeout runs
        requestAnimationFrame(() => setTimeout(() => {
            run.paint = performance.now() - end;
            run.total = performance.now() - clicked;
            runs.push(run);
            show();
            if (done) {
                done();
            }
        }));
    };

    const median = (key, list) => {
        const sorted = list.map((run) => run[key]).sort((a, b) => a - b);
        return sorted[Math.floor(sorted.length / 2)];
    };

    const line = (name, get) => name.padEnd(16) + ["server", "script", "paint", "total"]
        .map((key) => get(key).toFixed(1).padStart(10)).join("");

    const show = () => {
        const last = runs[runs.length - 1];
        document.getElementById("results").textContent = [
            "ms".padEnd(16) + ["server", "script", "paint", "total"].map((s) => s.padStart(10)).join(""),
            line("last page", (key) => last[key]),
            line("median of " + runs.length, (key) => median(key, runs)),
            `last page: ${last.diffs} changes, ${last.kb.toFixed(0)} KB`,
        ].join("\n");
        window.gridRuns = runs;
    };

    document.addEventListener("click", async (e) => {
        if (e.target.id !== "auto") {
            return;
        }

        e.target.disabled = true;
        runs.length = 0;
        for (let i = 0; i < 20; i++) {
            await new Promise((resolve) => {
                done = resolve;
                document.getElementById("next").click();
            });
        }
        done = null;
        e.target.disabled = false;
    });
})();
