import { expect, test } from "@playwright/test";

const secret = "private-link-token";

// Enables the real browser SDK for one page and keeps its envelopes in the
// test: nothing reaches the relay or Sentry, so no server DSN is needed.
for (const { path, route } of [
  { path: `/itineraries/${secret}?stop=1`, route: "/itineraries/{token}" },
  { path: `/postcard?token=${secret}`, route: "/postcard" },
]) {
  test(`browser error events from ${route} carry the route pattern only`, async ({
    page,
    baseURL,
  }) => {
    const envelopes: string[] = [];
    await page.route("**/*", async (intercepted) => {
      const request = intercepted.request();
      const url = new URL(request.url());
      if (url.origin !== new URL(baseURL ?? "").origin) {
        return intercepted.abort("blockedbyclient");
      }
      if (url.pathname === "/diagnostics/browser") {
        envelopes.push(request.postData() ?? "");
        return intercepted.fulfill({ status: 200, body: "{}" });
      }
      if (request.resourceType() !== "document") {
        return intercepted.continue();
      }
      const response = await intercepted.fetch();
      const body = (await response.text()).replace(
        /<meta name="sentry-dsn" content="[^"]*"/,
        '<meta name="sentry-dsn" content="https://public@sentry.invalid/1"',
      );
      return intercepted.fulfill({ response, body });
    });

    await page.goto(path, { referer: `${baseURL}/itineraries/${secret}` });
    await page.waitForFunction(() => "__SENTRY__" in window);
    await page.evaluate(async (address) => {
      await fetch(address);
      history.pushState({}, "", address);
      setTimeout(() => {
        throw new Error(`cannot open ${location.href}`);
      });
    }, path);

    await expect
      .poll(() => envelopes.filter((item) => item.includes("exception")).length)
      .toBe(1);
    const sent = envelopes.join("\n");
    expect(sent).toContain(`cannot open ${baseURL}${route}`);
    expect(sent).toContain('"category":"fetch"');
    expect(sent).toContain('"category":"navigation"');
    expect(sent).not.toContain(secret);
  });
}
