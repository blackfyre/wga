# Design

## Decisions

### Complete HTMX's own start-up instead of loading it earlier

HTMX runs its start-up when it is evaluated if `document.readyState` is `complete`, and otherwise waits for `DOMContentLoaded`. The bootstrap chunk is imported dynamically, so it can be evaluated between the two and the event never comes. A small module reports the document as complete while HTMX is evaluated, then removes the override. The document is already parsed at that point, because module scripts run after parsing.

Alternative: import HTMX statically in the entry script, before `DOMContentLoaded`. Rejected, because HTMX would then handle clicks before the application's own listeners exist, and a failed HTMX download would bypass the recovery for a missing bootstrap chunk.

### One range rule

The artwork-search rule moves to `internal/utils` and takes the limits as arguments: clamp each bound, reorder a reversed pair, and report a bound at its own limit as unset. Dropping an untouched lower bound would let an upper bound alone match unknown years, which are stored as 0, so the repository excludes unknown years whenever either bound is active.

### Guestbook loading appends, and the address keeps the position

`show` remains the position of the last entry shown. The enhanced `LOAD 10 MORE →` request returns only the next ten entries and a new paging row, and HTMX appends them. A full page for the same address renders at most the 100 entries that end at `show`, states the range, and links to the newer entries. The optional `from` records where the visible list starts, so an appended row states the right range.

Alternative: re-render every entry up to `show`. Rejected, because one address could then request the whole archive.

## Risks / Trade-offs

- [The HTMX settings apply in Firefox for the first time, so view transitions are enabled and scripts in responses are removed there] → The Playwright suite is run in Firefox before and after the change, and the results are compared.
- [Reloading after more than 100 entries starts the list later than before the reload] → The page states the range and links to the newer entries.
- [An entry approved between two loads can shift the positions by one] → Accepted; a reload shows the current order.
