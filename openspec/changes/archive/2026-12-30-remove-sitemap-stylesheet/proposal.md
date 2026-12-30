# Proposal

## Why

The sitemap index and its child sitemaps reference an XSL stylesheet so that a browser shows them as a styled page. Browsers are removing XSLT: Chromium 161 no longer applies the stylesheet, so the styled view the specification requires can no longer be delivered. Crawlers ignore the stylesheet.

## What Changes

- The sitemap index and child sitemaps no longer reference a stylesheet. Their XML data stays the same.
- `/sitemap.xsl` is no longer served and answers with the ordinary not-found response.
- **BREAKING** for people who open a sitemap in a browser: they see the browser's own XML view instead of a styled list of links.
- `@playwright/test` moves to 1.66, whose Chromium no longer supports XSLT, so the browser suite tests the behaviour visitors get.

Non-goals: a replacement HTML sitemap page, and any change to which URLs the sitemaps contain.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `sitemap-publication`: the browser-readable presentation requirement is removed, and the index publication requirement states that the sitemaps reference no stylesheet.

## Impact

- Sitemap generation, the static routes, and the read-admission classification of `/sitemap.xsl`, with their tests.
- `package.json` and `bun.lock` for `@playwright/test`.
- Already published sitemap files keep the reference until the next successful generation, which runs when the application starts.
