import {
	expect,
	type Locator,
	type Page,
	type Request,
} from "@playwright/test";

// Shared acceptance checks for enhanced public text-search forms whose own
// response replaces the form (stabilise-public-text-search). Typing uses a
// per-key delay shorter than the 500 ms debounce so the checks exercise the
// real input/debounce/swap path rather than a single `fill` event.

const keyDelay = 90;
const debounceSettle = 900;
// Long enough for a delivered response to be swapped in, were it not superseded.
const swapSettle = 500;

export type TextSearch = {
	page: Page;
	field: Locator;
	param: string;
	path: string;
};

function searchRequests(search: TextSearch): Request[] {
	const requests: Request[] = [];
	search.page.on("request", (request) => {
		const url = new URL(request.url());
		if (
			request.headers()["hx-request"] === "true" &&
			url.pathname === search.path &&
			url.searchParams.has(search.param)
		) {
			requests.push(request);
		}
	});
	return requests;
}

function paramOf(request: Request, param: string): string {
	return new URL(request.url()).searchParams.get(param) ?? "";
}

async function expectFocusedAtEnd(field: Locator, value: string) {
	await expect(field).toHaveValue(value);
	await expect(field).toBeFocused();
	const caret = await field.evaluate(
		(element: HTMLInputElement) => element.selectionStart,
	);
	expect(caret).toBe(value.length);
}

// Types a word at a normal pace and asserts that exactly one search request is
// issued for the complete word and that the swap keeps value, focus, and caret.
export async function expectDebouncedSearch(search: TextSearch, word: string) {
	const requests = searchRequests(search);
	await search.field.click();
	const response = search.page.waitForResponse(
		(candidate) =>
			new URL(candidate.url()).pathname === search.path &&
			paramOf(candidate.request(), search.param) === word,
	);
	await search.field.pressSequentially(word, { delay: keyDelay });
	await response;
	await search.page.waitForTimeout(debounceSettle);

	expect(requests.map((request) => paramOf(request, search.param))).toEqual([
		word,
	]);
	await expectFocusedAtEnd(search.field, word);
}

// Types a prefix, lets its request start, then keeps typing while its delayed
// response is swapped in. No typed character may be lost, and the follow-up
// request must carry the complete value.
export async function expectTypingSurvivesInFlightSwap(
	search: TextSearch,
	prefix: string,
	rest: string,
) {
	let delayed = false;
	const matcher = (url: URL) =>
		url.pathname === search.path && url.searchParams.has(search.param);
	await search.page.route(matcher, async (route) => {
		if (!delayed && paramOf(route.request(), search.param) === prefix) {
			delayed = true;
			await new Promise((resolve) => setTimeout(resolve, 300));
		}
		await route.continue();
	});

	await search.field.click();
	const firstRequest = search.page.waitForRequest(
		(request) =>
			new URL(request.url()).pathname === search.path &&
			paramOf(request, search.param) === prefix,
	);
	const firstResponse = search.page.waitForResponse(
		(response) => paramOf(response.request(), search.param) === prefix,
	);
	await search.field.pressSequentially(prefix, { delay: keyDelay });
	await firstRequest;
	const completeResponse = search.page.waitForResponse(
		(response) => paramOf(response.request(), search.param) === prefix + rest,
	);
	await search.field.pressSequentially(rest, { delay: keyDelay });
	await firstResponse;
	await completeResponse;
	await search.page.unroute(matcher);

	await expectFocusedAtEnd(search.field, prefix + rest);
}

// Activates another control that replaces the same block and asserts that the
// field shows the resulting state's value rather than the typed text; then
// returns through history and asserts the earlier value is restored.
export async function expectNavigationAndHistoryUseStateValues(
	search: TextSearch,
	typed: string,
	navigate: () => Promise<void>,
) {
	await expect(search.page).toHaveURL(
		new RegExp(`[?&]${search.param}=${encodeURIComponent(typed)}`),
	);
	const before = search.page.url();
	await navigate();
	await expect(search.page).not.toHaveURL(before);
	const after = new URL(search.page.url()).searchParams.get(search.param) ?? "";
	await expect(search.field).toHaveValue(after);
	expect(after).not.toBe(typed);

	await search.page.goBack();
	await expect(search.page).toHaveURL(before);
	await expect(search.field).toHaveValue(typed);
}

// Searches twice from an empty field, then walks back through history. Each
// earlier state must show its own query, not text typed after it was left.
export async function expectHistoryMatchesEachSearchState(
	search: TextSearch,
	first: string,
	second: string,
) {
	const initial = search.page.url();
	await expect(search.field).toHaveValue("");
	for (const value of [first, first + second]) {
		const response = search.page.waitForResponse(
			(candidate) =>
				new URL(candidate.url()).pathname === search.path &&
				paramOf(candidate.request(), search.param) === value,
		);
		await search.field.click();
		await search.field.press("End");
		await search.field.pressSequentially(
			value.slice(value === first ? 0 : first.length),
			{
				delay: keyDelay,
			},
		);
		await response;
		await search.page.waitForTimeout(debounceSettle);
	}

	await search.page.goBack();
	await expect(search.page).toHaveURL(
		new RegExp(`[?&]${search.param}=${encodeURIComponent(first)}(&|$)`),
	);
	await expect(search.field).toHaveValue(first);

	await search.page.goBack();
	await expect(search.page).toHaveURL(initial);
	await expect(search.field).toHaveValue("");
}

// Waits for the page scripts, so that the first edit is not lost.
export async function waitForPageScripts(page: Page) {
	await page.waitForFunction(
		() => document.documentElement.dataset.keyboardNavigationReady === "true",
	);
}

// Searches for first, then goes back while the reply to second is held. The late
// reply must leave the restored address, title and field alone.
export async function expectLateReplyKeepsRestoredState(
	search: TextSearch,
	first: string,
	second: string,
) {
	const { page, field, param, path } = search;
	await waitForPageScripts(page);
	const initial = page.url();
	const title = await page.title();
	const value = await field.inputValue();
	await field.fill(first);
	await expect(page).toHaveURL((url) => url.searchParams.get(param) === first);
	// HTMX sets up a replaced form shortly after the address changes.
	await page.waitForTimeout(swapSettle);
	const late = await holdResponse(
		page,
		(url) => url.pathname === path && url.searchParams.get(param) === second,
	);
	await field.fill(second);
	await late.request;
	// The restored page is swapped in after the address changes, so the request
	// has to end before the block is removed.
	await page.evaluate(() => {
		let aborted = false;
		document.addEventListener("htmx:sendAbort", () => {
			aborted = true;
		});
		document.addEventListener(
			"htmx:beforeCleanupElement",
			() => {
				document.documentElement.dataset.abortedInTime = String(aborted);
			},
			{ once: true },
		);
	});

	await page.goBack();
	await expect(page).toHaveURL(initial);
	await expect(field).toHaveValue(value);
	await expect(page.locator("html")).toHaveAttribute(
		"data-aborted-in-time",
		"true",
	);
	late.release();
	await page.waitForTimeout(swapSettle);

	await expect(page).toHaveURL(initial);
	await expect(page).toHaveTitle(title);
	await expect(field).toHaveValue(value);
}

export type HeldResponse = {
	request: Promise<Request>;
	release: () => void;
};

// Holds every enhanced response of the page whose URL matches until released,
// so a check can order responses explicitly instead of racing timers.
export async function holdResponse(
	page: Page,
	matches: (url: URL) => boolean,
): Promise<HeldResponse> {
	let release = () => {};
	const released = new Promise<void>((resolve) => {
		release = resolve;
	});
	const isHeld = (request: Request) =>
		(request.headers()["hx-request"] === "true" ||
			request.headers()["hx-history-restore-request"] === "true") &&
		matches(new URL(request.url()));
	const request = page.waitForRequest(isHeld);
	await page.route("**/*", async (route) => {
		if (!isHeld(route.request())) {
			await route.fallback();
			return;
		}
		await released;
		// The page may have aborted a request that a newer one superseded.
		await route.continue().catch(() => {});
	});
	return { request, release };
}

// Activates another control of the block, then types while its response is
// still loading. The newer search must win: its results render, and the field
// keeps the typed text and focus.
export async function expectTypingSupersedesControl(
	search: TextSearch,
	control: Locator,
	word: string,
	result: Locator,
) {
	const typed = (url: URL) =>
		url.pathname === search.path && url.searchParams.get(search.param) === word;
	const controlResponse = await holdResponse(
		search.page,
		(url) => url.pathname.startsWith(search.path) && !typed(url),
	);
	const typedResponse = await holdResponse(search.page, typed);

	await control.click();
	await controlResponse.request;
	await search.field.click();
	await search.field.pressSequentially(word, { delay: keyDelay });
	await typedResponse.request;

	controlResponse.release();
	await search.page.waitForTimeout(swapSettle);
	typedResponse.release();

	await expect(result).toBeVisible();
	await expect(search.page).toHaveURL(
		(url) => url.searchParams.get(search.param) === word,
	);
	await expectFocusedAtEnd(search.field, word);
}

// Activates a block control from the keyboard while its response is delayed and
// asserts that the counterpart rendered by the swap receives focus.
export async function expectControlKeepsFocus(
	page: Page,
	control: Locator,
	key = "Enter",
) {
	const before = await control.elementHandle();
	const path = new URL(page.url()).pathname;
	const response = await holdResponse(page, (url) => url.pathname === path);

	await control.focus();
	await page.keyboard.press(key);
	await response.request;
	response.release();

	// The original control leaving the document proves that the swap ran.
	await expect
		.poll(() => before?.evaluate((element) => element.isConnected))
		.toBe(false);
	await expect(control).toBeFocused();
	await page.unroute("**/*");
}

// Activates another control of the block and edits a form field after that
// control's response has arrived but before the view transition swaps it in.
// The edit must be carried into the replacement form and searched.
export async function expectLateEditSurvivesSwap(
	page: Page,
	control: Locator,
	field: Locator,
	edit: { value: string } | { checked: boolean },
	param: string,
	value: string,
) {
	await expect(field).toBeAttached();
	await field.evaluate((element, change) => {
		document.addEventListener(
			"htmx:afterRequest",
			() => {
				const swapPending = element.isConnected;
				Object.assign(element, change);
				element.dispatchEvent(new Event("input", { bubbles: true }));
				element.dispatchEvent(new Event("change", { bubbles: true }));
				document.documentElement.dataset.lateEdit = String(swapPending);
			},
			{ once: true },
		);
	}, edit);
	const before = await field.elementHandle();
	await control.click();

	await expect(page).toHaveURL((url) =>
		url.searchParams.getAll(param).includes(value),
	);
	// The edit has to precede the swap, or this would not test the gap.
	await expect(page.locator("html")).toHaveAttribute("data-late-edit", "true");
	expect(await before?.evaluate((element) => element.isConnected)).toBe(false);
	if ("checked" in edit) {
		await expect(field).toBeChecked({ checked: edit.checked });
	} else {
		await expect(field).toHaveValue(edit.value);
	}
}
