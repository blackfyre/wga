package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/blackfyre/wga/internal/logging"
	"github.com/blackfyre/wga/internal/observability"
	"github.com/blackfyre/wga/internal/requestfailure"
	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/hook"
	"github.com/pocketbase/pocketbase/tools/router"
)

const activityLogMiddlewareID = "wgaFailureOnlyActivityLog"

// protectionRejectionKey marks a response written by public-read admission.
// Unlike the general expected-response marker, it is never set for other
// rendered 5xx failures, which keep their activity row.
const protectionRejectionKey = "wga.protection_rejection"

func isProtectionRejection(e *core.RequestEvent) bool {
	rejected, _ := e.Get(protectionRejectionKey).(bool)
	return rejected
}

// registerFailureOnlyActivityLog replaces PocketBase's request activity logger,
// which stores the request address, Referer, user agent, client addresses, and
// error text of every request. The replacement records failed requests only and
// builds each entry from values that cannot carry visitor input: a new route
// is therefore safe without being listed anywhere.
//
// A request is skipped when it returns no error and its response is below 500
// or an admission rejection, so a flood of successful or admission-rejected
// requests does not cost one persisted row each, while server faults rendered
// without an error are still recorded. The handler wraps the whole chain,
// including protection middleware that short-circuits it.
func registerFailureOnlyActivityLog(app core.App) {
	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		// Unbind also excludes the ID from existing child groups and routes, so
		// the replacement needs an ID of its own.
		se.Router.Unbind(apis.DefaultActivityLoggerMiddlewareId)
		se.Router.Bind(&hook.Handler[*core.RequestEvent]{
			Id:       activityLogMiddlewareID,
			Priority: apis.DefaultActivityLoggerMiddlewarePriority,
			Func: func(e *core.RequestEvent) error {
				started := time.Now()
				err := e.Next()
				if err != nil || (e.Status() >= http.StatusInternalServerError && !isProtectionRejection(e)) {
					logFailedRequest(e, err, time.Since(started))
				}
				return err
			},
		})
		return se.Next()
	})
}

// logFailedRequest writes one activity entry. Only fixed, classified, or
// server-generated values belong here. Never add the request address, a path
// value, a header, a client address, or error text.
func logFailedRequest(e *core.RequestEvent, err error, elapsed time.Duration) {
	// Middleware that rejects a request before the request-ID middleware runs
	// leaves it without an identifier.
	if logging.RequestID(e) == "" {
		logging.AttachRequestID(e)
	}

	status := e.Status()
	if status == 0 && err != nil {
		status = router.ToApiError(err).Status
	}
	method := observability.RequestMethod(e.Request.Method)
	route := observability.RequestRoute(e.Request)
	category, stack, cause := classifyFailure(e, err)

	attrs := []any{
		"type", "request",
		"execTime", float64(elapsed) / float64(time.Millisecond),
		"method", method,
		"route", route,
		"status", status,
		"error", http.StatusText(status),
		"error_type", logging.ErrorType(cause),
		"failure_category", category,
	}
	if stack != "" {
		attrs = append(attrs, "stack", stack)
	}
	if e.Auth != nil {
		attrs = append(attrs, "auth", e.Auth.Collection().Name)
		if e.App.Settings().Logs.LogAuthId {
			attrs = append(attrs, "authId", e.Auth.Id)
		}
	}

	logger := logging.RequestLogger(e.App, e)
	if err != nil {
		logger.Error(method+" "+route, attrs...)
		return
	}
	logger.Info(method+" "+route, attrs...)
}

// classifyFailure returns a fixed category, the stack of a recovered panic, and
// the innermost known cause. The cause is for its type only: its text can
// quote visitor input.
func classifyFailure(e *core.RequestEvent, err error) (category string, stack string, cause error) {
	cause, category = err, "returned_error"
	if err == nil {
		category = "status_without_cause"
	}

	var apiErr *router.ApiError
	if errors.As(err, &apiErr) {
		if raw, ok := apiErr.RawData().(error); ok {
			cause = raw
			if trace, ok := recoveredPanic(raw); ok {
				return "panic", trace, errors.Unwrap(raw)
			}
		}
	}
	if recorded, ok := requestfailure.From(e); ok {
		if recorded.Cause != nil {
			cause = recorded.Cause
		}
		if recorded.Category != "" {
			category = recorded.Category
		}
	}

	return category, "", cause
}

// recoveredPanic returns the stack from PocketBase's "[PANIC RECOVER] <value>
// <stack>" error, whose wrapped error is the panic value. It reports false when a
// PocketBase upgrade changes the format, so the value is never recorded.
func recoveredPanic(raw error) (string, bool) {
	value := errors.Unwrap(raw)
	if value == nil {
		return "", false
	}

	return strings.CutPrefix(raw.Error(), fmt.Sprintf("[PANIC RECOVER] %s ", value))
}
