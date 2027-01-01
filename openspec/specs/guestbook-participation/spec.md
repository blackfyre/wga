# guestbook-participation Specification

## Purpose

TBD - created by archiving change adopt-visual-overhaul. Update Purpose after archive.

## Requirements

### Requirement: Visitors can submit a moderated guestbook entry

The system SHALL provide a public guestbook form with name, location, message, honeypot protection, validation, and a moderation state that prevents unreviewed entries from appearing publicly.

#### Scenario: Visitor signs the guestbook

- **WHEN** a visitor submits a valid entry without completing the honeypot
- **THEN** the application records it for moderation and confirms receipt without publishing it immediately.

### Requirement: Published guestbook entries are searchable historical records

The system SHALL render approved entries newest-first with name, location, and date, plus text search and year navigation.

#### Scenario: Visitor filters the guestbook archive

- **WHEN** a visitor searches text or chooses a year
- **THEN** the page shows matching approved entries and preserves the selected state in a usable URL.

### Requirement: Guestbook retention follows explicit moderation outcomes

The system SHALL disclose that an approved entry becomes a public archival record while approval remains in force. PocketBase superusers SHALL own moderation and retention decisions. Withdrawing approval SHALL immediately remove the entry from public queries and irreversibly redact its name, location, and message; unreviewed and rejected private entries SHALL be removed after ninety days.

#### Scenario: Moderator withdraws an approved entry

- **WHEN** a moderator withdraws approval from a published guestbook entry
- **THEN** the entry is no longer publicly reachable or searchable and its visitor-supplied personal fields cannot be recovered from the application record.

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
