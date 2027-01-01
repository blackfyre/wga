import { expect, type Page, test } from "@playwright/test";
import {
	expectDebouncedSearch,
	expectHistoryMatchesEachSearchState,
	expectLateReplyKeepsRestoredState,
	expectTypingSurvivesInFlightSwap,
	holdResponse,
	type TextSearch,
	waitForPageScripts,
} from "./helpers/text-search";

const searchField = (page: Page) =>
	page.locator("#search").getByRole("searchbox");

const globalTextSearch = (page: Page): TextSearch => ({
	page,
	field: searchField(page),
	param: "q",
	path: "/search/results",
});

// The address, heading, title, field and results must all name one search.
async function expectSearchShown(page: Page, term: string, result: string) {
	await expect(page).toHaveURL(
		(url) => url.pathname === "/search" && url.searchParams.get("q") === term,
	);
	await expect(page.locator("#search h1")).toHaveText(`Results for "${term}"`);
	await expect(page).toHaveTitle(`“${term}” · Search - WGA`);
	await expect(searchField(page)).toHaveValue(term);
	await expect(page.locator("#global-search-results")).toContainText(result);
}

const historyLength = (page: Page) => page.evaluate(() => history.length);

test("groups artist and work matches", async ({ page }) => {
	await page.goto("/search?q=Synthetic");

	await expect(page.getByRole("heading", { name: "ARTISTS" })).toBeVisible();
	await expect(page.getByRole("heading", { name: "WORKS" })).toBeVisible();
	const artist = page
		.getByRole("link", { name: /^SYNTHETIC ARTIST 01/ })
		.first();
	await expect(artist).toBeVisible();
	await expect(
		page.getByRole("link", { name: /Synthetic Artwork 01-01/ }),
	).toBeVisible();
	await artist.click();
	await expect(page).toHaveURL(/\/artists\/synthetic-artist-01/);
});

test("shows an explicit empty state", async ({ page }) => {
	await page.goto("/search?q=No+Such+Record");

	await expect(page.getByText("No artist matches that.")).toBeVisible();
	await expect(page.getByText("No work matches that.")).toBeVisible();
});

test("updates grouped results while typing", async ({ page }) => {
	// Start from the empty state so the assertions below can only pass once the
	// debounced fragment has actually been swapped into the results region.
	await page.goto("/search?q=No+Such+Record");
	const results = page.locator("#global-search-results");
	await expect(results).toContainText("No artist matches that.");
	await expect(results).not.toContainText("SYNTHETIC ARTIST 01");

	await page.locator("#search").getByRole("searchbox").fill("Synthetic");

	await expect(results).toBeVisible();
	await expect(results).toContainText("SYNTHETIC ARTIST 01");
	await expect(results).not.toContainText("No artist matches that.");
});

test("debounced result swaps update the document title", async ({ page }) => {
	await page.goto("/search");
	await expect(page).toHaveTitle("Search - WGA");

	await page.locator("#search").getByRole("searchbox").fill("Synthetic");
	await expect(page).toHaveTitle("“Synthetic” · Search - WGA");
});

test("refining a slow search never shows the superseded results", async ({
	page,
}) => {
	await page.goto("/search?q=No+Such+Record");
	const slow = await holdResponse(
		page,
		(url) => url.searchParams.get("q") === "Synthetic",
	);
	const field = page.locator("#search").getByRole("searchbox");
	await field.fill("Synthetic");
	const superseded = await slow.request;

	const refined = page.waitForRequest(
		(request) => new URL(request.url()).searchParams.get("q") === "zzzq",
	);
	await field.fill("zzzq");
	// The refined search is issued while the first is still held.
	await refined;
	await expect
		.poll(() => superseded.failure()?.errorText)
		.toBe("net::ERR_ABORTED");
	slow.release();

	await expect(page).toHaveTitle("“zzzq” · Search - WGA");
	await expect(page.locator("#global-search-results")).toContainText(
		"No artist matches that.",
	);
	await expect(field).toBeFocused();
});

test("typing keeps the address, heading, title, field and results together", async ({
	page,
}) => {
	await page.goto("/search?q=No+Such+Record");
	await waitForPageScripts(page);
	const entries = await historyLength(page);
	await searchField(page).fill("");
	await expect(page).toHaveURL(/\/search$/);
	await expect(page.locator("#search h1")).toHaveText(
		"Results for ALL RECORDS",
	);
	await expectDebouncedSearch(globalTextSearch(page), "Synthetic");
	await expectSearchShown(page, "Synthetic", "SYNTHETIC ARTIST 01");
	// One entry for clearing the field and one for the nine typed letters.
	expect(await historyLength(page)).toBe(entries + 2);

	await page.reload();
	await expectSearchShown(page, "Synthetic", "SYNTHETIC ARTIST 01");
});

test("Back after opening a result restores the typed search", async ({
	page,
}) => {
	await page.goto("/search?q=No+Such+Record");
	await waitForPageScripts(page);
	await searchField(page).fill("Synthetic");
	await expectSearchShown(page, "Synthetic", "SYNTHETIC ARTIST 01");

	await page
		.getByRole("link", { name: /^SYNTHETIC ARTIST 01/ })
		.first()
		.click();
	await expect(page).toHaveURL(/\/artists\/synthetic-artist-01/);
	await page.goBack();
	await expectSearchShown(page, "Synthetic", "SYNTHETIC ARTIST 01");

	await page.goBack();
	await expectSearchShown(page, "No Such Record", "No artist matches that.");
});

test("Enter searches in place and adds no entry for the search on show", async ({
	page,
}) => {
	await page.goto("/search");
	await waitForPageScripts(page);
	const entries = await historyLength(page);
	const field = searchField(page);
	await field.fill("Synthetic");
	await field.press("Enter");
	await expectSearchShown(page, "Synthetic", "SYNTHETIC ARTIST 01");
	await expect(field).toBeFocused();
	expect(await historyLength(page)).toBe(entries + 1);

	const repeated = page.waitForResponse("**/search/results?q=Synthetic");
	await field.press("Enter");
	await repeated;
	await page.waitForTimeout(500);
	await expectSearchShown(page, "Synthetic", "SYNTHETIC ARTIST 01");
	await expect(field).toBeFocused();
	expect(await historyLength(page)).toBe(entries + 1);
});

test("global search keeps characters typed while a search is in flight", async ({
	page,
}) => {
	await page.goto("/search");
	await waitForPageScripts(page);
	await expectTypingSurvivesInFlightSwap(globalTextSearch(page), "zz", "zq");
	await expectSearchShown(page, "zzzq", "No artist matches that.");
});

test("global search history restores each earlier query", async ({ page }) => {
	await page.goto("/search");
	await waitForPageScripts(page);
	await expectHistoryMatchesEachSearchState(globalTextSearch(page), "zz", "zq");
});

test("a late search reply leaves the page reached with Back alone", async ({
	page,
}) => {
	await page.goto("/search?q=No+Such+Record");
	await waitForPageScripts(page);
	await expectLateReplyKeepsRestoredState(
		globalTextSearch(page),
		"Synthetic",
		"zzzq",
	);
	await expectSearchShown(page, "No Such Record", "No artist matches that.");
});

test("a late search reply leaves a page that Back has to fetch alone", async ({
	page,
}) => {
	await page.goto("/search?q=No+Such+Record");
	await waitForPageScripts(page);
	const search = globalTextSearch(page);
	await search.field.fill("Synthetic");
	await expectSearchShown(page, "Synthetic", "SYNTHETIC ARTIST 01");
	await page.evaluate(() => sessionStorage.removeItem("htmx-history-cache"));

	const late = await holdResponse(
		page,
		(url) => url.searchParams.get("q") === "zzzq",
	);
	const restored = await holdResponse(
		page,
		(url) => url.searchParams.get("q") === "No Such Record",
	);
	await search.field.fill("zzzq");
	await late.request;
	await page.goBack();
	await restored.request;
	// The late reply would arrive while the search page is still on show.
	late.release();
	await page.waitForTimeout(500);
	restored.release();
	await expectSearchShown(page, "No Such Record", "No artist matches that.");
});

test("a search typed just before Back does not start while Back fetches", async ({
	page,
}) => {
	await page.goto("/search?q=No+Such+Record");
	await waitForPageScripts(page);
	const field = searchField(page);
	await field.fill("Synthetic");
	await expectSearchShown(page, "Synthetic", "SYNTHETIC ARTIST 01");
	await page.evaluate(() => sessionStorage.removeItem("htmx-history-cache"));
	const restored = await holdResponse(
		page,
		(url) => url.searchParams.get("q") === "No Such Record",
	);
	let searched = false;
	page.on("request", (request) => {
		searched ||= new URL(request.url()).searchParams.get("q") === "zzzq";
	});
	await field.fill("zzzq");
	await page.goBack();
	await restored.request;
	// Outlast the typing pause while the search page is still on show.
	await page.waitForTimeout(900);
	restored.release();

	await expectSearchShown(page, "No Such Record", "No artist matches that.");
	expect(searched).toBe(false);

	// Typing searches again once the earlier page is on show.
	await field.fill("Synthetic");
	await expectSearchShown(page, "Synthetic", "SYNTHETIC ARTIST 01");
});

test("a search waiting for an opened result does not start while Back fetches", async ({
	page,
}) => {
	await page.goto("/search?q=No+Such+Record");
	await waitForPageScripts(page);
	const field = searchField(page);
	await field.fill("Synthetic");
	await expectSearchShown(page, "Synthetic", "SYNTHETIC ARTIST 01");
	await page.evaluate(() => sessionStorage.removeItem("htmx-history-cache"));
	const opened = await holdResponse(page, (url) =>
		url.pathname.startsWith("/artists/synthetic-artist-01"),
	);
	const restored = await holdResponse(
		page,
		(url) => url.searchParams.get("q") === "No Such Record",
	);
	let searched = false;
	page.on("request", (request) => {
		searched ||= new URL(request.url()).searchParams.get("q") === "zzzq";
	});
	await field.fill("zzzq");
	await page
		.getByRole("link", { name: /^SYNTHETIC ARTIST 01/ })
		.first()
		.click();
	await opened.request;
	// Outlast the typing pause, so that the search waits for the opened result.
	await page.waitForTimeout(900);
	await page.goBack();
	await restored.request;
	await page.waitForTimeout(500);
	restored.release();
	opened.release();

	await expectSearchShown(page, "No Such Record", "No artist matches that.");
	expect(searched).toBe(false);
});

test("a late search reply leaves the next page alone", async ({ page }) => {
	await page.goto("/search?q=No+Such+Record");
	await waitForPageScripts(page);
	const late = await holdResponse(
		page,
		(url) => url.searchParams.get("q") === "zzzq",
	);
	await searchField(page).fill("zzzq");
	await late.request;
	await page
		.getByRole("navigation")
		.getByRole("link", { name: "ARTISTS", exact: true })
		.first()
		.click();
	await expect(page).toHaveURL(/\/artists$/);
	late.release();
	await page.waitForTimeout(500);
	await expect(page).toHaveURL(/\/artists$/);
	await expect(page).toHaveTitle("Artists - WGA");
});
