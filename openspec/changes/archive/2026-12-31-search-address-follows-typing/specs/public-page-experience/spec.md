# Public Page Experience Delta

## ADDED Requirements

### Requirement: The global search address follows the typed search

When a typed search on `/search` shows its results, the browser URL, heading, document title, search field, and results SHALL describe the same search. The URL SHALL be `/search?q=<term>`, or `/search` when the term is empty. Each search issued after a typing pause SHALL add one history entry, and a search that the URL already represents SHALL add none. Pressing Enter SHALL search in place and keep focus in the field.

#### Scenario: Visitor types a new search

- **WHEN** a visitor on `/search?q=madonna` types `giotto` and pauses
- **THEN** the results, heading, document title, and field show `giotto`, the URL is `/search?q=giotto`, the field keeps focus, and one history entry is added for the whole word.

#### Scenario: Visitor reloads or shares a typed search

- **WHEN** a visitor reloads the page after a typed search, or opens its URL elsewhere
- **THEN** the page shows the typed search.

#### Scenario: Visitor goes back after opening a result

- **WHEN** a visitor opens a result of a typed search and goes back
- **THEN** the URL, heading, document title, field, and results all show the typed search.

#### Scenario: Visitor presses Enter on the search on show

- **WHEN** a visitor presses Enter and the URL already represents the text in the field
- **THEN** no history entry is added and the field keeps focus.

### Requirement: Late search replies do not alter another page state

When a visitor goes back, goes forward, or opens another page while a request of a listing block is still loading, the system SHALL discard its response. The URL, document title, fields, and content SHALL be those of the state that the visitor moved to. This applies to the artists, artworks, Dual Mode artist index, guestbook, glossary, Timeline, and global search blocks.

#### Scenario: Visitor goes back while a search is loading

- **WHEN** a visitor types a search and goes back before its response arrives
- **THEN** the earlier state is shown and stays unchanged when the response would have arrived.

#### Scenario: Visitor goes back just after typing

- **WHEN** a visitor types a search, goes back within the 500 ms pause, and the earlier page has to be fetched
- **THEN** the typed search is not issued and the earlier page is shown.

#### Scenario: Visitor opens another page while a search is loading

- **WHEN** a visitor types a search and follows a navigation link before its response arrives
- **THEN** the linked page is shown and its URL does not change to the search.
