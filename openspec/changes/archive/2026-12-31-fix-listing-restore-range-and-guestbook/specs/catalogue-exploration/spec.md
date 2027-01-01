## ADDED Requirements

### Requirement: An untouched birth-year range does not filter artists

In the artist index and in both Dual Mode artist panes, the system SHALL treat a birth-year limit that equals or lies outside the corresponding limit of the published range as not chosen. A limit that is not chosen SHALL NOT exclude artists and SHALL NOT appear in the filter note, the title or the generated addresses. When either limit is narrowed, the system SHALL exclude artists outside the range and artists whose birth year is unknown.

#### Scenario: Visitor searches by name without moving the range

- **WHEN** a visitor searches by name in the artist index or in a Dual Mode pane, with or without JavaScript, and leaves the birth-year range at its limits
- **THEN** matching artists with an unknown birth year are listed and no birth-year filter is stated.

#### Scenario: Visitor opens an address with the full range

- **WHEN** a visitor opens an address that carries the full published birth-year range
- **THEN** the result is the same as without the range.

#### Scenario: Visitor narrows one limit

- **WHEN** a visitor narrows only the earliest or only the latest birth year
- **THEN** only artists with a known birth year inside the resulting range are listed.
