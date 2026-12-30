# Tasks

## 1. Request synchronisation

- [x] 1.1 Declare `hx-sync="this:replace"` on the artworks, artists, glossary, guestbook, Timeline and Dual Mode index blocks instead of on their forms, and on the global search form. Opt the itinerary and guestbook entry forms out. Verify with `go test ./internal/assets/templ/... ./internal/handlers/...`.
- [x] 1.2 Order form edits against other controls' requests in `resources/js/text-search.ts`. Verify with `bunx biome check resources/js/text-search.ts`.

## 2. Verification

- [x] 2.1 Add Playwright checks that hold responses explicitly: typing during another control's response on each block, a control activated before a typed search is issued, a refined global search, and Back and Forward. Confirm that they fail without the change and repeat each at least 20 times.
- [x] 2.2 Run `go vet ./...`, `go test ./...`, `golangci-lint run` and the full Playwright suite.
