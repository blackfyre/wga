// Completes the in-progress-input contract for enhanced public text-search
// forms ([data-text-search] fields) whose own response replaces the form.
// The server keeps the typed field in place with hx-preserve, but two things
// cannot survive the swap without help:
//
// - The pending debounce timer belongs to the replaced form, and HTMX drops
//   its request once that form has left the document. Text typed while a
//   request was in flight is kept but never searched, so after the form's own
//   response settles, a field whose value differs from the one that request
//   carried is re-announced with an input event, which re-arms the new form's
//   debounce.
// - HTMX snapshots history as innerHTML, which records value attributes. The
//   preserved input keeps its first-render attribute, so when the form's own
//   response settles the attribute is set to the value that request carried.
//   Each later snapshot then records the value of the state it is saved under,
//   not text typed since.
//
// The block that contains the form declares hx-sync="this:replace", so the form
// and the block's links (sort, view, letter, paging) share one request slot and
// the newest request wins. HTMX decides that when a request is issued, which is
// up to one debounce after the edit that caused it, so this module orders a
// form edit against another control's request by when the visitor acted:
//
// - An edit made while another control's request is in flight aborts it. Its
//   response would otherwise replace the form and discard the edit.
// - A debounced search older than another control's request waits for that
//   request instead of aborting it, and is dropped if the form was replaced.
// - A search aborted by a control that leaves the form in place, such as paging,
//   is issued again after that control's swap, so the results match the form.
// - HTMX releases the slot before a view transition runs the swap. A search due
//   in that gap also waits: issued from a form about to be replaced, it would
//   have no block left to render into. Fields edited in the gap are carried
//   into the form that replaces the edited one, which then searches again.
// - Leaving the page, or going back or forward, aborts the block's request. HTMX
//   would otherwise put a late response's address over the page now on show.
//
// Listeners are document-level and bound once, so they survive every swap.

const FIELD_SELECTOR = "input[data-text-search]";

type RequestedField = { field: HTMLInputElement; value: string };

const requestedFields = new WeakMap<Element, RequestedField[]>();

// What holds each sync scope against a search from the scope's form: another
// control's request, or any response whose swap has yet to run. resume issues
// the search that is waiting for it, if any.
type Hold = { requester: Element; swapping: boolean; resume?: () => void };

const holds = new Map<Element, Hold>();

// How to issue each form's latest search again.
const latestSearches = new WeakMap<Element, () => void>();

// The form whose in-flight search was last aborted in each sync scope, until
// the request that took the slot starts.
const abortedForms = new WeakMap<Element, Element>();

// Fields edited after a response arrived but before its swap ran, keyed by the
// element that requested it.
const lateEdits = new WeakMap<Element, Set<FormField>>();

// The latest request for a page that is missing from the history cache.
let historyFetch: XMLHttpRequest | undefined;

const isFetchingHistory = (): boolean =>
	historyFetch !== undefined && historyFetch.readyState !== XMLHttpRequest.DONE;

type FormField = HTMLInputElement | HTMLSelectElement;

const isFormField = (value: unknown): value is FormField =>
	value instanceof HTMLInputElement || value instanceof HTMLSelectElement;

const isCheckable = (field: FormField): field is HTMLInputElement =>
	field.type === "checkbox" || field.type === "radio";

// Copies an edited field's state to the field that replaced it and returns the
// event that makes the new form search for it, or null when there is no need.
const carryEdit = (edited: FormField): (() => void) | null => {
	const field = document.getElementById(edited.id);
	if (!isFormField(field) || field === edited) {
		return null;
	}
	if (isCheckable(field) && isCheckable(edited)) {
		if (field.checked === edited.checked) {
			return null;
		}
		field.checked = edited.checked;
	} else {
		// An input that is already newer than its rendered value has been edited
		// itself; leave that alone.
		const newer =
			field instanceof HTMLInputElement && field.value !== field.defaultValue;
		if (newer || field.value === edited.value) {
			return null;
		}
		field.value = edited.value;
	}
	if (!field.matches(FIELD_SELECTOR)) {
		return () => field.dispatchEvent(new Event("change", { bubbles: true }));
	}
	const { selectionStart, selectionEnd } = edited as HTMLInputElement;
	(field as HTMLInputElement).setSelectionRange(selectionStart, selectionEnd);
	return () => field.dispatchEvent(new Event("input", { bubbles: true }));
};

// Resolves the element whose request slot hx-sync gives to elt: the declaring
// element for "this", or the element an id selector names.
const syncScopeOf = (elt: Element): Element | null => {
	const declaring = elt.closest("[hx-sync]");
	const selector = declaring?.getAttribute("hx-sync")?.split(":")[0].trim();
	return selector?.startsWith("#")
		? document.querySelector(selector)
		: declaring;
};

type HtmxDetail = {
	elt?: unknown;
	requestConfig?: { elt?: unknown };
	shouldSwap?: boolean;
	target?: unknown;
	triggeringEvent?: Event;
	xhr?: XMLHttpRequest;
	issueRequest?: (skipConfirmation?: boolean) => void;
};

// The listing blocks. Forms that post data declare another strategy or none, so
// their requests are never aborted.
const BLOCK_SELECTOR = '[hx-sync="this:replace"]';

const abortRequest = (scope: Element): void => {
	// HTMX reads detail.elt, so detail must not be null.
	scope.dispatchEvent(
		new CustomEvent("htmx:abort", { bubbles: true, detail: {} }),
	);
};

// Aborts the requests of the blocks inside root, except the block whose own
// request is about to replace root.
const abortBlocks = (root: ParentNode, requester: Element | null): void => {
	for (const block of root.querySelectorAll(BLOCK_SELECTOR)) {
		if (block !== requester) {
			abortRequest(block);
		}
	}
};

const detailOf = (event: Event): HtmxDetail =>
	(event as CustomEvent<HtmxDetail>).detail ?? {};

const releaseHold = (event: Event, onlyIfNotSwapping: boolean): void => {
	const requester = detailOf(event).requestConfig?.elt;
	for (const [scope, hold] of holds) {
		if (hold.requester !== requester || (onlyIfNotSwapping && hold.swapping)) {
			continue;
		}
		holds.delete(scope);
		const { resume } = hold;
		if (resume) {
			// HTMX releases the request slot after htmx:afterRequest. When another
			// control has already taken it, keep waiting for that one.
			queueMicrotask(() => {
				const newer = holds.get(scope);
				if (newer) {
					newer.resume = resume;
				} else {
					resume();
				}
			});
		}
	}
};

let initialised = false;

export const initTextSearch = (): void => {
	if (initialised) {
		return;
	}
	initialised = true;

	document.addEventListener("htmx:beforeRequest", (event) => {
		const form = detailOf(event).elt;
		if (!(form instanceof HTMLFormElement)) {
			const scope = form instanceof Element ? syncScopeOf(form) : null;
			if (scope) {
				const aborted = abortedForms.get(scope);
				abortedForms.delete(scope);
				holds.set(scope, {
					requester: form as Element,
					swapping: false,
					resume: aborted && latestSearches.get(aborted),
				});
			}
			return;
		}
		const ownScope = syncScopeOf(form);
		if (ownScope) {
			abortedForms.delete(ownScope);
		}
		const fields = Array.from(
			form.querySelectorAll<HTMLInputElement>(FIELD_SELECTOR),
		).map((field) => ({ field, value: field.value }));
		if (fields.length > 0) {
			requestedFields.set(form, fields);
		}
	});

	document.addEventListener("htmx:sendAbort", (event) => {
		const form = detailOf(event).requestConfig?.elt;
		const scope = form instanceof HTMLFormElement ? syncScopeOf(form) : null;
		if (scope) {
			abortedForms.set(scope, form as Element);
		}
	});

	document.addEventListener("htmx:beforeSwap", (event) => {
		const { requestConfig, shouldSwap, target } = detailOf(event);
		const requester = requestConfig?.elt;
		const scope = requester instanceof Element ? syncScopeOf(requester) : null;
		// The swap runs later, in a view transition. A reply that arrives before
		// then would still be applied.
		if (shouldSwap && target instanceof Element) {
			abortBlocks(target, scope);
		}
		if (scope && shouldSwap) {
			const resume = holds.get(scope)?.resume;
			holds.set(scope, {
				requester: requester as Element,
				swapping: true,
				resume,
			});
		}
	});

	document.addEventListener("htmx:afterRequest", (event) =>
		releaseHold(event, true),
	);
	document.addEventListener("htmx:afterSwap", (event) =>
		releaseHold(event, false),
	);
	document.addEventListener("htmx:swapError", (event) =>
		releaseHold(event, false),
	);

	document.addEventListener("input", (event) => {
		const form = (event.target as { form?: unknown } | null)?.form;
		const scope = form instanceof HTMLFormElement ? syncScopeOf(form) : null;
		const hold = scope && holds.get(scope);
		if (!hold) {
			return;
		}
		if (!hold.swapping) {
			holds.delete(scope);
			abortRequest(scope);
			return;
		}
		const field = event.target;
		// hx-preserve keeps the text fields of a form through its own swap.
		if (
			isFormField(field) &&
			(hold.requester !== form || !field.matches(FIELD_SELECTOR))
		) {
			const edits = lateEdits.get(hold.requester) ?? new Set();
			lateEdits.set(hold.requester, edits.add(field));
		}
	});

	// A search can still start between those events and the swap. HTMX announces
	// each element before it removes it. When a block is replaced by its own
	// request, that request is complete and there is nothing to abort.
	document.addEventListener("htmx:beforeCleanupElement", (event) => {
		const removed = event.target;
		if (removed instanceof Element && removed.matches(BLOCK_SELECTOR)) {
			abortRequest(removed);
		}
	});
	// Going back or forward changes the address first and the page later. When the
	// history cache has no copy, the page being left stays on show until HTMX has
	// fetched the other, and no search may start.
	for (const name of ["htmx:historyCacheHit", "htmx:historyCacheMiss"]) {
		document.addEventListener(name, (event) => {
			historyFetch = detailOf(event).xhr;
			abortBlocks(document, null);
		});
	}

	document.addEventListener("htmx:confirm", (event) => {
		const { elt, triggeringEvent, issueRequest } = detailOf(event);
		const scope = elt instanceof HTMLFormElement ? syncScopeOf(elt) : null;
		if (!scope) {
			return;
		}
		if (isFetchingHistory()) {
			event.preventDefault();
			return;
		}
		const search = () => {
			// A search that waited for another request resumes here.
			if ((elt as HTMLFormElement).isConnected && !isFetchingHistory()) {
				issueRequest?.();
			}
		};
		latestSearches.set(elt as Element, search);
		const hold = holds.get(scope);
		if (hold && (hold.swapping || triggeringEvent?.type === "input")) {
			event.preventDefault();
			hold.resume = search;
		}
	});

	document.addEventListener("htmx:afterSettle", (event) => {
		// HTMX has applied autofocus by now. Left on a field that later swaps
		// preserve, it would take focus back on every one of them.
		document
			.querySelector(`${FIELD_SELECTOR}[autofocus]`)
			?.removeAttribute("autofocus");
		const form = detailOf(event).requestConfig?.elt;
		if (!(form instanceof Element)) {
			return;
		}
		const edits = lateEdits.get(form);
		if (edits) {
			lateEdits.delete(form);
			// Copy every edit before the first event, so that one search has all.
			const announcements = Array.from(edits, carryEdit);
			for (const announce of announcements) {
				announce?.();
			}
		}
		const fields = requestedFields.get(form);
		if (!fields) {
			return;
		}
		requestedFields.delete(form);
		for (const { field, value } of fields) {
			if (!field.isConnected) {
				continue;
			}
			field.setAttribute("value", value);
			if (field.value !== value) {
				field.dispatchEvent(new Event("input", { bubbles: true }));
			}
		}
	});
};
