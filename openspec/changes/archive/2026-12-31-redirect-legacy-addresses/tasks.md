# Tasks

## 1. Import

- [x] 1.1 Create the private `Url_mappings` collection before the seed migration runs. Verify with `go test ./internal/migrations`.
- [x] 1.2 Import `url_mappings` when the dataset has the table. Verify with `go test ./internal/utils/seed`, with and without the table.

## 2. Redirects

- [x] 2.1 Resolve an old pathname to the canonical address of a published record. Verify with `go test ./internal/handlers/legacyaddresses`.
- [x] 2.2 Serve the path form and the `frames-e.html?` form with 301 or 404. Verify with `go test ./internal/handlers/legacyaddresses`.
- [x] 2.3 Redirect an artwork address under another artist to the current page. Verify with `go test ./internal/handlers/artists`.

## 3. Verification

- [x] 3.1 Add a redirect check to `docs/release-data-provisioning.md`.
- [x] 3.2 Run `go vet ./...`, `go test ./... -cover` and `golangci-lint run`.
- [x] 3.3 Initialise a temporary data directory from a real dataset and compare every mapped address with its record.
