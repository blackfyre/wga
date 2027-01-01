import { expect, type Page, test } from "@playwright/test";

// These checks also run in Firefox (see playwright.config.ts), which evaluates
// the bootstrap chunk before the document is complete.

const glossaryLetters = (page: Page) =>
	page.locator("a[id^='glossary-letter-']:not([id='glossary-letter-all'])");

async function waitForEnhancement(page: Page) {
	await expect.poll(() => page.evaluate(() => Boolean(window.wga))).toBe(true);
}

// Chooses two letters in place and returns their link ids.
async function chooseTwoLetters(page: Page): Promise<[string, string]> {
	const ids = await glossaryLetters(page).evaluateAll((links) =>
		links.map((link) => link.id),
	);
	expect(ids.length).toBeGreaterThan(1);
	for (const id of ids.slice(0, 2)) {
		await page.locator(`#${id}`).click();
		await expectLetter(page, id);
	}
	return [ids[0], ids[1]];
}

async function expectLetter(page: Page, id: string) {
	const letter = id.replace("glossary-letter-", "");
	await expect(page).toHaveURL(new RegExp(`letter=${letter}`));
	await expect(page.locator(`#${id}`)).toHaveAttribute("aria-current", "page");
	await expect(page.locator("#glossary dt").first()).toHaveText(
		new RegExp(`^\\s*${letter}`, "i"),
	);
}

test("Back and Forward restore a listing that was updated in place", async ({
	page,
}) => {
	await page.goto("/glossary");
	await waitForEnhancement(page);
	const [first, second] = await chooseTwoLetters(page);

	await page.goBack();
	await expectLetter(page, first);
	await page.goForward();
	await expectLetter(page, second);
});

test("Back restores a listing when an image was still loading at start-up", async ({
	page,
}) => {
	let release = () => {};
	const held = new Promise<void>((resolve) => {
		release = resolve;
	});
	await page.route("**/held-image.png", async (route) => {
		await held;
		await route.abort();
	});
	await page.addInitScript(() => {
		document.addEventListener("readystatechange", () => {
			if (document.readyState === "interactive") {
				const image = document.createElement("img");
				image.src = "/held-image.png";
				image.alt = "";
				document.body.append(image);
			}
		});
	});

	await page.goto("/glossary", { waitUntil: "domcontentloaded" });
	await waitForEnhancement(page);
	expect(await page.evaluate(() => document.readyState)).toBe("interactive");
	const [first] = await chooseTwoLetters(page);

	await page.goBack({ waitUntil: "commit" });
	await expectLetter(page, first);
	release();
});

test("Back restores the whole page when the browser no longer holds it", async ({
	page,
}) => {
	await page.goto("/glossary");
	await waitForEnhancement(page);
	const [first] = await chooseTwoLetters(page);
	// HTMX stores the page it leaves as well, so refuse new entries too.
	await page.evaluate(() => {
		sessionStorage.removeItem("htmx-history-cache");
		const setItem = Storage.prototype.setItem;
		Storage.prototype.setItem = function (key, value) {
			if (key === "htmx-history-cache") {
				throw new DOMException("full", "QuotaExceededError");
			}
			setItem.call(this, key, value);
		};
	});

	await page.goBack();
	await expectLetter(page, first);
	await expect(page.locator("#mc-area")).toHaveCount(1);
	await expect(page.getByRole("banner")).toBeVisible();
});

test("a script in an in-place response does not run", async ({ page }) => {
	await page.goto("/glossary");
	await waitForEnhancement(page);
	await page.route(/\/glossary\?letter=/, async (route) => {
		// Playwright does not decode the zstd response that Firefox accepts.
		const response = await route.fetch({
			headers: { ...route.request().headers(), "accept-encoding": "identity" },
		});
		const body = (await response.text()).replace(
			"</h1>",
			"</h1><p>swapped</p><script>window.name = 'ran';</script>",
		);
		await route.fulfill({ contentType: "text/html; charset=utf-8", body });
	});

	await glossaryLetters(page).first().click();
	await expect(page.getByText("swapped", { exact: true })).toBeVisible();
	expect(await page.evaluate(() => window.name)).toBe("");
});
