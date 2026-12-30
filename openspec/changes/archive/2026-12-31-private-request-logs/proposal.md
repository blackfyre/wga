# Proposal

## Why

PocketBase's request activity logger stores the full request address, `Referer`, user agent, and client addresses of every failed request, together with raw error text. Request addresses can contain private link tokens, and the logging guidance already forbids storing raw client addresses and query strings. Browser error events remove query strings but keep paths and the `Referer`, and feedback reports store the full `Referer`.

## What Changes

- Record failed requests with the method, matched route pattern, status, request ID, failure category, and error type only.
- Report addresses in browser error events as route patterns, and stop sending the `Referer` and serialised non-error values.
- Store the source page of a feedback report without its query string, fragment, or private path segments.
- Stop logging the rejected `page` value of an artwork search.

Rate limiting and admission keep using the client address in memory. The general logging convention, log retention, and existing records are out of scope.

## Capabilities

### Modified Capabilities

- `public-request-protection`: failed-request records have a fixed, privacy-safe content.
- `sentry-observability`: browser events identify pages by route pattern instead of path.
- `public-feedback`: the stored source page excludes private address parts.

## Impact

Router middleware in `internal/handlers`, the feedback workflow, the browser Sentry adapter in `resources/js/sentry.ts`, and their tests. In the PocketBase dashboard, request entries no longer have the `url`, `referer`, `userAgent`, `userIP`, `remoteIP`, `details`, or `meta` fields, and the "log IP" setting has no effect on them. Browser events no longer distinguish individual records of one route.
