# Design

## Context

| Block                       | Links that replace it | Before                                  |
| --------------------------- | --------------------- | --------------------------------------- |
| `#artwork-search`           | sort, view, paging    | outside the form's `hx-sync`            |
| `#artists`                  | letters, sort, paging | outside                                 |
| `#dual-left`, `#dual-right` | letters, sort, view   | outside                                 |
| `#glossary`                 | letters               | outside                                 |
| `#guestbook`                | load more, clear      | outside; year links are inside the form |
| `#timeline`                 | presets, paging       | no `hx-sync` at all                     |

## Decisions

### The block owns the request slot

`hx-sync="this:replace"` moves from the form to the block. HTMX inherits the attribute and resolves `this` to the element that declares it, so every request issued inside the block shares one slot. Links to a record inside the block join it too: opening a record cancels a search that would otherwise land after it.

- The itinerary forms and the guestbook entry form set `hx-sync="unset"`. They post data, so a search must not abort them.
- A Dual Mode pane declares it only for the artist index, the one view with a form. A link that opens a record in a pane uses that pane's slot, whichever pane contains the link.
- Links that replace both panes at once (`#dual-area`) stay outside the slots. They rebuild the whole comparison from the URL state at render time.

### Order follows the visitor's action, not the request

A shared slot alone would let an older edit win: a search typed before a click is issued up to 500 ms after it. `text-search.ts` closes this with document-level listeners:

- An `input` in the form aborts another control's request in the same slot through the `htmx:abort` event.
- A search aborted by a control that leaves the form in place, such as paging, is issued again after that control's swap. Otherwise the results would not match the form.
- `htmx:confirm` holds back a debounced search while another control's request is in flight. The search resumes only when the form is still in the document, for example after paging.

### A response keeps the slot until its swap has run

HTMX releases the slot when the response has loaded, but a view transition runs the swap later. The script treats the slot as held until `htmx:afterSwap`. A field edited in that gap, whether text, slider, select or checkbox, is carried into the replacement form, which then searches again.

- **Alternative: target only the results.** Rejected for the reasons recorded in `stabilise-public-text-search`.
- **Alternative: `hx-sync="this:queue last"`.** Rejected. HTMX drops a queued request once its form has left the document.

## Risks / Trade-offs

- [Typing while a sort response is loading drops the sort] → The sort control then shows the order in effect, and the visitor can choose it again.
- [A slider released less than 300 ms before another control is activated is superseded in the same way as text] → Consistent with the rule that the latest action wins.
