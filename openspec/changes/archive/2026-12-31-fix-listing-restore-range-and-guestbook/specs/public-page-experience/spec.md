## ADDED Requirements

### Requirement: Browser history restores in-place listing states

When a listing has been updated in place and its address has changed, the system SHALL restore the matching listing on browser Back and Forward. This SHALL NOT depend on the browser, or on whether images or other resources were still loading when the page became interactive.

#### Scenario: Visitor goes back in Firefox

- **WHEN** a visitor using Firefox chooses one glossary letter, then another, and activates Back
- **THEN** the address, the selected letter and the listed terms all show the first letter.

#### Scenario: Visitor goes back on a page that was slow to finish loading

- **WHEN** an image is still loading when the page becomes interactive, and the visitor updates a listing twice and activates Back
- **THEN** the listing matches the address.

### Requirement: Declared page-update settings always apply

The system SHALL apply the page-update settings that the page declares before it handles the first in-place update, in every supported browser. Scripts contained in an in-place response SHALL NOT run.

#### Scenario: In-place response contains a script

- **WHEN** an in-place response contains a script element
- **THEN** the response content is shown and the script does not run.
