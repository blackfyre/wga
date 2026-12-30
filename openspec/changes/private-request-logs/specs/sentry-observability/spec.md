# Sentry Observability

## MODIFIED Requirements

### Requirement: Browser event privacy

Before sending an event to Sentry, the browser SDK SHALL replace every page and request address in it with the origin and matching route pattern, without query string, fragment, or credentials. It SHALL remove the message and arguments of console breadcrumbs, and SHALL fail closed when a URL cannot be parsed or matches no known route pattern. Published script and stylesheet paths SHALL be kept.

#### Scenario: Page URL contains a sensitive query parameter

- **WHEN** a browser error occurs on a URL containing query parameters or a fragment
- **THEN** the event sent to Sentry contains the route pattern without the query string or fragment

#### Scenario: Page path contains a private link token

- **WHEN** a browser error occurs on a page whose path contains a private link token
- **THEN** the event sent to Sentry contains the route pattern and not the token, including in navigation and request breadcrumbs

#### Scenario: Error text quotes an address

- **WHEN** an error message quotes a page or request address
- **THEN** the event sent to Sentry contains the route pattern, or a fixed placeholder for a relative address, instead of the address

#### Scenario: Address matches no known route pattern

- **WHEN** an event contains an address that matches no known route pattern
- **THEN** the event sent to Sentry contains a fixed placeholder path

#### Scenario: Stack frame contains a sensitive query parameter

- **WHEN** a browser error stack frame contains a URL with query parameters or a fragment
- **THEN** the stack-frame URL sent to Sentry contains no query string or fragment

#### Scenario: Console breadcrumb contains form data

- **WHEN** a console breadcrumb contains logged form data
- **THEN** the event sent to Sentry excludes the breadcrumb message and arguments

#### Scenario: Malformed URL contains sensitive data

- **WHEN** a browser event URL cannot be parsed and contains query parameters or a fragment
- **THEN** the event sent to Sentry contains a fixed safe placeholder rather than the original URL

## ADDED Requirements

### Requirement: Browser events exclude the referring page and thrown objects

The browser SDK SHALL NOT send the `Referer` of a page or a serialised copy of a thrown value that is not an error.

#### Scenario: Visitor arrived from a private link

- **WHEN** a browser error occurs on a page that was opened from a private link
- **THEN** the event sent to Sentry contains no `Referer`

#### Scenario: Non-error value is thrown

- **WHEN** browser code throws or rejects with an object that contains a request address
- **THEN** the event sent to Sentry contains no serialised copy of that object
