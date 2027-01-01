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

// Dual mode markup contract. The 1080px narrow gate and the `[data-wide]`
// override are CSS-driven (.wga-dual-narrow / .wga-dual-split / .wga-dual-bar);
// the owning serial integration supplies that stylesheet. Until then these
// checks assert the deterministic markup the CSS keys on: two independently
// addressable panes, the narrow notice and its override link, and ordinary
// no-JavaScript links and forms for the per-pane index controls.

const artistOnePath = "/artists/synthetic-artist-01-ad32608c6e36b2e";
const artistOneArtworkPath =
	"/artists/synthetic-artist-01-ad32608c6e36b2e/synthetic-artwork-01-01-2225c982be1af02";
const curatedArtistPath = "/artists/synthetic-artist-02-2236bdd57f7492e";
const curatedSelectionPath =
	"/artists/synthetic-artist-02-2236bdd57f7492e/selections/5ef9746d522357d";

async function settleEntryAnimation(page: Page) {
	await expect(page.locator("main#mc-area")).toHaveCSS("transform", "none");
}

test("dual mode renders two independent panes and the narrow notice", async ({
	page,
}) => {
	await page.setViewportSize({ width: 834, height: 900 });
	await page.goto("/dual-mode");

	const root = page.locator("#dual-area");
	await expect(root).toHaveAttribute("class", /wga-dual/);
	await expect(root).not.toHaveAttribute("data-wide", "");

	await expect(page.locator("#dual-left")).toHaveCount(1);
	await expect(page.locator("#dual-right")).toHaveCount(1);

	const narrow = page.locator(".wga-dual-narrow");
	await expect(narrow).toHaveCount(1);
	await expect(
		narrow.getByRole("heading", { name: "This mode needs a wide screen" }),
	).toBeVisible();
	await expect(
		narrow.locator("a", { hasText: "OPEN IT ANYWAY" }),
	).toHaveAttribute("href", "/dual-mode?wide=1");
	await expect(
		narrow.locator("a", { hasText: "LEAVE DUAL MODE" }),
	).toHaveAttribute("href", "/artists");
});

test("the wide override is explicit and reversible in the URL", async ({
	page,
}) => {
	await page.goto("/dual-mode?wide=1");
	await expect(page.locator("#dual-area")).toHaveAttribute("data-wide", "");

	// Leaving dual mode is an ordinary link back to the collection.
	await expect(
		page.locator(".wga-dual-bar a", { hasText: "EXIT" }),
	).toHaveAttribute("href", "/artists");
});

test("both panes default to the artist index with independent filters", async ({
	page,
}) => {
	await page.goto("/dual-mode?wide=1");

	await expect(
		page.locator("#dual-left").getByRole("heading", { name: "Artists" }),
	).toBeVisible();
	await expect(
		page.locator("#dual-right").getByRole("heading", { name: "Artists" }),
	).toBeVisible();

	// The per-pane index form is a plain GET form so filtering works without
	// JavaScript; htmx only enhances it.
	for (const side of ["left", "right"]) {
		const form = page.locator(`form#dual-filters-${side}`);
		await expect(form).toHaveAttribute("action", "/dual-mode");
		await expect(form).toHaveAttribute("method", "GET");
		await expect(form.getByLabel("SCHOOL")).toHaveCount(1);
		await expect(form.getByLabel("PERIOD")).toHaveCount(1);
	}
	await page
		.locator("#dual-left")
		.getByLabel("SCHOOL")
		.selectOption("bohemian");
	await expect(page).toHaveURL(/l_school=bohemian/);
	await expect(page).not.toHaveURL(/r_school=/);
});

test("an artist and its work render as complete records with citations", async ({
	page,
}) => {
	await page.goto(
		`/dual-mode?left=${encodeURIComponent(artistOnePath)}&right=${encodeURIComponent(artistOneArtworkPath)}&wide=1`,
	);

	await expect(
		page.locator("#dual-left").getByRole("heading", {
			name: "Synthetic Artist 01",
		}),
	).toBeVisible();
	await expect(page.locator("#dual-left")).toContainText("CITE THIS RECORD");
	await expect(page.locator("#dual-left")).toContainText("BIOGRAPHY");

	await expect(
		page.locator("#dual-right").getByRole("heading", {
			name: "Synthetic Artwork 01-01",
		}),
	).toBeVisible();
	await expect(page.locator("#dual-right")).toContainText("THIS REPRODUCTION");
	await expect(page.locator("#dual-right")).toContainText("CLICK TO ZOOM");
	await expect(page.locator("#dual-right")).toContainText("ACCESSED");
	await expect(page.locator("#dual-right")).not.toContainText("IMAGE SIZE");
	await expect(page.locator("#dual-right")).toContainText("CITE THIS RECORD");
});

test("each pane keeps its own routing toggle and the bar swaps windows", async ({
	page,
}) => {
	await page.goto(
		`/dual-mode?left=${encodeURIComponent(artistOnePath)}&wide=1`,
	);

	// Link routing is a per-pane state toggle rendered as an ordinary link with
	// selected-link semantics (aria-current), not a toggle button (aria-pressed).
	await expect(page.locator("#dual-left a[aria-pressed]")).toHaveCount(0);
	await expect(
		page
			.locator("#dual-left", { hasText: "LINKS OPEN IN" })
			.locator("a[aria-current]"),
	).toHaveCount(1);

	// The top bar exposes the global swap action as a link carrying full state.
	await expect(
		page.locator(".wga-dual-bar a", { hasText: "SWAP WINDOWS" }),
	).toHaveAttribute("href", /^\/dual-mode/);
});

test("dual share URL restores independent pane paths and routing while retiring sizes", async ({
	page,
}) => {
	const url = `/dual-mode?wide=1&left=${encodeURIComponent(artistOnePath)}&right=${encodeURIComponent(artistOneArtworkPath)}&l_size=small&r_size=large&left_render_to=left`;
	await page.goto(url);
	await expect(page).toHaveURL(/wide=1/);
	await expect(page).not.toHaveURL(/(?:l|r)_size=/);
	await expect(page.locator("#dual-left")).toContainText("SYNTHETIC ARTIST 01");
	await expect(page.locator("#dual-right")).toContainText(
		"Synthetic Artwork 01-01",
	);
	await expect(page.locator("#dual-left a[aria-current]")).toHaveCount(1);
	expect(
		await page.locator("#dual-right a[aria-current]").count(),
	).toBeGreaterThan(0);
	await page.reload();
	await expect(page.locator("#dual-left")).toContainText("SYNTHETIC ARTIST 01");
	await expect(page.locator("#dual-right")).toContainText(
		"Synthetic Artwork 01-01",
	);
});

test("curated selections use namespaced contents and stay in their current pane", async ({
	page,
}) => {
	await page.goto(
		`/dual-mode?wide=1&left=${encodeURIComponent(curatedArtistPath)}&right=${encodeURIComponent(curatedArtistPath)}`,
	);
	for (const side of ["left", "right"]) {
		const pane = page.locator(`#dual-${side}`);
		const contents = pane.getByRole("navigation", { name: "On this page" });
		await expect(contents).toBeVisible();
		await expect(
			contents.getByRole("link", { name: "Biography" }),
		).toHaveAttribute("href", `#dual-${side}-biography`);
		await expect(
			contents.getByRole("link", { name: "Cite This Record" }),
		).toHaveAttribute("href", `#dual-${side}-citation`);
	}
	expect(
		await page.locator("[id]").evaluateAll((elements) => {
			const ids = elements.map((element) => element.id).filter(Boolean);
			return ids.length === new Set(ids).size;
		}),
	).toBe(true);

	const left = page.locator("#dual-left");
	const open = left
		.locator(`a[href*="${encodeURIComponent(curatedSelectionPath)}"]`)
		.first();
	await expect(open).toHaveAttribute(
		"href",
		new RegExp(`left=${encodeURIComponent(curatedSelectionPath)}`),
	);
	await open.focus();
	await page.keyboard.press("Enter");
	await expect(left).toContainText("21 — SELECTION");
	await expect(left).toContainText("SELECTED WORKS");
	await expect(left).toContainText("OTHER SELECTIONS");
	await expect(left).toContainText("CITE THIS RECORD — BIBTEX");
	await expect(page.locator("#dual-right")).toContainText("BIOGRAPHY");
});

function biographyLink(page: Page, side: string, name: string) {
	return page
		.locator(`#dual-${side}-biography + .content a`, { hasText: name })
		.first();
}

test("biography record links open in the pane chosen by link routing", async ({
	page,
}) => {
	await page.goto(
		`/dual-mode?wide=1&left=${encodeURIComponent(artistOnePath)}&right=${encodeURIComponent(artistOneArtworkPath)}`,
	);
	const left = page.locator("#dual-left");
	const right = page.locator("#dual-right");
	const link = biographyLink(page, "left", "Synthetic Artist 02");
	const routedHref = `/dual-mode?wide=1&left=${encodeURIComponent(artistOnePath)}&right=${encodeURIComponent(curatedArtistPath)}`;
	await expect(link).toHaveAttribute("href", routedHref);
	await expect(link).toHaveAttribute("hx-target", "#dual-right");
	await settleEntryAnimation(page);
	await link.click();
	await expect(
		right.getByRole("heading", { name: "Synthetic Artist 02", level: 2 }),
	).toBeVisible();
	await expect(
		left.getByRole("heading", { name: "Synthetic Artist 01" }),
	).toBeVisible();
	await expect(page).toHaveURL(routedHref);
});

test("biography record links can open in the same pane", async ({ page }) => {
	await page.goto(
		`/dual-mode?wide=1&left=${encodeURIComponent(artistOnePath)}&right=${encodeURIComponent(artistOneArtworkPath)}&left_render_to=left`,
	);
	const left = page.locator("#dual-left");
	const right = page.locator("#dual-right");
	const link = biographyLink(page, "left", "Synthetic Artist 02");
	await expect(link).toHaveAttribute("hx-target", "#dual-left");
	await settleEntryAnimation(page);
	await link.click();
	await expect(
		left.getByRole("heading", { name: "Synthetic Artist 02", level: 2 }),
	).toBeVisible();
	await expect(
		right.getByRole("heading", { name: "Synthetic Artwork 01-01" }),
	).toBeVisible();
	expect(page.url()).toContain(`left=${encodeURIComponent(curatedArtistPath)}`);
	expect(page.url()).toContain(
		`right=${encodeURIComponent(artistOneArtworkPath)}`,
	);
});

test.describe("dual mode without JavaScript", () => {
	test.use({ javaScriptEnabled: false });

	test("follows a biography record link to the routed dual mode URL", async ({
		page,
	}) => {
		await page.goto(
			`/dual-mode?wide=1&left=${encodeURIComponent(artistOnePath)}`,
		);
		const link = biographyLink(page, "left", "Synthetic Artist 02");
		const routedHref = `/dual-mode?wide=1&left=${encodeURIComponent(artistOnePath)}&right=${encodeURIComponent(curatedArtistPath)}`;
		await expect(link).toHaveAttribute("href", routedHref);
		await settleEntryAnimation(page);
		await link.click();
		await expect(page).toHaveURL(routedHref);
		await expect(
			page
				.locator("#dual-right")
				.getByRole("heading", { name: "Synthetic Artist 02", level: 2 }),
		).toBeVisible();
	});

	test("submits pane-prefixed native filters independently", async ({
		page,
	}) => {
		await page.goto("/dual-mode?wide=1");
		const leftForm = page.locator("form#dual-filters-left");
		await leftForm.getByLabel("SCHOOL").selectOption("bohemian");
		await leftForm.getByRole("button", { name: "APPLY FILTERS" }).focus();
		await page.keyboard.press("Enter");
		await expect(page).toHaveURL(/l_school=bohemian/);
		await expect(page).not.toHaveURL(/r_school=/);
	});

	test("keeps ordinary index links and a GET filter form", async ({ page }) => {
		await page.goto("/dual-mode");

		await expect(page.locator("#dual-left")).toHaveCount(1);
		await expect(page.locator("#dual-right")).toHaveCount(1);

		await expect(page.locator("form#dual-filters-left")).toHaveAttribute(
			"action",
			"/dual-mode",
		);
		await expect(
			page.locator(".wga-dual-bar a", { hasText: "SWAP WINDOWS" }),
		).toHaveAttribute("href", /^\/dual-mode/);

		const link = page
			.locator("#dual-left a", { hasText: "SYNTHETIC ARTIST 01" })
			.first();
		await expect(link).toHaveAttribute(
			"href",
			`/dual-mode?right=${encodeURIComponent(artistOnePath)}`,
		);
		await settleEntryAnimation(page);
		await link.click();
		await expect(page).toHaveURL(
			`/dual-mode?right=${encodeURIComponent(artistOnePath)}`,
		);
		await expect(
			page.locator("#dual-right").getByRole("heading", {
				name: "Synthetic Artist 01",
			}),
		).toBeVisible();
	});

	test("opens a curated selection in the same pane through ordinary links", async ({
		page,
	}) => {
		await page.goto(
			`/dual-mode?wide=1&left=${encodeURIComponent(curatedArtistPath)}`,
		);
		const left = page.locator("#dual-left");
		const open = left.getByRole("link", { name: /OPEN SELECTION/ }).first();
		await expect(open).toHaveAttribute("href", /left=/);
		await settleEntryAnimation(page);
		await open.click();
		await expect(page).toHaveURL(/left=.*selections/);
		await expect(left).toContainText("21 — SELECTION");
	});
});

for (const width of [390, 834, 1440]) {
	test(`dual mode has no document overflow at ${width}px`, async ({ page }) => {
		await page.setViewportSize({ width, height: 900 });
		await page.goto("/dual-mode?wide=1");
		const overflow = await page.evaluate(
			() => document.documentElement.scrollWidth > window.innerWidth,
		);
		expect(overflow).toBe(false);
	});
}

test("dual pane route target changes preserve the opposite pane through history", async ({
	page,
}) => {
	await page.goto(
		`/dual-mode?wide=1&left=${encodeURIComponent(artistOnePath)}&right=${encodeURIComponent(artistOneArtworkPath)}`,
	);
	const opposite = page.locator("#dual-right");
	const oppositeHeading = opposite.getByRole("heading", {
		name: "Synthetic Artwork 01-01",
	});
	await expect(oppositeHeading).toBeVisible();
	await expect(opposite).toContainText("THIS REPRODUCTION");
	const initialURL = page.url();
	const target = page.locator("#dual-left a[aria-current]").first();
	const targetHref = await target.getAttribute("href");
	expect(targetHref).toMatch(/left_render_to=/);
	await target.click();
	await expect(page).toHaveURL(/left_render_to=/);
	expect(page.url()).toContain(
		`right=${encodeURIComponent(artistOneArtworkPath)}`,
	);
	await expect(oppositeHeading).toBeVisible();
	await expect(opposite).toContainText("THIS REPRODUCTION");
	await page.goBack();
	await expect(page).toHaveURL(initialURL);
	await expect(oppositeHeading).toBeVisible();
	await expect(opposite).toContainText("THIS REPRODUCTION");
});

for (const pane of [
	{ side: "left", prefix: "l" },
	{ side: "right", prefix: "r" },
]) {
	test(`a name search in the ${pane.side} pane does not filter by the untouched birth range`, async ({
		page,
	}) => {
		await page.goto("/dual-mode");
		const area = page.locator(`#dual-${pane.side}`);
		await area.locator(`input[name='${pane.prefix}_q']`).fill("Artist 04");

		await expect(page).toHaveURL(new RegExp(`${pane.prefix}_q=Artist\\+04`));
		await expect(area).toContainText("1 ARTIST");
		await expect(area).not.toContainText("· BORN");
		expect(page.url()).not.toContain("_born_");
	});
}

function dualModeArtistIndexTextSearch(page: Page): TextSearch {
	return {
		page,
		field: page.locator("#l-name"),
		param: "l_q",
		path: "/dual-mode",
	};
}

test("dual mode artist index debounces typing and keeps input across its own swaps", async ({
	page,
}) => {
	await page.goto("/dual-mode?wide=1");
	const search = dualModeArtistIndexTextSearch(page);

	await expectDebouncedSearch(search, "zzzq");
	await expectNavigationAndHistoryUseStateValues(search, "zzzq", () =>
		page.getByRole("link", { name: "RESET BOTH" }).click(),
	);
});

test("dual mode artist index keeps characters typed while a search is in flight", async ({
	page,
}) => {
	await page.goto("/dual-mode?wide=1");

	await expectTypingSurvivesInFlightSwap(
		dualModeArtistIndexTextSearch(page),
		"zz",
		"zq",
	);
});

test("dual mode artist index history restores each earlier query", async ({
	page,
}) => {
	await page.goto("/dual-mode?wide=1");

	await expectHistoryMatchesEachSearchState(
		dualModeArtistIndexTextSearch(page),
		"zz",
		"zq",
	);
});

test("typing while a letter response is loading replaces the old pane index", async ({
	page,
}) => {
	await page.goto("/dual-mode?wide=1");

	await expectTypingSupersedesControl(
		dualModeArtistIndexTextSearch(page),
		page.locator("#dual-left").getByRole("link", { name: "S", exact: true }),
		"zzzq",
		page.locator("#dual-left").getByText("No artists match these filters."),
	);
});

test("dual mode index controls keep keyboard focus after each swap", async ({
	page,
}) => {
	await page.goto("/dual-mode?wide=1");
	for (const id of [
		"dual-left-letter-S",
		"dual-right-letter-S",
		"dual-left-letter-all",
		"dual-left-view-list",
		"dual-left-view-grid",
		"dual-left-sort",
	]) {
		await expectControlKeepsFocus(page, page.locator(`#${id}`));
	}
});

test("typing in one pane supersedes a record the other pane is loading into it", async ({
	page,
}) => {
	await page.goto(
		`/dual-mode?wide=1&left=${encodeURIComponent(artistOnePath)}`,
	);
	const right = page.locator("#dual-right");
	const record = await holdResponse(page, (url) =>
		(url.searchParams.get("right") ?? "").includes("artwork"),
	);
	await page.locator("#dual-left a.wga-record-card").first().click();
	await record.request;

	await right.locator("#r-name").click();
	await right.locator("#r-name").pressSequentially("zzzq");
	record.release();

	await expect(
		right.getByText("No artists match these filters."),
	).toBeVisible();
	await expect(right.locator("#r-name")).toHaveValue("zzzq");
});
