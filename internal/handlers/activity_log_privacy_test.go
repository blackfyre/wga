package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/blackfyre/wga/internal/config"
	itineraryhandlers "github.com/blackfyre/wga/internal/handlers/itineraries"
	"github.com/blackfyre/wga/internal/handlers/postcards"
	itineraryworkflow "github.com/blackfyre/wga/internal/itineraries"
	"github.com/blackfyre/wga/internal/logging"
	"github.com/blackfyre/wga/internal/requesttrust"
	"github.com/blackfyre/wga/internal/utils"
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/logger"
)

const (
	activityFailureHeader = "X-Test-Failure"
	activitySecret        = "private-link-token"
	activityPeer          = "203.0.113.7"
	activityForwarded     = "198.51.100.9"
	activityUserAgent     = "visitor-browser/1.0"
)

// activityLogRouter serves the real postcard, itinerary, and PocketBase routes
// behind the production activity log. A request can ask for a failure after its
// route is matched, whose text repeats the request address as careless code
// might.
func activityLogRouter(t *testing.T, configure func(*pocketbase.PocketBase)) (http.Handler, func() []*core.Log) {
	t.Helper()

	app := pocketbase.NewWithConfig(pocketbase.Config{DefaultDataDir: t.TempDir()})
	if err := app.Bootstrap(); err != nil {
		t.Fatalf("bootstrap test app: %v", err)
	}
	t.Cleanup(func() {
		if err := app.ClearBootstrap(); err != nil {
			t.Errorf("reset test app: %v", err)
		}
	})
	app.Settings().Logs.MaxDays = 1
	app.Settings().Logs.LogIP = true
	if configure != nil {
		configure(app)
	}

	var captured []*core.Log
	app.OnModelCreate(core.LogsTableName).BindFunc(func(e *core.ModelEvent) error {
		if entry, ok := e.Model.(*core.Log); ok {
			saved := *entry
			captured = append(captured, &saved)
		}
		return e.Next()
	})

	logging.RegisterRequestIDMiddleware(app)
	registerFailureOnlyActivityLog(app)
	resolve := requesttrust.New(requesttrust.SourceDirect)
	postcards.RegisterPostcardHandlers(app, config.Captcha{}, config.PostcardTokenKeyring{}, nil, resolve)
	if err := itineraryhandlers.RegisterHandlers(app, itineraryhandlers.SecurityPolicy{
		CanonicalOrigin: "https://wga.example",
		Production:      itineraryhandlers.CookiePolicy{Name: itineraryworkflow.ProductionSessionCookieName, Secure: true},
		TrustedClientID: itineraryhandlers.TrustedClientID(resolve),
	}); err != nil {
		t.Fatalf("register itineraries: %v", err)
	}
	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		se.Router.BindFunc(func(e *core.RequestEvent) error {
			cause := fmt.Errorf("load %s for %s", e.Request.URL.RequestURI(), e.RealIP())
			switch e.Request.Header.Get(activityFailureHeader) {
			case "api error":
				return e.InternalServerError(cause.Error(), cause)
			case "wrapped error":
				return fmt.Errorf("handler: %w", e.InternalServerError(cause.Error(), cause))
			case "plain error":
				return cause
			case "panic":
				panic(cause)
			case "rendered":
				return utils.ServerFaultError(e, utils.ServerFailure{Category: "server_fault", Cause: cause})
			}
			return e.Next()
		})
		se.Router.GET("/later-feature/{key}", func(e *core.RequestEvent) error {
			return e.NoContent(http.StatusNoContent)
		})
		return se.Next()
	})

	router, err := apis.NewRouter(app)
	if err != nil {
		t.Fatalf("create router: %v", err)
	}
	var mux http.Handler
	if err := app.OnServe().Trigger(&core.ServeEvent{App: app, Router: router}, func(se *core.ServeEvent) error {
		for _, middleware := range se.Router.Middlewares {
			if middleware.Id == apis.DefaultActivityLoggerMiddlewareId {
				t.Error("PocketBase's request logger is still active")
			}
		}
		mux, err = se.Router.BuildMux()
		return err
	}); err != nil {
		t.Fatalf("trigger serve event: %v", err)
	}

	return mux, func() []*core.Log {
		t.Helper()
		handler, ok := app.Logger().Handler().(*logger.BatchHandler)
		if !ok {
			t.Fatalf("logger handler = %T, want BatchHandler", app.Logger().Handler())
		}
		// PocketBase's own logger writes asynchronously, so wait for an entry
		// instead of missing one that should not exist.
		for deadline := time.Now().Add(time.Second); ; time.Sleep(10 * time.Millisecond) {
			if err := handler.WriteAll(context.WithValue(context.Background(), logger.BlockKey, true)); err != nil {
				t.Fatalf("flush logs: %v", err)
			}
			for _, log := range captured {
				if log.Data["type"] == "request" {
					return captured
				}
			}
			if time.Now().After(deadline) {
				return captured
			}
		}
	}
}

func activityRequest(method string, target string) *http.Request {
	request := httptest.NewRequest(method, target, nil)
	request.RemoteAddr = activityPeer + ":4711"
	request.Header.Set("X-Forwarded-For", activityForwarded)
	request.Header.Set("Referer", "https://wga.example/itineraries/"+activitySecret+"?stop=1")
	request.Header.Set("User-Agent", activityUserAgent)
	return request
}

func requestEntry(t *testing.T, logs []*core.Log) *core.Log {
	t.Helper()
	var entry *core.Log
	for _, log := range logs {
		if log.Data["type"] != "request" {
			continue
		}
		if entry != nil {
			t.Fatal("request was recorded more than once")
		}
		entry = log
	}
	if entry == nil {
		t.Fatal("failed request was not recorded")
	}
	return entry
}

func assertNoRequestData(t *testing.T, logs []*core.Log) {
	t.Helper()
	for _, log := range logs {
		encoded, err := json.Marshal(log.Data)
		if err != nil {
			t.Fatalf("encode log: %v", err)
		}
		text := log.Message + " " + string(encoded)
		if unescaped, err := url.PathUnescape(text); err == nil {
			text += unescaped
		}
		for _, forbidden := range []string{activitySecret, "?token", "?stop", "?board", "?filter", "?code", "?y=1", activityPeer, activityForwarded, activityUserAgent, "wga.example"} {
			if strings.Contains(text, forbidden) {
				t.Errorf("log contains %q: %s", forbidden, text)
			}
		}
	}
}

func TestActivityLogKeepsRequestDataOut(t *testing.T) {
	routes := []struct {
		name   string
		method string
		target string
		route  string
	}{
		{"postcard link", http.MethodGet, "/postcard?token=" + activitySecret, "/postcard"},
		{"postcard submission", http.MethodPost, "/postcard?token=" + activitySecret, "/postcard"},
		{"itinerary link", http.MethodGet, "/itineraries/" + activitySecret + "?stop=2", "/itineraries/{token}"},
		{"itinerary draft import", http.MethodGet, "/itineraries/draft/from-board?board=" + activitySecret, "/itineraries/draft/from-board"},
		{"protected file", http.MethodGet, "/api/files/_superusers/r/f.jpg?token=" + activitySecret, "/api/files/{collection}/{recordId}/{filename}"},
		{"backup download", http.MethodGet, "/api/backups/" + activitySecret + ".zip?token=" + activitySecret, "/api/backups/{key}"},
		{"OAuth2 redirect", http.MethodGet, "/api/oauth2-redirect?code=" + activitySecret + "&state=" + activitySecret, "/api/oauth2-redirect"},
		{"record filter", http.MethodGet, "/api/collections/_superusers/records?filter=" + activitySecret, "/api/collections/{collection}/records"},
		{"unlisted new route", http.MethodGet, "/later-feature/" + activitySecret, "/later-feature/{key}"},
		{"secret path without a matching route", http.MethodDelete, "/itineraries/" + activitySecret + "/x?y=1", "/"},
		{"escaped path", http.MethodGet, "/itineraries/" + activitySecret + "%2Fmore%3Fa", "/itineraries/{token}"},
	}
	failures := []struct {
		name     string
		category string
	}{
		{"api error", "returned_error"},
		{"wrapped error", "returned_error"},
		{"plain error", "returned_error"},
		{"panic", "panic"},
		{"rendered", "server_fault"},
	}

	for _, route := range routes {
		for _, failure := range failures {
			t.Run(route.name+"/"+failure.name, func(t *testing.T) {
				mux, logs := activityLogRouter(t, nil)
				request := activityRequest(route.method, route.target)
				request.Header.Set(activityFailureHeader, failure.name)
				response := httptest.NewRecorder()
				mux.ServeHTTP(response, request)

				entries := logs()
				assertNoRequestData(t, entries)
				entry := requestEntry(t, entries)
				if want := route.method + " " + route.route; entry.Message != want {
					t.Errorf("message = %q, want %q", entry.Message, want)
				}
				for key, want := range map[string]any{
					"method":           route.method,
					"route":            route.route,
					"status":           int64(response.Code),
					"error":            http.StatusText(response.Code),
					"request_id":       response.Header().Get(logging.RequestIDHeader),
					"failure_category": failure.category,
				} {
					if got := entry.Data[key]; fmt.Sprint(got) != fmt.Sprint(want) || fmt.Sprint(got) == "" {
						t.Errorf("%s = %v, want %v", key, got, want)
					}
				}
				if got := fmt.Sprint(entry.Data["error_type"]); !strings.HasPrefix(got, "*") {
					t.Errorf("error_type = %q, want a Go type", got)
				}
				stack := fmt.Sprint(entry.Data["stack"])
				if failure.name == "panic" && !strings.Contains(stack, "goroutine") {
					t.Errorf("panic entry has no stack: %v", stack)
				}
			})
		}
	}
}

func TestActivityLogNormalisesClientSuppliedMethod(t *testing.T) {
	mux, logs := activityLogRouter(t, nil)
	mux.ServeHTTP(httptest.NewRecorder(), activityRequest(activitySecret, "/itineraries"))

	entries := logs()
	assertNoRequestData(t, entries)
	if got := requestEntry(t, entries).Data["method"]; got != "_OTHER" {
		t.Errorf("method = %v, want _OTHER", got)
	}
}

func TestActivityLogIdentifiesRequestsRejectedBeforeTheRequestIDMiddleware(t *testing.T) {
	mux, logs := activityLogRouter(t, func(app *pocketbase.PocketBase) {
		app.Settings().RateLimits.Enabled = true
		app.Settings().RateLimits.Rules = []core.RateLimitRule{{Label: "/", MaxRequests: 1, Duration: 60}}
	})
	target := "/later-feature/" + activitySecret
	mux.ServeHTTP(httptest.NewRecorder(), activityRequest(http.MethodGet, target))
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, activityRequest(http.MethodGet, target))
	if response.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want the rate limiter to reject the client", response.Code)
	}

	entries := logs()
	assertNoRequestData(t, entries)
	id := response.Header().Get(logging.RequestIDHeader)
	if got := requestEntry(t, entries).Data["request_id"]; id == "" || got != id {
		t.Errorf("request_id = %v, want response header %q", got, id)
	}
}

func TestRecoveredPanicRejectsUnknownFormat(t *testing.T) {
	cause := errors.New("secret")
	if stack, ok := recoveredPanic(fmt.Errorf("[RECOVERED] %w stack", cause)); ok {
		t.Errorf("unknown format accepted with stack %q", stack)
	}
}
