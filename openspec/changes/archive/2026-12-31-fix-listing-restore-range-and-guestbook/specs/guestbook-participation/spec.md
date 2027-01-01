## ADDED Requirements

### Requirement: The guestbook opens on published entries

Without a chosen or valid year, the system SHALL show the newest year that has approved entries, and SHALL show all entries when no such year exists. The year navigation SHALL offer only years that have approved entries, and all entries.

#### Scenario: Current year has no approved entry

- **WHEN** a visitor opens `/guestbook` and the current year has no approved entry
- **THEN** the entries of the newest year that has approved entries are shown and that year is marked as selected.

#### Scenario: Visitor clears an empty result

- **WHEN** a visitor activates `CLEAR SEARCH AND YEAR →`
- **THEN** all approved entries are listed, newest first, without a search term.

### Requirement: The guestbook archive can be read to its end

The system SHALL offer `LOAD 10 MORE →` exactly while older matching entries remain, and activating it SHALL add the next ten or fewer to the list. One response SHALL carry at most 100 entries. A page that starts after the first matching entry SHALL state the range it shows and SHALL link to the newer entries.

#### Scenario: Visitor loads more than 100 entries

- **WHEN** 100 entries are shown, more match, and the visitor activates `LOAD 10 MORE →`
- **THEN** the next entries follow the ones already shown, and the count and the address state the new position.

#### Scenario: Nothing is left

- **WHEN** the last matching entry is shown
- **THEN** `ALL SHOWN` replaces the control.

#### Scenario: Visitor opens an address beyond 100 entries

- **WHEN** a visitor opens or reloads an address whose position is beyond 100, or uses `LOAD 10 MORE →` without JavaScript there
- **THEN** at most 100 entries ending at that position are shown, with their range and a link to the newer entries.
