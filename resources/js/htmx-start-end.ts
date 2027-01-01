// Remove the override from htmx-start-begin.ts; the native value applies again.
Reflect.deleteProperty(document, "readyState");
