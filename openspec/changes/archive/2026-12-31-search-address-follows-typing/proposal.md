# Proposal

## Why

On `/search`, typing a new term replaces the results and the document title, but the address and the heading keep the previous term. Reloading or sharing the page loses the typed search. Opening a result and going back shows the previous term in the address, heading and field above the results of the new one.

The archived change `2026-12-31-keep-focus-after-filter-swaps` left the address and heading unchanged until Enter on purpose. This change reverses that decision: the address follows typing, as it does on the artist index.

## What Changes

- A typed search updates the address, heading, document title and results together, and the field keeps focus, caret and text.
- Each paused search adds one history entry, as on the artist index. A search that the address already shows adds none.
- Enter searches in place, as on the artist index, instead of loading the page again.
- A search reply that arrives after the visitor has gone back, forward or to another page is discarded. This guard is shared, so the other listing search forms gain it too.
- Out of scope: the `ALL MATCHING` links, the fields that search covers, and the duplicate history entry that Enter adds on the artist index.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `public-page-experience`: adds requirements for the global search address and for late search replies.

## Impact

- `search.templ`, the search handler and `resources/js/text-search.ts`; Go tests and Playwright specs.
- `/search/results` keeps its route and gains an `HX-Push-Url` response header. No persisted data, configuration or dependency changes.
