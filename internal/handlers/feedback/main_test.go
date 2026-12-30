package feedback

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/blackfyre/wga/internal/buildinfo"
	"github.com/blackfyre/wga/internal/config"
	"github.com/blackfyre/wga/internal/constants"
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"
)

func TestFeedbackFormView(t *testing.T) {
	originalVersion := buildinfo.Version
	buildinfo.Version = "2.0.0-rc4"
	t.Cleanup(func() {
		buildinfo.Version = originalVersion
	})

	tests := []struct {
		name    string
		referer string
		context string
	}{
		{name: "home", referer: "https://wga.example/", context: "Home"},
		{name: "other page", referer: "https://wga.example/artworks", context: "Current page"},
		{name: "missing", context: "Current page"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			view := feedbackFormView(test.referer, config.EnvironmentStaging)
			if view.Context != test.context {
				t.Errorf("context = %q, want %q", view.Context, test.context)
			}
			if view.Build != "staging · 2.0.0-rc4" {
				t.Errorf("build = %q", view.Build)
			}
		})
	}
}

func TestFeedbackRouteRejectsNonHTMXHeadRequest(t *testing.T) {
	app := pocketbase.NewWithConfig(pocketbase.Config{DefaultDataDir: t.TempDir()})
	if err := app.Bootstrap(); err != nil {
		t.Fatalf("bootstrap test application: %v", err)
	}
	t.Cleanup(func() {
		if err := app.ClearBootstrap(); err != nil {
			t.Errorf("reset test application: %v", err)
		}
	})
	RegisterHandlers(app, config.EnvironmentTest)

	router, err := apis.NewRouter(app)
	if err != nil {
		t.Fatalf("create router: %v", err)
	}
	serveEvent := &core.ServeEvent{App: app, Router: router}
	if err := app.OnServe().Trigger(serveEvent, func(event *core.ServeEvent) error {
		mux, err := event.Router.BuildMux()
		if err != nil {
			return err
		}

		response := httptest.NewRecorder()
		mux.ServeHTTP(response, httptest.NewRequest(http.MethodHead, "/feedback", nil))
		if response.Code != http.StatusBadRequest {
			t.Errorf("response status = %d, want %d", response.Code, http.StatusBadRequest)
		}

		return nil
	}); err != nil {
		t.Fatalf("trigger serve event: %v", err)
	}
}

func TestFeedbackSourcePage(t *testing.T) {
	for raw, want := range map[string]string{
		"https://wga.example/": "https://wga.example/",
		"https://wga.example/artists/rembrandt/night-watch?x=1#zoom":    "https://wga.example/artists/rembrandt/night-watch",
		"https://wga.example/postcard?token=private":                    "https://wga.example/postcard",
		"https://wga.example/itineraries/private?stop=1":                "https://wga.example/itineraries",
		"https://wga.example/later-feature/private":                     "https://wga.example/later-feature",
		"https://user:private@wga.example/dual-mode?left=/artists/some": "https://wga.example/dual-mode",
		"https://wga.example/artists/../itineraries/private":            "https://wga.example/",
		"https://wga.example/artists/%2e%2E/itineraries/private":        "https://wga.example/",
		"https://wga.example/artists%2F..%2Fitineraries/private":        "https://wga.example/",
		`https://wga.example/artists\..\itineraries\private`:            "https://wga.example/",
		"https://wga.example//itineraries/private":                      "https://wga.example/",
		"https://wga.example/artists/":                                  "https://wga.example/artists/",
		"https://wga.example":                                           "https://wga.example",
		"javascript:private":                                            "",
		"/itineraries/x":                                                "",
		"":                                                              "",
	} {
		if got := feedbackSourcePage(raw); got != want {
			t.Errorf("feedbackSourcePage(%q) = %q, want %q", raw, got, want)
		}
	}
}

func TestFeedbackReportStoresNoPrivateSourceAddress(t *testing.T) {
	app := pocketbase.NewWithConfig(pocketbase.Config{DefaultDataDir: t.TempDir()})
	if err := app.Bootstrap(); err != nil {
		t.Fatalf("bootstrap test application: %v", err)
	}
	t.Cleanup(func() {
		if err := app.ClearBootstrap(); err != nil {
			t.Errorf("reset test application: %v", err)
		}
	})
	collection := core.NewBaseCollection(constants.CollectionFeedbacks)
	collection.Fields.Add(
		&core.TextField{Name: "email"}, &core.TextField{Name: "name"}, &core.TextField{Name: "message"},
		&core.TextField{Name: "category"}, &core.URLField{Name: "refer_to", Required: true},
	)
	if err := app.Save(collection); err != nil {
		t.Fatalf("save feedback collection: %v", err)
	}

	submit := func(contentType string, body string) {
		t.Helper()
		request := httptest.NewRequest(http.MethodPost, "/feedback", strings.NewReader(body))
		request.Header.Set("Content-Type", contentType)
		request.Header.Set("Referer", "https://wga.example/itineraries/private-link-token?stop=1")
		event := &core.RequestEvent{App: app}
		event.Request = request
		event.Response = httptest.NewRecorder()
		if err := processFeedbackForm(event, app, config.EnvironmentTest); err != nil {
			t.Fatalf("submit feedback: %v", err)
		}
	}
	submit("application/x-www-form-urlencoded", "category=general&message=A+useful+remark+about+this+page")
	submit("application/json", `{"category":"general","message":"A useful remark about this page","refer_to":"https://wga.example/itineraries/private-link-token"}`)

	records, err := app.FindAllRecords(constants.CollectionFeedbacks)
	if err != nil {
		t.Fatalf("read feedback: %v", err)
	}
	if len(records) != 2 {
		t.Fatalf("stored reports = %d, want 2", len(records))
	}
	for _, record := range records {
		if got := record.GetString("refer_to"); got != "https://wga.example/itineraries" {
			t.Errorf("refer_to = %q, want the source page without its private segment", got)
		}
	}
}
