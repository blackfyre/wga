import { expect, test } from "@playwright/test";

test("serves the sitemap index and a child sitemap as plain XML", async ({
	request,
}) => {
	const index = await request.get("/sitemap.xml");
	expect(index.ok()).toBe(true);
	expect(index.headers()["content-type"]).toContain("xml");
	const indexXML = await index.text();
	expect(indexXML).toContain("<sitemapindex");
	expect(indexXML).not.toContain("xml-stylesheet");

	const childURL = indexXML.match(/<loc>([^<]*\/sitemap\/[^<]+)<\/loc>/)?.[1];
	expect(childURL).toBeTruthy();
	const child = await request.get(new URL(childURL ?? "").pathname);
	expect(child.ok()).toBe(true);
	expect(child.headers()["content-type"]).toContain("xml");
	const childXML = await child.text();
	expect(childXML).toContain("<urlset");
	expect(childXML).not.toContain("xml-stylesheet");
});

test("opens the sitemap in a browser and no longer serves a stylesheet", async ({
	page,
	request,
}) => {
	const response = await page.goto("/sitemap.xml");
	expect(response?.ok()).toBe(true);
	await expect(page.locator("body")).toContainText("/sitemap/");
	expect((await request.get("/sitemap.xsl")).status()).toBe(404);
});
