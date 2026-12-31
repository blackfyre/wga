# Development Guide

## Purpose

This guide records durable constraints for changes to WGA. It complements the repository workflow in `AGENTS.md` and the maintenance checklist in `docs/documentation-maintenance.md`.

## Application structure

WGA is one deployable application with feature-level boundaries. Keep related handlers, persistence access, scheduled work, and external adapters close to the capability that owns them. Do not introduce a separate service merely to organise a feature.

`cmd/wga/main.go` is the composition root. It creates the application and registers routes, hooks, cron jobs, and migrations before starting the server. New capabilities should extend their owning package and be registered from the established entry points.

When a change crosses capability boundaries, prefer an explicit input, query, or event contract over reaching into another capability's persistence helpers. Keep dependencies acyclic where practical.

## HTTP, hooks, and business workflows

Handlers and hooks are framework adapters. They should parse and validate transport input, obtain request context, invoke the owning workflow, and map the result to a response or framework action.

Keep non-trivial workflow orchestration, product rules, state transitions, and external side-effect ordering outside request handlers. The same rule should remain reusable from a cron job, hook, or command without depending on an HTTP request object.

Keep application-level failures distinct from malformed requests and framework failures. Do not leak framework, database, or provider errors directly into user-facing responses.

## Configuration and storage

Load deployment configuration through `internal/config`. Feature code must not read environment variables or `.env` files directly. Add parsing, validation, normalisation, and focused tests to that package when adding a setting.

Configuration is resolved at process startup. Required settings must fail validation before the application serves traffic or starts scheduled work. Keep secrets out of errors, debug output, and logs.

OpenTelemetry export is controlled solely by the optional `OTEL_EXPORTER_OTLP_ENDPOINT` setting. There is no separate enable flag and `WGA_ENV` does not enable telemetry: an absent endpoint leaves exporters and telemetry middleware disabled in every environment. The value must be an absolute OTLP/gRPC `http` or `https` URL without credentials, query parameters, or fragments. Cleartext `http` is accepted only for localhost, loopback or private IP addresses, and `*.railway.internal`; external endpoints require `https`.

When the endpoint is set, WGA exports traces and metrics. `OTEL_METRICS_EXPORTER=none` keeps trace export but turns metric export off; the metric instruments then record nothing. Use it for an OTLP receiver that accepts only traces, such as Jaeger, which otherwise rejects every metric export with `Unimplemented` and causes repeated `failed to upload metrics` log lines. An empty value or `otlp` keeps the default, and any other value fails startup validation.

For local Jaeger, start the documented service and set `OTEL_EXPORTER_OTLP_ENDPOINT=http://127.0.0.1:4317` in `.env` before starting WGA. On Railway, configure WGA with the collector service's private `railway.internal` endpoint. Backend endpoints, authentication headers, and credentials belong only on the collector service, never in WGA configuration.

Browser Sentry monitoring is enabled by `WGA_SENTRY_BROWSER_DSN`. The browser SDK then sends envelopes to the first-party relay at `POST /diagnostics/browser` instead of `sentry.io`, which default content blockers reject. The relay (`internal/observability/browser_tunnel.go`, adapter in `internal/handlers/diagnostics`) forwards only envelopes addressed to the configured browser project, to a destination derived solely from that DSN. It admits only canonical-origin requests with a trusted client identity, bounds size, per-client rate and concurrency, and forwards no client address, cookies, or inbound headers. It is not registered when the browser DSN is absent. To exercise it in Playwright, start the run with `WGA_SENTRY_BROWSER_DSN` set; `playwright-tests/sentry-tunnel.spec.ts` skips otherwise. `playwright-tests/sentry-privacy.spec.ts` checks event content without a DSN.

Sentry release assembly uses Railway's platform-provided `RAILWAY_GIT_COMMIT_SHA` Docker build argument, embedded in `buildinfo.Version` and `/usr/local/share/wga/release`. The platform-provided value must not be overridden by a service variable. Both server events and browser metadata use that embedded value; a runtime `WGA_RELEASE` variable does not override it. Local Docker builds must supply `--build-arg RAILWAY_GIT_COMMIT_SHA=$(git rev-parse HEAD)`.

`bun run build` stages browser JavaScript and source maps in `dist/browser-assets/js`, then publishes JavaScript without maps into `internal/assets/public/js`. The final container retains matching maps only at `/usr/local/share/wga/sourcemaps`, outside embedded public assets. When browser monitoring is enabled, `start-wga.sh` uploads them to `web-gallery-of-art-modernisation/wga-browser` with the embedded release and `~/assets/js` URL prefix before starting WGA. Repeated starts upload the same immutable inputs; an upload failure stops startup. The entrypoint removes the upload credential from WGA's environment after upload.

For staging, use Railway project `WGA`, environment `uat`, service `wga` (`https://beta.wga.hu`). Keep `SENTRY_AUTH_TOKEN` as a sealed service variable available only at runtime, never a Docker build argument, application setting, or browser value. Prefer an organisation upload token with the `org:ci` scope; rotate it through the secret interface without printing its value. The browser receives only its public DSN, environment, and embedded release. Validate the credential by a successful entrypoint upload, then inspect separate server/browser events for matching releases, a server failure's matching request-ID log, and an authored browser frame. `bun test resources/js/sentry.test.ts resources/scripts/release.test.ts` verifies browser privacy and release assembly offline; it does not prove staging upload or symbolication.

Postcard delivery requires `WGA_POSTCARD_TOKEN_KEYS`, a secret JSON object mapping key IDs to unpadded Base64URL-encoded 32-byte keys, and `WGA_POSTCARD_TOKEN_ACTIVE_KEY_ID`, which names the key used for new envelopes. Generate each key independently with `python3 -c 'import base64, secrets; print(base64.urlsafe_b64encode(secrets.token_bytes(32)).rstrip(b"=").decode())'`, then inject the resulting value through the deployment secret mechanism rather than committing it to `.env.example`. Server startup rejects a missing or invalid keyring; errors, logs, and operator commands must not print keys, bearer tokens, or token envelopes. For local development, `mise run app:init-env` (also run by `mise run worktree:setup`) writes a missing `.env` with a freshly generated key under the `dev` ID and never overwrites an existing `.env`; Claude Code worktrees receive a copy of the main checkout's `.env` through `.worktreeinclude`.

Rotate postcard token keys in this order:

1. Add the new key under a new key ID while retaining every key referenced by live envelopes.
2. Set `WGA_POSTCARD_TOKEN_ACTIVE_KEY_ID` to the new ID and restart the server so newly queued postcards use it.
3. Run `dist/wga postcards rewrap-token-key --from <old-id>` against the intended data directory; use `--limit` to bound a smaller batch when required, then repeat until the aggregate count is zero.
4. Verify the command reports only aggregate counts, no live envelope still references the old ID, and postcard delivery remains healthy.
5. Take and verify the required backup after rewrapping.
6. Retain the old key until every backup that can restore an old-key envelope has passed its retention window.
7. Remove the old key, restart, and confirm configuration validation and postcard delivery again.

WGA's current data-directory model resets the database between runs. Treat the baseline schema migrations as the complete contract for a fresh database: update the baseline field definition when a field's current shape changes, rather than adding a migration solely to modify historical state that is never retained.

Use S3-compatible object storage for durable uploaded files. Do not make a local filesystem path the production system of record. Classify new file types as public or restricted; treat an unclassified type as restricted, and require authorisation plus time-bounded access for restricted files.

Anonymous-write admission (visitor itineraries, and future participation surfaces) resolves a trusted client identity through `WGA_CLIENT_IP_SOURCE`. `direct` parses and canonicalises the socket peer (`RemoteAddr`) and ignores forwarding headers; `railway` is the production Railway-edge contract and requires exactly one syntactically valid `X-Railway-Edge` marker plus exactly one parseable `X-Real-IP`, ignores `X-Forwarded-For`, and fails closed on anything else. Development and test default to `direct`; production and staging must select a source explicitly. The resolver (`internal/requesttrust`) neither persists nor logs the raw client address — it is hashed by callers before use in admission limits.

Visitor-itinerary admission allows each trusted client identity a rolling one-hour budget of new drafts (`WGA_ITINERARY_DRAFT_BUDGET`) and successful publications (`WGA_ITINERARY_PUBLISH_BUDGET`). Both default to 3, the production value, and must be positive integers; startup fails and names the setting otherwise. Because the whole Playwright suite runs from one loopback client, `mise run test:playwright` and the CI Playwright job set both budgets to 1000 explicitly. Do not raise them in staging or production.

## Scheduled and external work

Cron jobs and other non-request executions start a fresh `run_id`. Preserve a stable correlation value when work continues an earlier flow, but do not reuse the originating execution identifier as the current run identifier.

For a new direct third-party integration, record work durably before attempting the external side effect when traceability, recovery, or retry matters. Define duplicate suppression or idempotency before automatic retries can repeat an external action. Make terminal outcomes explicit and retain only the data required to operate and diagnose the integration.

Classify failures at the adapter that understands the dependency. Retry only failures that can succeed unchanged; leave deterministic input, credential, configuration, contract, and code failures for explicit resolution rather than retrying them indefinitely.

## Logging and personal data

Use structured log attributes, not interpolated diagnostic strings. Attach the request-scoped logger for HTTP work and the run-scoped logger for cron or background work. WGA generates request identifiers at ingress and does not trust public request headers as an identifier source.

Use `logging.Redact` for values that may contain personal data, credentials, tokens, or payload content. Prefer internal record identifiers over names, email addresses, addresses, or raw user input. Logs and operational records must retain the minimum data needed for support and must not become a substitute for durable business history.

Never put a request path, query string, `Referer`, user agent, or client address into a log, span, or Sentry event: addresses can contain private link tokens. Identify a request by its method, matched route pattern, status, and request ID. WGA replaces PocketBase's request logger with one that records failed requests in that form (`internal/handlers/activity_log.go`), so a new route needs no configuration. Browser events use the route patterns listed in `resources/js/sentry.ts`; add a new public route there, otherwise its address is reported as `/[unmatched]`.

When a feature stores personal data, define its purpose and retention outcome. Remove or anonymise data that is no longer needed, including copies in uploads, exports, and operational by-products.

## Delivery discipline

Use Conventional Commit types for commits and pull-request titles. Keep documentation aligned with the executable configuration and CI workflow; task plans, review notes, and historical summaries are not a substitute for current guidance.

Prepare each fresh checkout or worktree with `mise run worktree:setup`, which is idempotent. Concurrent worktrees share the local Mailpit and Garage services but must use distinct `--port` values for `mise run code:run` and `mise run test:playwright`.

Use `docs/bot-protection-runbook.md` for the Cloudflare and Railway request-protection rollout, origin-secret rotation, cache verification, privacy-safe evidence, and rollback procedure.

Use `docs/observability-runbook.md` for the private Railway collector service, backend-owned credentials, UAT and production rollout, health and signal verification, and endpoint-removal rollback.

## Licence notices and SBOM

`internal/licences/manifest.json` is the reviewed record of every third-party component shipped by WGA. It contains source evidence, licence text, NOTICE material, integrity data, distribution target, and dependency relationships for the reviewed component version.

`cmd/generate-licences` discovers Go modules with `go list -deps -json ./cmd/wga`, JavaScript packages from `dist/browser-metafile.json`, browser-CSS imports, and declared third-party code bundled inside package artefacts. It validates discovery against the manifest, then writes the embedded notice page at `internal/assets/views/open-source-licences.html` and the release artefact at `dist/wga.cdx.json`.

Run `go run ./cmd/generate-licences` after `bun run build` and `go tool templ generate`. When a dependency changes, run `go run ./cmd/generate-licences --bootstrap`, then review every changed SPDX identifier, full licence text, and required NOTICE or attribution material before committing the manifest and notice page. Do not edit generated HTML or SBOM output directly. `mise run app:build` and GoReleaser run the generator automatically; release archives include `wga.cdx.json` alongside the binary.

## FOSSA analysis

`.fossa.yml` scopes FOSSA analysis to the root Go and frontend dependency manifests and excludes `.opencode` tooling metadata. Use `fossa list-targets` only to identify candidate targets: it does not apply configured filters. Use `fossa analyze --output --json` to verify the configured analysis without uploading a revision.

`docs/fossa-licensing-evidence.md` records the FOSSA compiled-source findings for `modernc.org/libc@v1.75.6` and `modernc.org/sqlite@v1.57.0`, and the build-selection review for the current `libc@v1.80.1` and `sqlite@v1.64.0`; FOSSA match retrieval for the current versions is outstanding. The findings remain unresolved pending legal review. Do not create a FOSSA exception, policy approval, licence-data correction, or credentialed CI policy gate from that evidence. Repeat the FOSSA match and build-selection review whenever either module version changes.
