import * as Sentry from "@sentry/browser";

export type SentryConfiguration = {
  dsn: string;
  environment: string;
  release: string;
};

// Route patterns whose literal text may appear in an event. A path that matches
// none of them is reported as "/[unmatched]", so a new route is safe before it
// is listed here. Literal segments win over "{…}" segments.
const ROUTE_PATTERNS = [
  "/",
  "/artists",
  "/artists/{name}",
  "/artists/{name}/{awid}",
  "/artists/{name}/selections/{selectionID}",
  "/artworks",
  "/artworks/results",
  "/contributors",
  "/diagnostics/browser",
  "/dual-mode",
  "/dual-mode/lookup",
  "/feedback",
  "/glossary",
  "/guestbook",
  "/guestbook/add",
  "/inspire",
  "/itineraries",
  "/itineraries/draft",
  "/itineraries/draft/add",
  "/itineraries/draft/clear",
  "/itineraries/draft/from-board",
  "/itineraries/draft/meta",
  "/itineraries/draft/move",
  "/itineraries/draft/narration",
  "/itineraries/draft/remove",
  "/itineraries/new",
  "/itineraries/published",
  "/itineraries/session",
  "/itineraries/{token}",
  "/keyboard/suggestions",
  "/open-source-licences",
  "/pages/{slug}",
  "/postcard",
  "/postcard/send",
  "/search",
  "/search/results",
  "/sentry-test",
  "/statistics",
  "/study-board",
  "/timeline",
  "/tours",
  "/tours/{slug}",
  "/tours/{slug}/{page}",
].map((pattern) => ({ pattern, segments: pattern.split("/") }));

const UNMATCHED_PATH = "/[unmatched]";
const INVALID_URL = "[invalid-url]";

// Source maps resolve stack frames by the published script path.
const ASSET_PATH = /^\/assets\/(?:[\w.-]+\/)*[\w.-]+\.(?:js|css)$/;

const isParameter = (segment: string): boolean => segment.startsWith("{");

const routePattern = (path: string): string => {
  if (ASSET_PATH.test(path)) {
    return path;
  }
  const segments = path.split("/");
  const matches = ROUTE_PATTERNS.filter(
    (route) =>
      route.segments.length === segments.length &&
      route.segments.every(
        (segment, index) => isParameter(segment) || segment === segments[index],
      ),
  );
  const literal = matches.find((route) => !route.segments.some(isParameter));

  return (literal ?? matches[0])?.pattern ?? UNMATCHED_PATH;
};

const scrubURL = (value: string): string => {
  try {
    const isRelative =
      !value.startsWith("//") && !/^[a-zA-Z][a-zA-Z\d+.-]*:/.test(value);
    const url = new URL(value, "https://wga.invalid");
    if (url.protocol !== "https:" && url.protocol !== "http:") {
      return `${url.protocol}[redacted]`;
    }
    const path = routePattern(url.pathname);

    return isRelative ? path : `${url.protocol}//${url.host}${path}`;
  } catch {
    return INVALID_URL;
  }
};

// Error text can quote an address, for example from fetch or the History API.
// Any other word with a slash or a query may be a relative address, so it is
// dropped whole: quotes and brackets inside it are not reliable boundaries.
const scrubText = (value: string): string =>
  value.replace(/\S+/g, (word) => {
    if (!/\/|\?[^"'`)>\].,;:!?]/.test(word)) {
      return word;
    }
    const opening = /^["'`(<[]*/.exec(word)?.[0] ?? "";
    const closing = /["'`)>\].,;:!]*$/.exec(word)?.[0] ?? "";
    const address = word.slice(opening.length, word.length - closing.length);
    const isAddress =
      address.startsWith("/") || /^[a-zA-Z][a-zA-Z\d+.-]*:/.test(address);
    return `${opening}${isAddress ? scrubURL(address) : "[path]"}${closing}`;
  });

const scrubBreadcrumb = (breadcrumb: Sentry.Breadcrumb): Sentry.Breadcrumb => {
  const data: Record<string, unknown> = {};
  for (const key of ["method", "status_code", "ui.component_name"]) {
    if (breadcrumb.data?.[key] !== undefined) {
      data[key] = breadcrumb.data[key];
    }
  }
  for (const key of ["url", "from", "to"]) {
    if (typeof breadcrumb.data?.[key] === "string") {
      data[key] = scrubURL(breadcrumb.data[key]);
    }
  }

  return {
    ...breadcrumb,
    message:
      breadcrumb.category === "console" || breadcrumb.message === undefined
        ? undefined
        : scrubText(breadcrumb.message),
    data,
  };
};

const scrubStackFrame = (frame: Sentry.StackFrame): Sentry.StackFrame => {
  const scrubbed = { ...frame };
  if (scrubbed.filename) {
    scrubbed.filename = scrubURL(scrubbed.filename);
  }
  if (scrubbed.abs_path) {
    scrubbed.abs_path = scrubURL(scrubbed.abs_path);
  }

  return scrubbed;
};

const scrubException = (exception: Sentry.Exception): Sentry.Exception => ({
  ...exception,
  type: exception.type && scrubText(exception.type),
  value: exception.value && scrubText(exception.value),
  stacktrace: exception.stacktrace && {
    ...exception.stacktrace,
    frames: exception.stacktrace.frames?.map(scrubStackFrame),
  },
});

const scrubEventException = (exception: Sentry.Event["exception"]) => {
  if (!exception?.values) {
    return exception;
  }

  return { ...exception, values: exception.values.map(scrubException) };
};

// Rebuilds the request from its address and user agent. The SDK also attaches
// the Referer, which can be a private link.
const scrubRequest = (request: Sentry.Event["request"]) => {
  if (!request) {
    return request;
  }
  const userAgent = request.headers?.["User-Agent"];

  return {
    ...(request.url ? { url: scrubURL(request.url) } : {}),
    ...(userAgent ? { headers: { "User-Agent": userAgent } } : {}),
  };
};

// Free-form fields are never sent. "extra" holds a serialised copy of any thrown
// non-error value, such as a DOM or HTMX event that carries request addresses.
export const scrubSentryEvent = (event: Sentry.Event): Sentry.Event => ({
  ...event,
  message: event.message && scrubText(event.message),
  exception: scrubEventException(event.exception),
  request: scrubRequest(event.request),
  breadcrumbs: event.breadcrumbs?.map(scrubBreadcrumb),
  contexts: event.contexts && {
    trace: event.contexts.trace,
    culture: event.contexts.culture,
  },
  extra: undefined,
  logentry: undefined,
  tags: undefined,
  user: undefined,
});

type MetadataDocument = {
  querySelector: (selector: string) => {
    getAttribute: (name: string) => string | null;
  } | null;
};

export const loadSentryConfiguration = (
  document: MetadataDocument,
): SentryConfiguration => ({
  dsn:
    document
      .querySelector('meta[name="sentry-dsn"]')
      ?.getAttribute("content") ?? "",
  environment:
    document
      .querySelector('meta[name="sentry-environment"]')
      ?.getAttribute("content") ?? "",
  release:
    document
      .querySelector('meta[name="sentry-release"]')
      ?.getAttribute("content") ?? "",
});

// First-party relay path (observability.BrowserTunnelPath). Content blockers
// reject requests to sentry.io, so envelopes are sent to the page's origin.
export const SENTRY_TUNNEL_PATH = "/diagnostics/browser";

// Version 11 collects more personal data, including the visitor's IP address,
// unless each category is set. Collect only what error monitoring needs.
export const SENTRY_DATA_COLLECTION: Sentry.BrowserOptions["dataCollection"] = {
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
};

export const initialiseSentry = (
  configuration: SentryConfiguration,
  initialise: typeof Sentry.init = Sentry.init,
): boolean => {
  if (configuration.dsn === "") {
    return false;
  }

  try {
    const client = initialise({
      dsn: configuration.dsn,
      environment: configuration.environment,
      release: configuration.release,
      tunnel: SENTRY_TUNNEL_PATH,
      dataCollection: SENTRY_DATA_COLLECTION,
      beforeBreadcrumb: scrubBreadcrumb,
      beforeSend: scrubSentryEvent,
    });
    if (!client) {
      console.error("Sentry browser initialisation failed");
      return false;
    }
    return true;
  } catch (error) {
    console.error("Sentry browser initialisation failed", error);
    return false;
  }
};

export const captureTestMessage = (
  capture: typeof Sentry.captureMessage = Sentry.captureMessage,
) => {
  capture("It works!");
};
