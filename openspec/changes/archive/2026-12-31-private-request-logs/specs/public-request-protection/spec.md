# Public Request Protection

## ADDED Requirements

### Requirement: Failed-request records contain no request data

Each persisted request activity record SHALL identify the failed request by its standard HTTP method, matched route pattern, response status, server-generated request ID, failure category, and error type. It SHALL NOT contain the request path, query string, `Referer`, user agent, client address, or the text of an error or panic value. This SHALL hold for every route without per-route configuration. Rate limiting and admission SHALL continue to use the client address in memory.

#### Scenario: Request to a private link fails

- **WHEN** a request whose path, query string, or `Referer` contains a private link token fails
- **THEN** the persisted record names the route pattern and contains neither the token nor the query string

#### Scenario: Error text repeats request data

- **WHEN** a handler returns an error or panics with a value that contains the request address or client address
- **THEN** the persisted record contains the error type and failure category but not that text

#### Scenario: Route is added later

- **WHEN** a request to a newly registered route with a path parameter fails
- **THEN** the persisted record contains the parameter's name and not its value

#### Scenario: Request matches no route

- **WHEN** a request matches no registered route
- **THEN** the persisted record contains the catch-all pattern and the response status, not the requested path

#### Scenario: Operator follows a failure

- **WHEN** a client reports the `X-Request-ID` value of a failed response
- **THEN** the persisted record with the same request ID identifies the method, route pattern, status, and failure category, including for a request that the rate limiter rejects
