# Public Page Experience Delta

## ADDED Requirements

### Requirement: The visitor's latest action decides a replaced block

On the artists, artworks, Dual Mode artist index, guestbook, glossary, and Timeline blocks, the system SHALL show the result of the visitor's most recent action, whichever response arrives last, when the block's form and another control that replaces the block are used in quick succession. A form edit SHALL supersede another control's response that is still loading. A control SHALL supersede an earlier edit that has not been searched yet when its result replaces the form. When the control's result leaves the form in place, the system SHALL finish by showing the result of the edited form. In Dual Mode this applies to each pane separately, including records that a link in the other pane opens in it, and not to controls that replace both panes.

#### Scenario: Visitor types while another control's response is loading

- **WHEN** a visitor activates a sort, view, letter, or paging control, or a Timeline preset, and edits the block's form before the response has replaced the block
- **THEN** the block shows the results of the edited form, the browser URL represents them, and an edited free-text field keeps its text and focus.

#### Scenario: Visitor changes page while a typed search is loading

- **WHEN** a visitor searches artworks and activates a paging control before the response arrives
- **THEN** the block ends on the results of the typed search, which match the field and the browser URL.

#### Scenario: Visitor activates a control before a typed search is issued

- **WHEN** a visitor types into a free-text field and then, within the 500 ms pause, activates a control that replaces the block containing the form
- **THEN** the block shows the control's result and the typed search is not issued.

## MODIFIED Requirements

### Requirement: Enhanced text search preserves in-progress input

The system SHALL issue an enhanced public text-search request only after the visitor has paused typing for 500 ms and the field's value has changed since the last request from that field. On the artists, artworks, Dual Mode artist index, guestbook, glossary, and global search forms, the system SHALL let a newer request from the same form supersede one still in flight. When a result produced by that same form replaces the block containing it, the system SHALL keep the visitor's current free-text field values, focus, and caret position rather than rendering the server's echoed values. Results produced by any other interaction on the same block, and full page loads, SHALL render the free-text field values that correspond to the resulting URL state.

#### Scenario: Visitor types a query at a normal pace

- **WHEN** a visitor types a multi-character word into a free-text field on one of the affected search forms without pausing for 500 ms between keystrokes
- **THEN** the system issues no search request until the visitor pauses, and then issues a single request for the complete word.

#### Scenario: Visitor keeps typing while a result is in flight

- **WHEN** a visitor types further characters into a free-text field after a search request from that form has been issued and before its result is swapped in
- **THEN** the field still contains every typed character, keeps focus and caret position after the swap, and a subsequent request reflects the complete value.

#### Scenario: A newer search supersedes an older one

- **WHEN** a search request from one of the affected forms is still in flight and the same form issues a newer request
- **THEN** the older request's result does not replace the block after the newer request has been issued.

#### Scenario: Visitor refines a slow global search

- **WHEN** a visitor changes the global search text while the previous results are still loading
- **THEN** the system issues the newer search at once after the pause and never shows the superseded results.

#### Scenario: Non-value key events do not search

- **WHEN** a visitor presses keys in a free-text search field that do not change its value, such as arrow or modifier keys
- **THEN** the system issues no search request.

#### Scenario: Visitor resets or navigates the block

- **WHEN** a visitor has typed text into a free-text field and then activates a reset, sort, view, letter, or pane navigation control that replaces the same block
- **THEN** the free-text fields show the values of the resulting state, so a reset clears the typed text.

#### Scenario: Visitor returns through browser history

- **WHEN** a visitor navigates back or forward to an earlier state of an affected search page
- **THEN** the free-text fields show the values of that earlier state.

#### Scenario: Visitor has JavaScript disabled

- **WHEN** a visitor submits an affected search form without JavaScript
- **THEN** the page loads as a complete server-rendered document whose free-text fields show the submitted values.
