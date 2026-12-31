# Design

## Decisions

### Replace PocketBase's request logger instead of filtering its output

WGA removes PocketBase's activity-log middleware and writes its own entry from values that cannot carry visitor input. The alternative, rewriting stored entries through a log-model hook, needs a list of fields and secrets to hide, and a new PocketBase field or WGA route would be stored in the clear until someone extends that list.

Error text is replaced by the status text and the Go type of the cause, because any error can quote request input. A recovered panic keeps its stack without the panic value.

### Match browser addresses against known route patterns

The browser has no access to the server's route table, so the adapter holds a list of route patterns. An address that matches none of them is reported as `/[unmatched]`: an outdated list costs diagnostic detail, never privacy. Published script and stylesheet paths are kept because source-map resolution needs them.

## Risks

- A request that matches no route is recorded with the catch-all pattern `/`; the 404 status distinguishes it from the homepage.
- PocketBase's own messages at debug level can contain error text and client addresses. They are not stored while the minimum log level stays at the default, "info"; the observability runbook states this.
