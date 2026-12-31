import { expect, type Page, test } from "@playwright/test";
import {
	expectControlKeepsFocus,
	expectDebouncedSearch,
	expectHistoryMatchesEachSearchState,
	expectNavigationAndHistoryUseStateValues,
	expectTypingSupersedesControl,
	expectTypingSurvivesInFlightSwap,
	holdResponse,
	type TextSearch,
} from "./helpers/text-search";

test("glossary supports alphabetic filtering, delayed search, and reset", async ({
	page,
}) => {
	await page.goto("/glossary");
	await expect(page.locator("#glossary")).toHaveCSS("padding-top", "40px");
	await expect(page.getByRole("heading", { name: "Glossary" })).toBeVisible();
	await expect(
		page.getByRole("navigation", { name: "Filter terms by letter" }),
	).toBeVisible();
	await expect(
		page.getByRole("searchbox", { name: "Search terms and definitions" }),
	).toBeVisible();
	await expect(
		page.getByRole("link", { name: "ALL", exact: true }),
	).toHaveAttribute("aria-current", "page");

	const firstTerm = await page.locator("#glossary dt").first().textContent();
	if (!firstTerm) {
		throw new Error("Expected seeded glossary terms");
	}
	const letter = firstTerm.trim().at(0)?.toUpperCase();
	if (!letter) {
		throw new Error("Expected a glossary term beginning with a letter");
	}

	await page.getByRole("link", { name: letter, exact: true }).click();
	await expect(page).toHaveURL(new RegExp(`/glossary\\?letter=${letter}`));
	await expect(
		page.getByRole("link", { name: letter, exact: true }),
	).toHaveAttribute("aria-current", "page");
	await expect(
		page.getByRole("link", { name: "ALL", exact: true }),
	).toHaveAttribute("aria-current", "false");
	await expect(page.locator("#glossary dt").first()).toHaveText(
		new RegExp(`^${letter}`, "i"),
	);

	await page
		.getByRole("searchbox", { name: "Search terms and definitions" })
		.fill(firstTerm.trim());
	await expect(page).toHaveURL(/q=/);
	await expect(page.locator("#glossary dt")).toHaveCount(1);

	await page
		.getByRole("searchbox", { name: "Search terms and definitions" })
		.fill("no matching glossary term");
	await expect(page).toHaveURL(/q=no(?:%20|\+)matching/);
	await expect(page.getByText("No terms match.")).toBeVisible();
	await page.getByRole("link", { name: "CLEAR SEARCH →" }).click();
	await expect(page).toHaveURL(/\/glossary$/);
	await expect(page.locator("#glossary dt").first()).toBeVisible();
});

test("glossary uses the reference title scale on mobile", async ({ page }) => {
	await page.setViewportSize({ width: 390, height: 844 });
	await page.goto("/glossary");

	await expect(page.getByRole("heading", { name: "Glossary" })).toHaveCSS(
		"font-size",
		"32px",
	);
});

test("glossary search form works without JavaScript", async ({ browser }) => {
	const source = await browser.newPage();
	await source.goto("/glossary");
	const term = await source.locator("#glossary dt").first().textContent();
	await source.close();
	if (!term) {
		throw new Error("Expected seeded glossary terms");
	}

	const context = await browser.newContext({ javaScriptEnabled: false });
	const page = await context.newPage();
	await page.goto("/glossary");
	await page
		.getByRole("searchbox", { name: "Search terms and definitions" })
		.fill(term.trim());
	await page
		.getByRole("searchbox", { name: "Search terms and definitions" })
		.press("Enter");

	await expect(page).toHaveURL(/\/glossary\?q=/);
	await expect(page.locator("#glossary dt")).toHaveCount(1);
	await context.close();
});

function glossarySearchTextSearch(page: Page): TextSearch {
	return {
		page,
		field: page.locator("#glossary-query"),
		param: "q",
		path: "/glossary",
	};
}

test("glossary search debounces typing and keeps input across its own swaps", async ({
	page,
}) => {
	await page.goto("/glossary");
	const search = glossarySearchTextSearch(page);

	await expectDebouncedSearch(search, "zzzq");
	await expectNavigationAndHistoryUseStateValues(search, "zzzq", () =>
		page.getByRole("link", { name: "CLEAR SEARCH →" }).click(),
	);
});

test("glossary search keeps characters typed while a search is in flight", async ({
	page,
}) => {
	await page.goto("/glossary");

	await expectTypingSurvivesInFlightSwap(
		glossarySearchTextSearch(page),
		"zz",
		"zq",
	);
});

test("glossary search history restores each earlier query", async ({
	page,
}) => {
	await page.goto("/glossary");

	await expectHistoryMatchesEachSearchState(
		glossarySearchTextSearch(page),
		"zz",
		"zq",
	);
});

test("typing while a letter response is loading replaces the old terms", async ({
	page,
}) => {
	await page.goto("/glossary");

	await expectTypingSupersedesControl(
		glossarySearchTextSearch(page),
		page
			.getByRole("navigation", { name: "Filter terms by letter" })
			.getByRole("link")
			.nth(1),
		"zzzq",
		page.getByText("No terms match."),
	);
});

for (const viewport of [
	{ width: 1280, height: 900 },
	{ width: 390, height: 844 },
]) {
	test(`glossary controls keep keyboard focus after each swap at ${viewport.width}px`, async ({
		page,
	}) => {
		await page.setViewportSize(viewport);
		await page.goto("/glossary");
		const letters = page
			.getByRole("navigation", { name: "Filter terms by letter" })
			.getByRole("link");

		await expectControlKeepsFocus(page, letters.nth(1));
		await expectControlKeepsFocus(page, letters.nth(2));
		// Tab continues from the activated letter, not from the top of the page.
		await page.keyboard.press("Tab");
		await expect(letters.nth(3)).toBeFocused();
		await expectControlKeepsFocus(page, letters.first());
		await expect(page).toHaveURL(/\/glossary$/);

		await page.goBack();
		await expect(page).toHaveURL(/letter=/);
		await expect(letters.nth(2)).toHaveAttribute("aria-current", "page");
		await page.goForward();
		await expect(page).toHaveURL(/\/glossary$/);
		await expect(letters.first()).toHaveAttribute("aria-current", "page");
		await expectControlKeepsFocus(page, letters.nth(1));
	});
}

test("clearing the glossary search returns focus to the search field", async ({
	page,
}) => {
	await page.goto("/glossary?q=zzzq");
	const field = page.locator("#glossary-query");
	const cleared = await holdResponse(
		page,
		(url) => url.pathname === "/glossary" && !url.search,
	);

	await page.getByRole("link", { name: "CLEAR SEARCH →" }).focus();
	await page.keyboard.press("Enter");
	await cleared.request;
	cleared.release();

	await expect(page).toHaveURL(/\/glossary$/);
	await expect(field).toHaveValue("");
	await expect(field).toBeFocused();
	await expect(page.locator("#glossary [aria-live='polite']")).toHaveText(
		/^[1-9]\d* SHOWN$/,
	);

	// Focus moves once: a later swap must not pull it back to the field.
	const typed = await holdResponse(
		page,
		(url) => url.searchParams.get("q") === "zzzq",
	);
	await field.pressSequentially("zzzq");
	await typed.request;
	const letter = page.locator("#glossary-letter-all");
	await letter.focus();
	typed.release();
	await expect(page.getByText("No terms match.")).toBeVisible();
	await expect(letter).toBeFocused();
});

test("pressing Enter searches the glossary in place and keeps focus", async ({
	page,
}) => {
	await page.goto("/glossary");
	const requests: string[] = [];
	page.on("request", (request) => {
		const url = new URL(request.url());
		if (url.pathname === "/glossary") {
			requests.push(
				`${request.isNavigationRequest() ? "page" : "fragment"} ${url.searchParams.get("q")}`,
			);
		}
	});
	const field = page.locator("#glossary-query");
	const response = await holdResponse(
		page,
		(url) => url.searchParams.get("q") === "zzzq",
	);

	await field.pressSequentially("zzzq");
	await field.press("Enter");
	await response.request;
	response.release();

	await expect(page.getByText("No terms match.")).toBeVisible();
	await expect(page).toHaveURL(/[?&]q=zzzq/);
	await expect(field).toHaveValue("zzzq");
	await expect(field).toBeFocused();
	// Outlast the debounce: Enter replaces the pending search, not adds to it.
	await page.waitForTimeout(700);
	expect(requests).toEqual(["fragment zzzq"]);
});
