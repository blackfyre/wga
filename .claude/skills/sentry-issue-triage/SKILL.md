---
name: sentry-issue-triage
description: Use when investigating a WGA Sentry issue, including a WGA-SERVER issue key or a sentry.io issue URL. Retrieves issue evidence, correlates staging failures with Railway logs, traces the responsible code, and verifies a minimal fix.
---

# Triage WGA Sentry issues

## Scope

Use this workflow for WGA server errors reported in Sentry. Treat the issue
title as a symptom, not a root cause. Do not resolve an issue until the user
explicitly requests it and the corrective change is deployed or otherwise
confirmed effective.

## Retrieve Sentry evidence

1. Check that `sentry-cli` is authenticated:

   ```bash
   sentry-cli info
   ```

2. Get the issue by numeric ID. WGA server issues use organisation
   `web-gallery-of-art-modernisation` and project `wga-server`:

   ```bash
   sentry-cli issues list \
     --org "web-gallery-of-art-modernisation" \
     --project "wga-server" \
     --id "<issue-id>"
   ```

3. Get the latest event and its tags. `sentry-cli` does not expose full event
   detail in this version, but its trace output includes the event response:

   ```bash
   sentry-cli events list \
     --org "web-gallery-of-art-modernisation" \
     --project "wga-server" \
     --show-tags \
     --max-rows 1 \
     --log-level trace
   ```

   Record the event time, URL location, error type, environment, and event ID.
   Do not expose authentication tokens from trace output.

## Correlate with deployment logs

For `staging` events, inspect the WGA Railway `uat` environment. Use the
Railway MCP tools rather than changing service configuration:

- project `409f64c7-6538-4e3b-ba3d-148e226153cc` (`WGA`)
- environment `7e075372-1266-408c-b163-c071c1322da8` (`uat`)
- service `bd01381f-a766-40ca-b1e3-0e1f28be8b05` (`wga`)

Request both `deploy` and `http` logs for a narrow window around the Sentry
event. Use the request path, method, status, user agent, and timestamp to
identify the triggering request. Expand the window only when necessary.

## Diagnose and fix

1. Call `codegraph_explore` before reading or editing application code. Trace
   the reported source location, handler, middleware, and existing tests.
2. Establish whether the response was an actual server fault or an invalid,
   automated, or otherwise expected request being assigned an incorrect 5xx
   status.
3. Make the smallest coherent fix. Add a focused regression test that recreates
   the observed HTTP method, path, and relevant request headers.
4. Run the focused Go tests and `git diff --check`. Preserve unrelated working
   tree changes.

## Resolve an issue

Only after the user asks to resolve it and the fix is confirmed deployed:

```bash
sentry-cli issues resolve \
  --org "web-gallery-of-art-modernisation" \
  --project "wga-server" \
  --id "<issue-id>"
```

Verify the resulting issue status with the corresponding `issues list` command.
