# Tasks

## 1. Glossary

- [x] 1.1 Give the letters stable ids, enhance `ALL`, add `submit` to the search trigger, and render `autofocus` on the field for a request from the clear link. Cover the attribute in `internal/handlers/glossary/main_test.go`. Verify with `go test ./internal/handlers/glossary`.

## 2. Related controls

- [x] 2.1 Give the artist index, Dual Mode index, guestbook, Timeline and artwork-search filter controls stable ids, and add `submit` to the artist index, Dual Mode and guestbook search triggers. Verify with `go test ./internal/assets/templ/... ./internal/handlers/...`.

## 3. Verification

- [x] 3.1 Add Playwright checks with delayed responses for each control, at 1280 px and 390 px on the glossary, including repeated swaps, Back and Forward and Tab order. Confirm that the glossary checks fail without the change and repeat each at least 20 times.
- [x] 3.2 Run `go vet ./...`, `go test ./...`, `golangci-lint run` and the full Playwright suite.
