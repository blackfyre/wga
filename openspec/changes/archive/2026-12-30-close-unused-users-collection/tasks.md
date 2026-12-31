## 1. Close the collection

- [x] 1.1 Add the reversible migration that limits the `users` collection to superusers; verify with `go test ./internal/migrations -run 'UsersCollection|RejectAnonymous|SyntheticSeedMigrationImports'`.
- [x] 1.2 Stop visitor-requested verification mail for account collections without sign-in; verify with `go test ./internal/migrations -run '^TestUsersCollectionIsClosed'`.
- [x] 1.3 Check the endpoints of a running server; verify with `mise run test:playwright account-access`.

## 2. Verification

- [x] 2.1 Run `go vet ./...`, `go test ./... -cover`, `golangci-lint run` and the full Playwright suite.
- [x] 2.2 Validate the change with `openspec validate close-unused-users-collection --strict`.
