// HTMX runs its start-up (page settings, history handler) when it is evaluated
// in a complete document, and otherwise waits for DOMContentLoaded. The
// bootstrap chunk can be evaluated after that event but before the document is
// complete, for example while an image is loading; start-up would then never
// run. Module scripts run after parsing, so an interactive document is ready
// for HTMX: report it as complete until htmx-start-end.ts runs.
if (document.readyState === "interactive") {
	Object.defineProperty(document, "readyState", {
		configurable: true,
		value: "complete",
	});
}
