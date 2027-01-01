# Proposal

## Why

Three listing behaviours leave a visitor with the wrong records.

- In Firefox, and in Chromium while an image is still loading, Back changes the address but not the listing. HTMX is loaded after the document-ready event, misses its own start-up, and so installs neither its history handler nor the page's HTMX settings.
- The artist index and both Dual Mode artist panes send their birth-year range with every search. The range is applied even when nobody has moved it, which hides every artist whose birth year is unknown. Artwork search already ignores an untouched year range.
- The guestbook opens on the current calendar year even when that year has no approved entry, `CLEAR SEARCH AND YEAR →` returns to that same empty page, and `LOAD 10 MORE →` stays on offer at 100 entries without loading any.

## What Changes

- HTMX start-up always completes, so Back and Forward restore the listing and the declared HTMX settings apply in every browser.
- A birth-year limit that equals the limit of the published range is not a filter. Addresses that carry the full range give the full result. A narrowed range still filters and still excludes unknown birth years.
- Without a chosen year, the guestbook opens on the newest year that has approved entries. The clear link shows all entries. `LOAD 10 MORE →` adds the next entries until none are left, and one response never carries more than 100.
- Out of scope: global search, shared paging or results bars, and other lost keyboard positions.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `public-page-experience`: Back and Forward, and the HTMX settings, do not depend on the browser or on image loading.
- `catalogue-exploration`: an untouched birth-year range is not a filter.
- `guestbook-participation`: opening year, clear link and continued loading.

## Impact

- `resources/js`, the artist index, Dual Mode and artwork-search year handling, the guestbook handler and template, tests and the Playwright workflow, which also installs Firefox for one regression test.
- The guestbook address gains an optional `from` parameter. No persisted data, configuration or dependency changes.
