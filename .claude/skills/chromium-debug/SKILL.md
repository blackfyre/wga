---
name: chromium-debug
description: Use when debugging WGA in an interactive Chromium instance, or when asked to use `mise run debug:chromium` or Chrome DevTools Protocol on the local application.
---

# Debug WGA with Chromium

`mise run debug:chromium` starts Chromium at `http://localhost:8090` with its
Chrome DevTools Protocol endpoint on `http://127.0.0.1:9222`. Use that existing
browser for interactive visual and client-side debugging rather than launching
a separate headless browser.

## Workflow

1. Confirm the local application is reachable at `http://localhost:8090`.
2. Check whether Chromium is already available with
   `curl --fail --silent http://127.0.0.1:9222/json/version`.
3. If it is not available, start the configured task in the background:

   ```sh
   setsid mise run debug:chromium </dev/null > /tmp/wga-chromium.log 2>&1 &
   ```

   Wait for the CDP endpoint to respond before proceeding. Do not start a
   second instance if it is already available.

4. Attach Playwright to the existing browser over CDP. Use the browser's
   existing context and page, and close only the Playwright connection when
   finished:

   ```js
   import { chromium } from "playwright";

   const browser = await chromium.connectOverCDP("http://127.0.0.1:9222");
   const context = browser.contexts()[0];
   const page = context.pages()[0];

   // Inspect the page or use page.evaluate(...).

   await browser.close();
   ```

   If Playwright times out while the `/json/version` endpoint is healthy, use
   the page target's `webSocketDebuggerUrl` from `/json/list` with Bun's
   `WebSocket` client to issue CDP commands directly. Keep this as a fallback;
   do not change the configured Chromium flags to work around an attachment
   failure.

5. Use DevTools or CDP inspection to reproduce the issue, inspect console
   errors, network activity, DOM/layout, and client-side state. Report observed
   evidence before changing code.

## Boundaries

- The Mise task owns Chromium flags and its profile. Do not duplicate the
  command or alter Chromium flags in ad-hoc shell commands.
- Do not kill Chromium processes or delete its profile unless the user asks.
- CDP attachment is Chromium-only and lower fidelity than a Playwright-owned
  browser; do not rely on advanced features such as request routing.
- Keep normal focused Playwright tests for automated verification after the
  interactive investigation.
