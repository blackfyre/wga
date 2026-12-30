# Public Feedback

## MODIFIED Requirements

### Requirement: Categorised contextual feedback reports

The system SHALL let visitors submit a feedback report with a required category, required message, optional contact details, and the originating page context while retaining honeypot protection. The stored page context SHALL exclude query strings, fragments, and credentials, and SHALL keep the full path only for artist, artwork, tour, and static pages; any other page SHALL be stored with the first segment of its path only.

#### Scenario: Visitor submits a correction report

- **WHEN** a visitor selects the correction category, enters a valid message, and submits the feedback form
- **THEN** the system persists the category, message, optional contact details, and source-page context as one feedback report.

#### Scenario: Visitor submits a report from a private link

- **WHEN** a visitor submits a report from a page whose address contains a private link token
- **THEN** the stored source-page context does not contain the token.

#### Scenario: Honeypot is completed

- **WHEN** a feedback submission contains honeypot input
- **THEN** the system rejects the submission without storing a report and presents the existing generic failure response.
