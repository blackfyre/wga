# Proposal

## Why

Links, footnotes and reference databases point to the addresses of the original Web Gallery of Art, such as `/html/v/vermeer/02a/07stree.html` and `/frames-e.html?/html/v/vermeer/02a/07stree.html`. WGA answers them with 404. The collection dataset already carries the matching destinations in its `url_mappings` table, but WGA does not import or use them.

## What Changes

- The dataset import records the `url_mappings` table when the dataset has one. A dataset without the table still imports.
- Old artwork and artist addresses redirect permanently to the current page, in the path form and in the `frames-e.html?` form.
- The redirect goes straight to the record's canonical address, in one step.
- The address of an artwork under an artist it is no longer attributed to redirects permanently to the artwork's current page. Today it answers 404.
- An address that is unknown, or that no longer matches a published record, answers 404. WGA never guesses a destination and never redirects to another site.

Non-goals: old index and section pages that the dataset does not map, old image file addresses, old guided-tour addresses (already covered by `guided-tours`), and any change to artwork or artist identifiers.

## Capabilities

### New Capabilities

- `legacy-address-redirects`: import of the dataset's old-address mappings and permanent redirects from old artwork and artist addresses, and from the address of an artwork under a former artist.

### Modified Capabilities

None.

## Impact

`internal/migrations/` (new private `Url_mappings` collection), `internal/utils/seed/`, a new `internal/legacyaddresses` workflow with its route module, the artwork record route in `internal/handlers/artists/`, and `docs/release-data-provisioning.md`. Redirects appear only after a data directory is initialised from a dataset that carries the table.
