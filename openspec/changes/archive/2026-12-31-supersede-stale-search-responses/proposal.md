# Proposal

## Why

On the public listing pages, typing a search while the response to another control is still loading can leave the old results on screen for good. On artwork search, choosing a sort order and then typing reproduces it every time when the sort response is slow: the address names the new search, the results are those of the sort, the field is empty and focus is lost.

The search form and the links around it each replace the whole block, but only the form declares `hx-sync`. HTMX therefore runs both requests. The first response replaces the block, and the second is swapped into the block that is no longer in the document.

## What Changes

- The block, rather than its form, declares the request synchronisation. The form and the links that replace the block share one request slot, so the newest request wins.
- The existing text-search script orders a form edit against another control's request by when the visitor acted, because HTMX sees the edit only after the 500 ms pause.
- The global search form lets a newer search supersede one in flight.
- The heading and address of the global search page stay as they are while typing. No specification requires them to change.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `public-page-experience`: extends the in-progress text-search requirement from requests of one form to every control that replaces the form's block, and to global search.

## Impact

- Templ pages: `artworks.templ`, `artists.templ`, `dual.templ`, `glossary.templ`, `guestbook.templ`, `timeline.templ`, `search.templ`, and the shared itinerary form, which opts out.
- `resources/js/text-search.ts`, and the Dual Mode embedded-link builder in `internal/handlers/dual`.
- Playwright specs for the affected pages. No route, persisted data, configuration or dependency changes.
