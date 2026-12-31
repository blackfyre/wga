# Design

## Decisions

### Stable ids, not a focus script

HTMX already restores focus by id after an `outerHTML` swap, without scrolling. Each control gets an id built from its page and the value it stands for. Dual Mode ids carry the pane name, so they stay unique when both panes show the index.

### `autofocus` for the clear link

The clear link is not in the new block, so there is no id to restore. When `HX-Trigger` names the link, the handler renders `autofocus` on the search field, and HTMX focuses it when the block settles. `text-search.ts` then removes the attribute. Without that, a later swap that preserves the field would focus it again.

### Enter uses the form's own request

`submit` joins the form's `hx-trigger`. HTMX prevents the native navigation, and issuing the request cancels the pending debounce, so Enter causes one request. The artwork-search form has several text fields and no submit button, so browsers do not submit it on Enter. Global search keeps its native submit, because that is what updates its heading and address.

## Risks / Trade-offs

- [Pressing Enter twice with the same text adds a second history entry for the same address] → HTMX pushes each response's address; the entries show the same results.
