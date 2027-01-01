# Design

## Decisions

### The heading is swapped out of band

The response carries the heading beside the results, and HTMX swaps both in one step. The field sits between them and is never replaced, so focus, caret and text need no restoring.

- **Alternative: replace the whole block, as the artist index does.** Rejected. It would need `hx-preserve` and focus restoration for no benefit, because the search page has no other control in its form.

### The server names the new address

The handler sends `HX-Push-Url` only when `HX-Current-URL` does not already name the same search. The comparison uses the trimmed term, so a trailing space or Enter after a pause adds no entry. A visitor who pauses for more than 500 ms between letters gets one entry per pause, as on the artist index.

### A request ends with the page that issued it

HTMX applies a response's address even when the form that asked for it has left the document. It also runs swaps in a view transition, so the old block stays in the document for a moment after Back or after the next page has loaded. `text-search.ts` therefore aborts the block's request as soon as HTMX starts to restore a history entry or to replace the block's surroundings, and again when the block is removed. When a history entry has to be fetched, no search starts until the fetch ends. The script uses HTMX events only, so it does not depend on when HTMX starts.

The block, not the form, owns the request slot, as on the other listings. Opening a result therefore also cancels a search that is still loading.

## Risks / Trade-offs

- [The guard also covers sort, view and paging requests of the other listings] → Those requests share the block's slot, and a late reply to one is as wrong as a late reply to a search.
