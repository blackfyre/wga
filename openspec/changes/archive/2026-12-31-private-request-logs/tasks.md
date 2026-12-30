# Tasks

## 1. Server records

- [x] 1.1 Replace PocketBase's request activity logger with a failed-request record built from the method, route pattern, status, request ID, failure category, and error type. Verify with `go test ./internal/handlers -run 'ActivityLog|RecoveredPanic'`.
- [x] 1.2 Cover the server Sentry context, request-failure log, and request span for each route whose address carries a private value. Verify with `go test ./internal/observability -run '^TestRequestTelemetryUsesRoutePattern$'`.
- [x] 1.3 Stop logging the rejected artwork-search page value. Verify with `go test ./internal/handlers/artworks -run '^TestInvalidPageNumberIsNotLogged$'`.
- [x] 1.4 Reduce the stored feedback source page. Verify with `go test ./internal/handlers/feedback`.

## 2. Browser events

- [x] 2.1 Report addresses as route patterns and drop the `Referer` and serialised extras. Verify with `bun test resources/js/sentry.test.ts`.
- [x] 2.2 Exercise the real browser SDK without a server DSN. Verify with `mise run test:playwright playwright-tests/sentry-privacy.spec.ts`.

## 3. Documentation and verification

- [x] 3.1 Document the record content in `docs/development-guide.md` and `docs/observability-runbook.md`.
- [x] 3.2 Run `go vet ./...`, `go test ./... -cover`, `golangci-lint run`, and the Playwright suite, and obtain an independent review.
