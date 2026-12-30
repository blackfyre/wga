# Proposal

## Why

On the glossary, choosing a letter, clearing the search or pressing Enter drops keyboard focus to the top of the document. A keyboard or screen-reader visitor has to travel through the header again after every step.

HTMX returns focus after a swap only when the focused element has an `id` that also exists in the new content. The glossary letters have none, and `CLEAR SEARCH →` has no counterpart once the search is cleared. `ALL` is not enhanced, and the search form's `hx-trigger` omits `submit`, so both load a full page.

The letter, view, sort, year and preset controls on the other listing pages, and the artwork-search filter options, lack ids in the same way.

## What Changes

- Glossary letters have stable ids, and `ALL` is enhanced like the other letters.
- `CLEAR SEARCH →` moves focus to the search field.
- Enter searches in place in the glossary, artist index, Dual Mode and guestbook search fields.
- The equivalent controls on the artist index, Dual Mode, guestbook and Timeline, and the artwork-search filter options, have stable ids.
- Out of scope: controls inside the results that the loading skeleton hides (the artwork-search sort, view and paging controls and the artist-index sort and paging controls), and controls that disappear with their own swap. They lose focus for other reasons.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `glossary-browsing`: Enter and clearing the search keep the visitor in place.
- `public-page-experience`: adds a requirement for focus across filter-control swaps.

## Impact

- Templ pages and `components.ChipGroup`; `dto.ChipOption` gains an optional id.
- The glossary handler reads `HX-Trigger` to recognise the clear link.
- `resources/js/text-search.ts`, Go tests and Playwright specs. No route, persisted data, configuration or dependency changes.
