# legacy-address-redirects Specification

## Purpose

Keep links to the original Web Gallery of Art, and to an artwork under a former artist, leading to the current record.

## Requirements

### Requirement: Import old-address mappings from the dataset

The system SHALL import every row of the source dataset's `url_mappings` table when it initialises an empty application database, and SHALL complete the import without mappings when the dataset has no such table. The stored mappings SHALL be readable through the record API by superusers only.

#### Scenario: Dataset carries mappings

- **WHEN** an empty application database is initialised from a dataset with a `url_mappings` table
- **THEN** each old pathname and its destination is stored once

#### Scenario: Dataset has no mapping table

- **WHEN** an empty application database is initialised from a dataset without a `url_mappings` table
- **THEN** the import completes and no mappings are stored

#### Scenario: Visitor requests the stored mappings

- **WHEN** a visitor requests the mapping records through the record API
- **THEN** the request is refused

### Requirement: Redirect old artwork and artist addresses

The system SHALL answer a request for a mapped old address under `/html/`, `/htmlf/` or `/bio/`, or for `/frames-e.html` with the old pathname as its query, with one permanent redirect to the canonical address of the matching published artwork or artist.

#### Scenario: Old artwork pathname

- **WHEN** a visitor requests `/html/v/vermeer/02a/07stree.html` and the dataset maps it to a published artwork
- **THEN** the response is a 301 to that artwork's canonical address

#### Scenario: Old frame address

- **WHEN** a visitor requests `/frames-e.html?/html/v/vermeer/02a/07stree.html` for the same mapping
- **THEN** the response is a 301 to the same canonical address

#### Scenario: Old biography address

- **WHEN** a visitor requests a mapped `/bio/` address of a published artist
- **THEN** the response is a 301 to that artist's canonical address

#### Scenario: Title changed since the mapping was made

- **WHEN** the stored destination contains a former title but its identifiers match a published artwork
- **THEN** the single redirect goes to the current canonical address

#### Scenario: Frame address rewritten by a sharing service

- **WHEN** a visitor requests `/frames-e.html?%2Fhtml%2Fv%2Fvermeer%2F02a%2F07stree.html=&utm_source=x` for the same mapping
- **THEN** the response is a 301 to the same canonical address

### Requirement: Redirect an artwork address under a former artist

The system SHALL answer a request for a published artwork under an artist it is not attributed to with one permanent redirect to the artwork's canonical address under its first published author. The system SHALL answer 404 when the artwork is unknown, is not published or has no published author.

#### Scenario: Work given to another artist

- **WHEN** a visitor requests the address of a published artwork under its former artist
- **THEN** the response is a 301 to the artwork's canonical address under its current artist

#### Scenario: Former artist is no longer published

- **WHEN** the former artist in the address is unpublished or no longer exists
- **THEN** the response is the same 301

#### Scenario: Address of a co-author

- **WHEN** a visitor requests the canonical address of a published artwork under one of its published co-authors
- **THEN** the page is served without a redirect

#### Scenario: Unknown or unpublished work

- **WHEN** a visitor requests an unknown or unpublished artwork under any artist
- **THEN** the response is 404

### Requirement: Never guess an old address

The system SHALL answer 404 when an old address has no exact mapping, when its destination does not identify a published record, or when the artwork has no published author. The system SHALL NOT redirect to a location taken from the request or outside the application.

#### Scenario: Unknown old address

- **WHEN** a visitor requests an old address that differs from every stored pathname, including only in letter case
- **THEN** the response is 404

#### Scenario: Unpublished record

- **WHEN** a mapped artist or artwork is not published, or a mapped artwork has no published author
- **THEN** the response is 404

#### Scenario: Destination outside the application

- **WHEN** a stored destination is an absolute or protocol-relative address
- **THEN** the response is 404 and carries no redirect location

#### Scenario: Frame address names another site

- **WHEN** a visitor requests `/frames-e.html?https://example.com/`
- **THEN** the response is 404
