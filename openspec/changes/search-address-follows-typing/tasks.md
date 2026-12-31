# Tasks

## 1. Global search

- [x] 1.1 Return the heading with the results, send `HX-Push-Url` for a new search only, and add `submit` to the form's trigger. Verify with `go test ./internal/handlers/search`.
- [x] 1.2 Abort a block's request in `resources/js/text-search.ts` when the block leaves the page or a history entry has to be fetched. Verify with `bun run build` and the Playwright checks in 2.1.

## 2. Verification

- [x] 2.1 Add Playwright checks to `global-search.spec.ts` for typing, reload, Back after opening a result, Enter, typing during a reply, history, and late replies, and one late-reply check each to `artists.spec.ts` and `timeline-task81.spec.ts`. Confirm that they fail without the change.
- [x] 2.2 Run `go vet ./...`, `go test ./...`, `golangci-lint run` and the full Playwright suite.
