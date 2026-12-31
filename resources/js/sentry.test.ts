import { expect, test } from "bun:test";
import {
  captureTestMessage,
  initialiseSentry,
  loadSentryConfiguration,
  scrubSentryEvent,
} from "./sentry";

test("loads browser Sentry configuration from page metadata", () => {
  const configuration = loadSentryConfiguration({
    querySelector(selector) {
      if (selector === 'meta[name="sentry-dsn"]') {
        return {
          getAttribute: () => "https://public@example.ingest.sentry.io/1",
        };
      }
      if (selector === 'meta[name="sentry-environment"]') {
        return { getAttribute: () => "production" };
      }
      if (selector === 'meta[name="sentry-release"]') {
        return { getAttribute: () => "test-release" };
      }
      return null;
    },
  });

  expect(configuration).toEqual({
    dsn: "https://public@example.ingest.sentry.io/1",
    environment: "production",
    release: "test-release",
  });
});

test("initialises Sentry only when a DSN is configured", () => {
  const calls: unknown[] = [];
  const initialise = ((options: unknown) => {
    calls.push(options);
    return {};
  }) as typeof import("@sentry/browser").init;

  expect(
    initialiseSentry(
      { dsn: "", environment: "development", release: "" },
      initialise,
    ),
  ).toBe(false);
  expect(calls).toEqual([]);
  expect(
    initialiseSentry(
      {
        dsn: "https://public@example.ingest.sentry.io/1",
        environment: "production",
        release: "test-release",
      },
      initialise,
    ),
  ).toBe(true);
  expect(calls).toEqual([
    {
      dsn: "https://public@example.ingest.sentry.io/1",
      environment: "production",
      release: "test-release",
      tunnel: "/diagnostics/browser",
      dataCollection: {
        userInfo: false,
        cookies: false,
        httpHeaders: {
          request: { allow: ["user-agent"] },
          response: false,
        },
        httpBodies: [],
        urlQueryParams: false,
        graphQL: { document: false, variables: false },
        genAI: { inputs: false, outputs: false },
        mcp: { inputs: false, outputs: false },
        databaseQueryData: false,
        queues: false,
        stackFrameVariables: false,
      },
      beforeBreadcrumb: expect.any(Function),
      beforeSend: scrubSentryEvent,
    },
  ]);
  const options = calls[0] as {
    beforeBreadcrumb: (breadcrumb: {
      category: string;
      data: Record<string, unknown>;
    }) => { data?: Record<string, unknown> } | null;
  };
  expect(
    options.beforeBreadcrumb({
      category: "console",
      data: { arguments: ["private"] },
    })?.data?.arguments,
  ).toBeUndefined();
});

test("does not report successful initialisation when the SDK returns no client", () => {
  const originalError = console.error;
  console.error = () => {};

  try {
    expect(
      initialiseSentry(
        {
          dsn: "https://public@example.ingest.sentry.io/1",
          environment: "production",
          release: "test-release",
        },
        (() => undefined) as typeof import("@sentry/browser").init,
      ),
    ).toBe(false);
  } finally {
    console.error = originalError;
  }
});

test("continues when Sentry initialisation throws", () => {
  const originalError = console.error;
  console.error = () => {};

  try {
    expect(
      initialiseSentry(
        {
          dsn: "https://public@example.ingest.sentry.io/1",
          environment: "production",
          release: "test-release",
        },
        (() => {
          throw new Error("initialisation failed");
        }) as typeof import("@sentry/browser").init,
      ),
    ).toBe(false);
  } finally {
    console.error = originalError;
  }
});

test("scrubs query parameters from Sentry event URLs", () => {
  const event = scrubSentryEvent({
    exception: {
      values: [
        {
          stacktrace: {
            frames: [
              {
                filename: "https://wga.example/postcard?p=secret#fragment",
                abs_path: "https://wga.example/postcard?p=secret#fragment",
              },
            ],
          },
        },
      ],
    },
    request: { url: "https://wga.example/postcard?p=secret#fragment" },
    breadcrumbs: [
      {
        data: {
          url: "https://wga.example/postcard?p=secret",
          from: "https://wga.example/postcard?p=secret",
          to: "https://wga.example/artworks?filter=secret",
        },
      },
    ],
  });

  expect(event.request?.url).toBe("https://wga.example/postcard");
  expect(event.exception?.values?.[0]?.stacktrace?.frames?.[0]?.filename).toBe(
    "https://wga.example/postcard",
  );
  expect(event.exception?.values?.[0]?.stacktrace?.frames?.[0]?.abs_path).toBe(
    "https://wga.example/postcard",
  );
  expect(event.breadcrumbs?.[0]?.data?.url).toBe(
    "https://wga.example/postcard",
  );
  expect(event.breadcrumbs?.[0]?.data?.from).toBe(
    "https://wga.example/postcard",
  );
  expect(event.breadcrumbs?.[0]?.data?.to).toBe("https://wga.example/artworks");
});

test("scrubs query parameters from relative breadcrumb URLs", () => {
  const event = scrubSentryEvent({
    breadcrumbs: [
      {
        data: { url: "/dual-mode/lookup?q=secret#fragment" },
      },
    ],
  });

  expect(event.breadcrumbs?.[0]?.data?.url).toBe("/dual-mode/lookup");
});

test("reports path-relative breadcrumb URLs as unmatched", () => {
  const event = scrubSentryEvent({
    breadcrumbs: [
      {
        data: { url: "lookup?q=secret" },
      },
    ],
  });

  expect(event.breadcrumbs?.[0]?.data?.url).toBe("/[unmatched]");
});

test("removes console breadcrumb arguments", () => {
  const event = scrubSentryEvent({
    breadcrumbs: [
      {
        category: "console",
        message: "private",
        data: { arguments: [{ sender: "private", message: "private" }] },
      },
    ],
  });

  expect(event.breadcrumbs?.[0]?.data?.arguments).toBeUndefined();
  expect(event.breadcrumbs?.[0]?.message).toBeUndefined();
});

test("fails closed for malformed URLs", () => {
  const event = scrubSentryEvent({
    request: { url: "http://[invalid?token=secret" },
  });
  expect(event.request?.url).toBe("[invalid-url]");
});

test("captures the intentional test message", () => {
  let message = "";
  captureTestMessage((value) => {
    message = value;
  });

  expect(message).toBe("It works!");
});

const secret = "private-link-token";

test.each([
  [`/postcard?token=${secret}`, "/postcard"],
  [`/itineraries/${secret}?stop=2`, "/itineraries/{token}"],
  [
    `/itineraries/draft/from-board?board=${secret}`,
    "/itineraries/draft/from-board",
  ],
  ["/itineraries/published", "/itineraries/published"],
  ["/artists/rembrandt/night-watch", "/artists/{name}/{awid}"],
  [`/later-feature/${secret}`, "/[unmatched]"],
  [`/${secret}`, "/[unmatched]"],
  [`/assets/${secret}`, "/[unmatched]"],
  ["/assets/js/app-1a2b.js?v=1", "/assets/js/app-1a2b.js"],
])("reports %s by route pattern everywhere in an event", (path, expected) => {
  const url = `https://visitor:${secret}@wga.example${path}`;
  const expectedURL = `https://wga.example${expected}`;
  const event = scrubSentryEvent({
    message: `Cannot open ${url}`,
    exception: {
      values: [
        {
          type: "TypeError",
          value: `History state '${url}' failed after "${path}"`,
          stacktrace: { frames: [{ filename: url, abs_path: url, lineno: 1 }] },
        },
        { type: "Error" },
      ],
    },
    request: {
      url,
      query_string: `token=${secret}`,
      headers: { Referer: url, "User-Agent": "visitor-browser/1.0" },
    },
    breadcrumbs: [
      { category: "navigation", data: { from: path, to: url } },
      {
        category: "fetch",
        data: { method: "GET", url, status_code: 500, detail: path },
      },
      { category: "sentry.event", message: `Error at ${url}` },
    ],
    extra: { __serialized__: { requestPath: path } },
  });

  expect(JSON.stringify(event)).not.toContain(secret);
  expect(event).toMatchObject({
    message: `Cannot open ${expectedURL}`,
    exception: {
      values: [
        {
          type: "TypeError",
          value: `History state '${expectedURL}' failed after "${expected}"`,
          stacktrace: {
            frames: [
              { filename: expectedURL, abs_path: expectedURL, lineno: 1 },
            ],
          },
        },
        { type: "Error" },
      ],
    },
    request: {
      url: expectedURL,
      headers: { "User-Agent": "visitor-browser/1.0" },
    },
    breadcrumbs: [
      { data: { from: expected, to: expectedURL } },
      { data: { method: "GET", url: expectedURL, status_code: 500 } },
      { message: `Error at ${expectedURL}` },
    ],
  });
  expect(event.request?.headers?.Referer).toBeUndefined();
  expect(event.extra).toBeUndefined();
});

test("keeps ordinary error text and hides opaque addresses", () => {
  const event = scrubSentryEvent({
    message: `Unexpected token in JSON. See itineraries/${secret} or wga.example/itineraries/${secret}`,
    request: { url: `blob:https://wga.example/${secret}` },
  });

  expect(event.message).toBe("Unexpected token in JSON. See [path] or [path]");
  expect(event.request?.url).toBe("blob:[redacted]");
});

test.each([
  [`Cannot fetch postcard?token=${secret}`, "Cannot fetch [path]"],
  [`Cannot fetch ?token=${secret}.`, "Cannot fetch [path]."],
  [
    `Cannot fetch https://wga.example/postcard?note=a'b&token=${secret}`,
    "Cannot fetch https://wga.example/postcard",
  ],
  [
    `Failed (/itineraries/${secret}), retry?`,
    "Failed (/itineraries/{token}), retry?",
  ],
  [`fetch('/itineraries/${secret}?a=(${secret})')`, "[path])')"],
])("scrubs the address in %s", (message, expected) => {
  const event = scrubSentryEvent({
    message,
    exception: { values: [{ type: message, value: message }] },
    logentry: { message, params: [message] },
    tags: { address: message },
    contexts: { page: { address: message }, culture: { locale: "en-GB" } },
  });

  expect(event.message).toBe(expected);
  expect(event.exception?.values?.[0]).toMatchObject({
    type: expected,
    value: expected,
  });
  expect(event.contexts?.culture).toEqual({ locale: "en-GB" });
  expect(JSON.stringify(event)).not.toContain(secret);
});
