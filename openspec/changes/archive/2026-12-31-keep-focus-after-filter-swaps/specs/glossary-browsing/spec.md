# Glossary Browsing Delta

## MODIFIED Requirements

### Requirement: Glossary text search

The system SHALL let visitors search persisted expressions and definitions and SHALL provide an empty state and a reset path. Pressing Enter in the search field SHALL search at once within the page, in place of any search still waiting for a pause in typing. Clearing the search from the empty state SHALL move keyboard focus to the search field.

#### Scenario: Visitor searches glossary text

- **WHEN** a visitor enters a query in the glossary search field
- **THEN** matching terms and definitions render in the glossary result block.

#### Scenario: No glossary terms match

- **WHEN** a glossary query produces no matches
- **THEN** the page displays the reference empty state and a control that clears the query.

#### Scenario: Visitor presses Enter

- **WHEN** a visitor with JavaScript presses Enter in the glossary search field
- **THEN** one search runs without a full page load, and the field keeps its text and focus.

#### Scenario: Visitor clears an empty result

- **WHEN** a visitor activates `CLEAR SEARCH →`
- **THEN** all terms render, the search field is empty, and the field has keyboard focus.
