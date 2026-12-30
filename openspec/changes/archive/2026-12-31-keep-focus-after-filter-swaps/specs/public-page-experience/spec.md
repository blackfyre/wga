# Public Page Experience Delta

## ADDED Requirements

### Requirement: Filter controls keep keyboard focus across their own swaps

When a visitor activates one of the following controls and the response replaces the block that contains it, the system SHALL place keyboard focus on the same control in the new block, without scrolling the page: the letter controls of the artist index, the Dual Mode artist index, and the glossary; the grid and list controls of the artist index; the grid, list, and sort controls of the Dual Mode artist index; the guestbook year controls; the Timeline presets; and the artwork-search filter options.

#### Scenario: Visitor filters by letter from the keyboard

- **WHEN** a keyboard visitor activates a letter and the block is replaced
- **THEN** the same letter has focus, and Tab moves to the control after it.

#### Scenario: Visitor picks an artwork filter option from the keyboard

- **WHEN** a keyboard visitor changes an artwork-search checkbox or radio option and the results update
- **THEN** the same option has focus and reports its new state.
