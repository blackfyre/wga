# Tasks

## 1. Sitemap output

- [ ] 1.1 Publish the sitemap index and child sitemaps without a stylesheet reference. Verify with `go test ./internal/utils/sitemap`, asserting that neither the index nor a child contains `xml-stylesheet`.
- [ ] 1.2 Stop serving `/sitemap.xsl` and remove its read-admission classification. Verify with `go test ./internal/handlers/static ./internal/requestprotection`, asserting that the path answers 404.

## 2. Browser suite

- [ ] 2.1 Update `@playwright/test` to 1.66 and check in the browser suite that the sitemap index and a child sitemap are served as XML without a stylesheet reference. Verify with `mise run test:playwright playwright-tests/sitemap.spec.ts`.
- [ ] 2.2 Run the full browser suite with the updated version: `mise run test:playwright`.
