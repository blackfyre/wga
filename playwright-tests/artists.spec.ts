import { expect, type Page, test } from "@playwright/test";
import {
	expectControlKeepsFocus,
	expectDebouncedSearch,
	expectHistoryMatchesEachSearchState,
	expectLateEditSurvivesSwap,
	expectLateReplyKeepsRestoredState,
	expectNavigationAndHistoryUseStateValues,
	expectTypingSupersedesControl,
	expectTypingSurvivesInFlightSwap,
	type TextSearch,
} from "./helpers/text-search";

const viewports = [
	{ width: 390, height: 900 },
	{ width: 834, height: 900 },
	{ width: 1440, height: 900 },
] as const;

async function assertNoHorizontalOverflow(page: Page) {
	const dimensions = await page.evaluate(() => ({
		clientWidth: document.documentElement.clientWidth,
		scrollWidth: document.documentElement.scrollWidth,
	}));
	expect(dimensions.scrollWidth).toBeLessThanOrEqual(dimensions.clientWidth);
}

test("artist index renders its heading, kicker, and alphabet", async ({
	page,
}) => {
	await page.goto("/artists");

	await expect(page.locator("#artists h1")).toHaveText("Artists");
	await expect(page.getByText("01 — ARTIST INDEX")).toBeVisible();
	await expect(page.getByText("10 ARTISTS")).toBeVisible();

	const alphabet = page.locator("nav[aria-label='Filter artists by letter']");
	await expect(alphabet.getByRole("link", { name: "ALL" })).toBeVisible();
	// The synthetic fixture only publishes artists whose names begin with S.
	await expect(
		alphabet.getByRole("link", { name: "S", exact: true }),
	).toHaveAttribute("href", /letter=S/);
	await expect(alphabet.locator("span[aria-disabled='true']")).toHaveCount(25);
});

test("artist index combines name and school filters", async ({ page }) => {
	await page.emulateMedia({ reducedMotion: "reduce" });
	await page.goto("/artists");

	// Name query filter.
	await page
		.getByRole("searchbox", { name: "NAME CONTAINS" })
		.fill("Artist 04");
	await expect(page).toHaveURL(/q=Artist\+04/);
	await expect(page.locator("#artists")).toContainText("SYNTHETIC ARTIST 04");
	await expect(page.locator("#artists")).not.toContainText(
		"SYNTHETIC ARTIST 01",
	);

	// A school filter combines with the name query.
	await page.getByLabel("SCHOOL").selectOption("bohemian");
	await expect(page).toHaveURL(/school=bohemian/);
	await expect(page).toHaveURL(/q=Artist\+04/);
	await expect(page.locator("#artists")).toContainText("SYNTHETIC ARTIST 04");
	await expect(page.locator("#artists")).not.toContainText(
		"SYNTHETIC ARTIST 05",
	);

	// Clicking a letter preserves the school filter and resets the page.
	await page.getByRole("link", { name: "S", exact: true }).click();
	await expect(page).toHaveURL(/letter=S/);
	await expect(page).toHaveURL(/school=bohemian/);
	await expect(page.locator("#artists")).toContainText("SYNTHETIC ARTIST 04");
});

test("artist index filters by explicit birth range", async ({ page }) => {
	await page.goto("/artists?born_from=1805&born_to=1810");

	await expect(page.locator("#artists")).toContainText("SYNTHETIC ARTIST 05");
	await expect(page.locator("#artists")).toContainText("SYNTHETIC ARTIST 10");
	await expect(page.locator("#artists")).not.toContainText(
		"SYNTHETIC ARTIST 04",
	);
	await expect(page.getByText(/6 ARTISTS/)).toBeVisible();
});

test("a name search does not turn the untouched birth range into a filter", async ({
	page,
}) => {
	await page.goto("/artists");
	await page
		.getByRole("searchbox", { name: "NAME CONTAINS" })
		.fill("Artist 04");

	await expect(page).toHaveURL(/\/artists\?q=Artist\+04$/);
	await expect(page.locator("#artists")).not.toContainText("· BORN");
});

test.describe("without JavaScript", () => {
	test.use({ javaScriptEnabled: false });

	test("the filter form does not apply the untouched birth range", async ({
		page,
	}) => {
		await page.goto("/artists");
		await page.getByRole("searchbox", { name: "NAME CONTAINS" }).fill("Artist");
		await page.getByRole("button", { name: "APPLY FILTERS" }).click();

		await expect(page).toHaveURL(/q=Artist/);
		await expect(page.getByText(/10 ARTISTS/)).toBeVisible();
		await expect(page.locator("#artists")).not.toContainText("· BORN");
	});
});

test("artist index toggles grid and list views and cycles sort", async ({
	page,
}) => {
	await page.goto("/artists");

	await expect(page.locator("#artists ul[data-kbd-list]")).toBeVisible();
	await expect(page.locator("#artists table")).toHaveCount(0);

	await page.getByRole("link", { name: "LIST", exact: true }).click();
	await expect(page).toHaveURL(/view=list/);
	await expect(page.locator("#artists table")).toBeVisible();
	await expect(page.locator("#artists table[data-kbd-list]")).toBeVisible();
	await expect(page.locator("#artists table caption")).toHaveText(
		"Artists in the collection",
	);
	for (const header of ["NAME", "DATES", "SCHOOL", "PERIOD", "FORM"]) {
		await expect(
			page.locator("#artists table thead th", { hasText: header }),
		).toBeVisible();
	}

	await page.getByRole("link", { name: /SORT: A–Z/ }).click();
	await expect(page).toHaveURL(/sort=za/);
	await page.getByRole("link", { name: /SORT: Z–A/ }).click();
	await expect(page).toHaveURL(/sort=birth/);
	await page.getByRole("link", { name: /SORT: BIRTH YEAR/ }).click();
	await expect(page).toHaveURL(/view=list/);
	await expect(page).not.toHaveURL(/sort=/);
});

test("artist index shows an honest empty state with reset", async ({
	page,
}) => {
	await page.goto("/artists?q=does-not-exist-anywhere");

	await expect(page.getByText("No artists match these filters.")).toBeVisible();
	await expect(
		page.getByRole("link", { name: /RESET FILTERS/ }),
	).toHaveAttribute("href", "/artists");
	await page.getByRole("link", { name: /RESET FILTERS/ }).click();
	await expect(page).toHaveURL("/artists");
	await expect(page.getByText("10 ARTISTS")).toBeVisible();
});

test("artist index highlights matched names as escaped text", async ({
	page,
}) => {
	await page.goto("/artists?q=Synthetic%20Artist%2002");

	await expect(page.locator("#artists mark")).toHaveText("SYNTHETIC ARTIST 02");
	const markHtml = await page.locator("#artists mark").first().innerHTML();
	expect(markHtml).not.toContain("<");
	expect(markHtml).not.toContain(">");
});

test("artist index responds by keyboard and resets after HTMX swaps", async ({
	page,
}) => {
	await page.emulateMedia({ reducedMotion: "reduce" });
	await page.goto("/artists");

	await page.waitForFunction(
		() => document.documentElement.dataset.keyboardNavigationReady === "true",
	);
	await page.keyboard.press("j");
	await expect(page.locator("#artists li[data-kbd-caret]")).toHaveCount(1);

	// A filter swap replaces #artists and clears the stale caret state.
	await page.getByLabel("SCHOOL").selectOption("bohemian");
	await expect(page.locator("#artists")).toContainText("SYNTHETIC ARTIST 04");
	await expect(page.locator("#artists li[data-kbd-caret]")).toHaveCount(0);
});

test("artist index composes without overflow across viewports", async ({
	page,
}) => {
	for (const viewport of viewports) {
		await page.setViewportSize({
			width: viewport.width,
			height: viewport.height,
		});
		await page.goto("/artists");
		await expect(page.locator("#artists h1")).toBeVisible();
		const columns = await page
			.locator("#artists ul[data-kbd-list]")
			.evaluate(
				(element) =>
					getComputedStyle(element).gridTemplateColumns.split(" ").length,
			);
		expect(columns).toBe(viewport.width >= 768 ? 3 : 2);
		await assertNoHorizontalOverflow(page);
	}
});

test("artist index honours dark theme and reduced motion", async ({ page }) => {
	await page.emulateMedia({ colorScheme: "dark", reducedMotion: "reduce" });
	await page.goto("/artists");
	await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
	await expect(page.locator("#artists h1")).toBeVisible();
	const school = page.getByLabel("SCHOOL");
	await expect(school).toHaveCSS("color-scheme", "dark");
	await school.focus();
	await expect(school).toBeFocused();
});

test("artist index reflows at 200% text (400% reflow) without overflow", async ({
	page,
}) => {
	await page.setViewportSize({ width: 390, height: 844 });
	await page.goto("/artists");
	await page.evaluate(() => {
		document.documentElement.style.fontSize = "2em";
	});
	await assertNoHorizontalOverflow(page);
	await expect(page.getByRole("main")).toBeVisible();
});

test.describe("artist index without JavaScript", () => {
	test.use({ javaScriptEnabled: false });

	test("submits native school and period controls as an ordinary GET form", async ({
		page,
	}) => {
		await page.goto("/artists");
		const school = page.getByLabel("SCHOOL");
		await school.focus();
		await page.keyboard.press("b");
		await expect(school).toBeFocused();
		await expect(school.locator("option:checked")).toHaveText(/^B/);
		await school.selectOption("bohemian");
		const period = page.getByLabel("PERIOD");
		const firstPeriod = period.locator("option").nth(1);
		const periodValue = await firstPeriod.getAttribute("value");
		const periodLabel = await firstPeriod.textContent();
		if (!periodValue || !periodLabel) {
			throw new Error("expected the artist index to supply a period option");
		}
		await period.selectOption(periodValue);
		await page.getByRole("button", { name: "APPLY FILTERS" }).focus();
		await page.keyboard.press("Enter");
		await expect(page).toHaveURL(/school=bohemian/);
		await expect(page).toHaveURL(/period=[^&]+/);
		await expect(page.getByLabel("SCHOOL")).toHaveValue("bohemian");
		await expect(period.locator("option:checked")).toHaveText(periodLabel);
	});

	test("keeps ordinary form and letter navigation", async ({ page }) => {
		await page.emulateMedia({ reducedMotion: "reduce" });
		await page.goto("/artists");

		await expect(page.locator("#artists h1")).toHaveText("Artists");
		await expect(page.locator("form#artist-filters")).toHaveAttribute(
			"action",
			"/artists",
		);
		await expect(page.getByLabel("SCHOOL")).toHaveCount(1);
		await expect(page.getByLabel("PERIOD")).toHaveCount(1);

		await page
			.locator("form#artist-filters input[type='search']")
			.fill("Synthetic Artist 02");
		await page.getByRole("button", { name: "APPLY FILTERS" }).click();
		await expect(page).toHaveURL(/q=Synthetic\+Artist\+02/);
		await expect(page.locator("#artists")).toContainText("SYNTHETIC ARTIST 02");

		await page.getByRole("link", { name: "S", exact: true }).click();
		await expect(page).toHaveURL(/letter=S/);
	});
});

function artistIndexTextSearch(page: Page): TextSearch {
	return {
		page,
		field: page.locator("#artist-name"),
		param: "q",
		path: "/artists",
	};
}

test("artist index debounces typing and keeps input across its own swaps", async ({
	page,
}) => {
	await page.goto("/artists");
	const search = artistIndexTextSearch(page);

	await expectDebouncedSearch(search, "zzzq");
	await expectNavigationAndHistoryUseStateValues(search, "zzzq", () =>
		page.getByRole("link", { name: "RESET FILTERS →" }).click(),
	);
});

test("artist index keeps characters typed while a search is in flight", async ({
	page,
}) => {
	await page.goto("/artists");

	await expectTypingSurvivesInFlightSwap(
		artistIndexTextSearch(page),
		"zz",
		"zq",
	);
});

test("artist index history restores each earlier query", async ({ page }) => {
	await page.goto("/artists");

	await expectHistoryMatchesEachSearchState(
		artistIndexTextSearch(page),
		"zz",
		"zq",
	);
});

test("a late artist search reply leaves the page reached with Back alone", async ({
	page,
}) => {
	await page.goto("/artists");
	await expectLateReplyKeepsRestoredState(
		artistIndexTextSearch(page),
		"zz",
		"zzzq",
	);
});

test("artist index letter swaps update the document title", async ({
	page,
}) => {
	await page.goto("/artists");
	await expect(page).toHaveTitle("Artists - WGA");

	await page.getByRole("link", { name: "S", exact: true }).click();
	await expect(page).toHaveURL(/letter=S/);
	await expect(page).toHaveTitle("Artists · Letter S - WGA");
});

test("typing while a letter response is loading replaces the old artists", async ({
	page,
}) => {
	await page.goto("/artists");

	await expectTypingSupersedesControl(
		artistIndexTextSearch(page),
		page.getByRole("link", { name: "S", exact: true }),
		"zzzq",
		page.getByText("No artists match these filters."),
	);
});

test("artist index controls keep keyboard focus after each swap", async ({
	page,
}) => {
	await page.goto("/artists");
	for (const id of [
		"artists-letter-S",
		"artists-letter-all",
		"artists-view-list",
		"artists-view-grid",
	]) {
		await expectControlKeepsFocus(page, page.locator(`#${id}`));
	}
});

test("a school chosen just before a view swap is still applied", async ({
	page,
}) => {
	await page.goto("/artists");
	const school = page.locator("#artist-school");
	const value = await school.evaluate(
		(element) => (element as HTMLSelectElement).options[1].value,
	);
	await expectLateEditSurvivesSwap(
		page,
		page.locator("#artists-view-list"),
		school,
		{ value },
		"school",
		value,
	);
});
