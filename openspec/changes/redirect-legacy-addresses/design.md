# Design

## Context

The dataset producer owns the mapping table and rebuilds it with each dataset. Each row has a canonical old pathname and a relative application address that ends in the record identifiers. WGA imports a dataset only into an empty application database.

## Decisions

### The stored destination identifies a record; WGA builds the address

WGA reads only the artist and artwork identifiers from the stored destination, loads the published records, and builds the canonical address itself. A stored value therefore cannot send a visitor to another site, an unpublished record is not revealed, and a changed title or artist slug does not add a second redirect. Alternative: redirect to the stored text after checking that it is relative. That is simpler, but it can lead to a 404 or a second redirect.

### The collection is created before the seed import

The migration shares the bootstrap timestamp and sorts before the seed migration, as `art_selections` does. The collection has no API rules, so only superusers can read it.

### Lookup is exact

The decoded pathname must equal a stored one. Letter case is significant and no similar address is tried. In the `frames-e.html?` form, text after the first `&` is ignored, because sharing services append their own parameters and no old pathname contains `&`.

## Risks

- Browsers may cache a permanent redirect. The destination is the canonical record address, which itself redirects when a title changes.
- A data directory created before this change has an empty collection, so its old addresses keep answering 404 until the dataset is loaded again.
