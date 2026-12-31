# Tasks

## 1. Browser history

- [x] 1.1 Complete HTMX start-up when the bootstrap chunk loads after `DOMContentLoaded`. Add a Playwright regression test for Back and for the declared settings, in Firefox and in Chromium with a pending image, and confirm that it fails without the change. Install Firefox in the Playwright workflow and limit its project to this test.
- [x] 1.2 Compare the Firefox results of the Playwright suite before and after the change.

## 2. Birth-year range

- [x] 2.1 Share the artwork-search range rule with the artist index and both Dual Mode panes, and exclude unknown birth years from a range with one active bound. Verify with `go test ./internal/utils ./internal/repositories ./internal/handlers/...` and a Playwright check with and without JavaScript.

## 3. Guestbook

- [x] 3.1 Open on the newest approved year and make the clear link show all entries. Verify with `go test ./internal/handlers/guestbook`.
- [x] 3.2 Continue loading past 100 with a bounded response. Verify with `go test ./internal/handlers/guestbook ./internal/assets/templ/pages` and a Playwright check.

## 4. Verification

- [x] 4.1 Run `go vet ./...`, `go test ./...`, `golangci-lint run` and the full Playwright suite.
