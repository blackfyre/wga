package artists

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/blackfyre/wga/internal/artworks"
	"github.com/blackfyre/wga/internal/config"
	"github.com/blackfyre/wga/internal/constants"
	"github.com/blackfyre/wga/internal/utils"
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/router"
)

// newArtworkRouteApp builds the route test app in local development.
func newArtworkRouteApp(t *testing.T) (*pocketbase.PocketBase, func(string, ...bool) *httptest.ResponseRecorder) {
	t.Helper()
	return newArtworkRouteAppWithEnvironment(t, config.EnvironmentDevelopment)
}

func newArtworkRouteAppWithEnvironment(t *testing.T, environment config.Environment) (*pocketbase.PocketBase, func(string, ...bool) *httptest.ResponseRecorder) {
	t.Helper()

	app := pocketbase.NewWithConfig(pocketbase.Config{DefaultDataDir: t.TempDir()})
	if err := app.Bootstrap(); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	t.Cleanup(func() {
		if err := app.ClearBootstrap(); err != nil {
			t.Errorf("reset: %v", err)
		}
	})

	saveRecordCollection(t, app, core.NewBaseCollection("Schools"), constants.CollectionSchools,
		&core.TextField{Name: "name"},
		&core.TextField{Name: "slug"},
	)
	saveRecordCollection(t, app, core.NewBaseCollection("Art_forms"), constants.CollectionArtForms,
		&core.TextField{Name: "name"},
		&core.TextField{Name: "slug"},
	)
	saveRecordCollection(t, app, core.NewBaseCollection("Art_types"), constants.CollectionArtTypes,
		&core.TextField{Name: "name"},
		&core.TextField{Name: "slug"},
	)
	saveRecordCollection(t, app, core.NewBaseCollection("Locations"), constants.CollectionLocations,
		&core.TextField{Name: "name", Required: true},
		&core.BoolField{Name: "museum"},
		&core.BoolField{Name: "is_public"},
	)
	saveRecordCollection(t, app, core.NewBaseCollection("Glossary"), constants.CollectionGlossary,
		&core.TextField{Name: "expression", Required: true},
		&core.TextField{Name: "definition", Required: true},
	)
	saveRecordCollection(t, app, core.NewBaseCollection("Music_composer"), "music_composer",
		&core.TextField{Name: "name", Required: true},
		&core.SelectField{Name: "century", Values: []string{"17"}, MaxSelect: 1},
		&core.BoolField{Name: "published"},
	)
	saveRecordCollection(t, app, core.NewBaseCollection("Art_periods"), "art_periods",
		&core.TextField{Name: "name"},
		&core.TextField{Name: "slug"},
		&core.NumberField{Name: "start"},
		&core.NumberField{Name: "end"},
	)
	saveRecordCollection(t, app, core.NewBaseCollection("Artists"), constants.CollectionArtists,
		&core.TextField{Name: "name"},
		&core.TextField{Name: "filing_name"},
		&core.TextField{Name: "short_name"},
		&core.TextField{Name: "slug"},
		&core.TextField{Name: "bio"},
		&core.TextField{Name: "profession"},
		&core.RelationField{Name: "school", CollectionId: constants.CollectionSchools, MinSelect: 0, MaxSelect: 10},
		&core.BoolField{Name: "published"},
	)
	saveRecordCollection(t, app, core.NewBaseCollection("Music_song"), "music_song",
		&core.TextField{Name: "title", Required: true},
		&core.RelationField{Name: "composer", CollectionId: "music_composer", MinSelect: 1, MaxSelect: 20},
		&core.TextField{Name: "source"},
		&core.BoolField{Name: "published"},
	)
	saveRecordCollection(t, app, core.NewBaseCollection("Artworks"), constants.CollectionArtworks,
		&core.TextField{Name: "title", Required: true},
		&core.RelationField{Name: "author", CollectionId: constants.CollectionArtists, MinSelect: 1, MaxSelect: 10},
		&core.RelationField{Name: "primary_author", CollectionId: constants.CollectionArtists, MaxSelect: 1},
		&core.RelationField{Name: "co_authors", CollectionId: constants.CollectionArtists, MaxSelect: 10},
		&core.RelationField{Name: "form", CollectionId: constants.CollectionArtForms, MinSelect: 1, MaxSelect: 20},
		&core.RelationField{Name: "type", CollectionId: constants.CollectionArtTypes, MinSelect: 0, MaxSelect: 20},
		&core.RelationField{Name: "school", CollectionId: constants.CollectionSchools, MinSelect: 0, MaxSelect: 10},
		&core.TextField{Name: "technique"},
		&core.EditorField{Name: "comment"},
		&core.BoolField{Name: "published"},
		&core.TextField{Name: "image"},
		&core.NumberField{Name: "image_width"},
		&core.NumberField{Name: "image_height"},
		&core.NumberField{Name: "image_size_bytes"},
		&core.NumberField{Name: "source_row"},
		&core.NumberField{Name: "date_start"},
		&core.NumberField{Name: "date_end"},
		&core.BoolField{Name: "is_circa"},
		&core.TextField{Name: "date_qualifier"},
		&core.TextField{Name: "timeframe_text"},
		&core.RelationField{Name: "current_location_id", CollectionId: constants.CollectionLocations, MinSelect: 0, MaxSelect: 1},
		&core.RelationField{Name: "art_period_id", CollectionId: "art_periods", MinSelect: 0, MaxSelect: 1},
		&core.TextField{Name: "source_url"},
		&core.TextField{Name: "source_path"},
		&core.TextField{Name: "source_comment"},
		&core.JSONField{Name: "colour_palette"},
		&core.JSONField{Name: "colour_signature"},
		&core.TextField{Name: "colour_profile_version"},
		&core.TextField{Name: "colour_image_hash"},
		&core.NumberField{Name: "year"},
	)

	saveRecordRecord(t, app, constants.CollectionArtists, "artistone000001", map[string]any{
		"name": "Synthetic Artist", "slug": "synthetic-artist", "published": true,
	})
	saveRecordRecord(t, app, constants.CollectionArtworks, "workone00000001", map[string]any{
		"title": "A Painting", "author": []string{"artistone000001"}, "published": true,
		"form": []string{}, "image": "painting.jpg", "image_width": 800, "image_size_bytes": 123456,
	})

	RegisterHandlers(app, environment)

	router, err := apis.NewRouter(app)
	if err != nil {
		t.Fatalf("create router: %v", err)
	}
	serveEvent := &core.ServeEvent{App: app, Router: router}
	if err := app.OnServe().Trigger(serveEvent, func(event *core.ServeEvent) error {
		return nil
	}); err != nil {
		t.Fatalf("trigger serve event: %v", err)
	}
	mux, err := serveEvent.Router.BuildMux()
	if err != nil {
		t.Fatalf("build mux: %v", err)
	}

	request := func(path string, htmx ...bool) *httptest.ResponseRecorder {
		recorder := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		if len(htmx) > 0 && htmx[0] {
			req.Header.Set("HX-Request", "true")
		}
		mux.ServeHTTP(recorder, req)
		return recorder
	}

	return app, request
}

func TestArtworkRouteRendersFullPageWithDefaultBasis(t *testing.T) {
	_, request := newArtworkRouteApp(t)

	recorder := request("/artists/synthetic-artist-artistone000001/a-painting-workone00000001")

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", recorder.Code)
	}
	body := recorder.Body.String()
	if !strings.Contains(body, "A Painting") {
		t.Error("expected artwork title in response")
	}
	if got := recorder.Header().Get("HX-Push-Url"); got != "/artists/synthetic-artist-artistone000001/a-painting-workone00000001" {
		t.Errorf("HX-Push-Url = %q, want canonical URL without basis", got)
	}
}

func TestArtworkRouteDescribesRecordWithCanonicalJSONLD(t *testing.T) {
	_, request := newArtworkRouteApp(t)

	const canonicalPath = "/artists/synthetic-artist-artistone000001/a-painting-workone00000001"
	recorder := request(canonicalPath)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", recorder.Code)
	}

	var record map[string]any
	var breadcrumbs map[string]any
	for _, block := range strings.Split(recorder.Body.String(), `<script type="application/ld+json">`)[1:] {
		body := block[:strings.Index(block, "</script>")]
		var document struct {
			Graph []map[string]any `json:"@graph"`
		}
		if err := json.Unmarshal([]byte(body), &document); err != nil {
			t.Fatalf("JSON-LD block is not JSON: %v\n%s", err, body)
		}
		for _, node := range document.Graph {
			switch node["@type"] {
			case "VisualArtwork":
				record = node
			case "BreadcrumbList":
				breadcrumbs = node
			}
		}
	}

	if record == nil {
		t.Fatal("artwork page must describe its record as VisualArtwork JSON-LD")
	}
	canonical := utils.AssetUrl(canonicalPath)
	if record["url"] != canonical || record["@id"] != canonical+"#primary" || record["name"] != "A Painting" {
		t.Errorf("VisualArtwork identity = %v %v %v, want canonical %q named A Painting", record["@id"], record["url"], record["name"], canonical)
	}
	creator, _ := record["creator"].(map[string]any)
	if creator["@id"] != utils.AssetUrl("/artists/synthetic-artist-artistone000001")+"#primary" {
		t.Errorf("creator = %v, want reference to the artist record", record["creator"])
	}
	if _, legacy := record["artist"]; legacy {
		t.Error("VisualArtwork must use creator, not the comics-specific artist property")
	}
	if breadcrumbs == nil || len(breadcrumbs["itemListElement"].([]any)) != 3 {
		t.Errorf("breadcrumbs = %v, want Artists, artist and artwork steps", breadcrumbs)
	}
}

func TestProcessArtworkPreservesCancelledRenderCause(t *testing.T) {
	app, _ := newArtworkRouteApp(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	req := httptest.NewRequest(http.MethodGet, "/artists/synthetic-artist-artistone000001/a-painting-workone00000001", nil).WithContext(ctx)
	req.SetPathValue("name", "synthetic-artist-artistone000001")
	req.SetPathValue("awid", "a-painting-workone00000001")
	event := &core.RequestEvent{Event: router.Event{Request: req, Response: httptest.NewRecorder()}}

	err := processArtwork(event, app, config.EnvironmentDevelopment)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("process artwork error = %v, want context.Canceled", err)
	}

	if _, ok := utils.ServerFailureFrom(event); ok {
		t.Fatal("artwork cancellation recorded a server fault")
	}
}

func TestArtworkRouteNeverRendersSourceClaimsAndKeepsFullFile(t *testing.T) {
	for _, environment := range []config.Environment{
		config.EnvironmentDevelopment,
		config.EnvironmentTest,
		config.EnvironmentStaging,
		config.EnvironmentProduction,
	} {
		t.Run(string(environment), func(t *testing.T) {
			app, request := newArtworkRouteAppWithEnvironment(t, environment)
			artwork, err := app.FindRecordById(constants.CollectionArtworks, "workone00000001")
			if err != nil {
				t.Fatalf("find artwork: %v", err)
			}

			for _, sourceURL := range []string{
				"html/a/artist/painting.html",
				"https://example.com/html/a/artist/painting.html",
			} {
				artwork.Set("source_url", sourceURL)
				if err := app.Save(artwork); err != nil {
					t.Fatalf("save artwork source URL: %v", err)
				}

				recorder := request("/artists/synthetic-artist-artistone000001/a-painting-workone00000001")
				if recorder.Code != http.StatusOK {
					t.Fatalf("status = %d, want 200", recorder.Code)
				}
				body := recorder.Body.String()
				recordSection := body
				if start := strings.Index(body, "<figure"); start >= 0 {
					recordSection = body[start:]
				}
				if end := strings.Index(recordSection, "</figure>"); end >= 0 {
					recordSection = recordSection[:end]
				}
				if strings.Contains(recordSection, "VIEW ORIGINAL AT WEB GALLERY OF ART") {
					t.Errorf("%s source URL must not render a public source claim", sourceURL)
				}
				if strings.Contains(strings.ToUpper(recordSection), "LICENCE") {
					t.Errorf("%s source URL must not render a public licence claim", sourceURL)
				}
				if strings.Contains(recordSection, sourceURL) {
					t.Errorf("%s source URL must not render in the artwork record", sourceURL)
				}
				if !strings.Contains(body, "DOWNLOAD THE FULL FILE") {
					t.Errorf("%s source URL must retain the full-file link", sourceURL)
				}
			}
		})
	}
}

func TestArtworkRouteRendersRecordIdentityDateAndEvidenceBackedFile(t *testing.T) {
	app, request := newArtworkRouteApp(t)
	saveRecordRecord(t, app, constants.CollectionLocations, "locationone0001", map[string]any{
		"name": "Mauritshuis, The Hague", "museum": true, "is_public": true,
	})
	artist, err := app.FindRecordById(constants.CollectionArtists, "artistone000001")
	if err != nil {
		t.Fatalf("find artist: %v", err)
	}
	artist.Set("filing_name", "Surname, Given")
	artist.Set("short_name", "Given")
	if err := app.Save(artist); err != nil {
		t.Fatalf("save artist identity: %v", err)
	}
	artwork, err := app.FindRecordById(constants.CollectionArtworks, "workone00000001")
	if err != nil {
		t.Fatalf("find artwork: %v", err)
	}
	artwork.Set("image_width", 1200)
	artwork.Set("image_height", 800)
	artwork.Set("image_size_bytes", 1_400_000)
	artwork.Set("date_start", 1900)
	artwork.Set("year", 1900)
	artwork.Set("current_location_id", "locationone0001")
	if err := app.Save(artwork); err != nil {
		t.Fatalf("save artwork evidence: %v", err)
	}

	recorder := request("/artists/synthetic-artist-artistone000001/a-painting-workone00000001")
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", recorder.Code)
	}
	body := recorder.Body.String()
	for _, expected := range []string{
		"Given",
		"Surname, Given · 1900",
		"1200 × 800 px · JPEG",
		"DOWNLOAD THE FULL FILE",
		"CURRENT LOCATION · Mauritshuis, The Hague",
	} {
		if !strings.Contains(body, expected) {
			t.Errorf("expected response to contain %q", expected)
		}
	}
	if strings.Contains(body, "Given, Surname") {
		t.Error("artwork route must not reconstruct the artist filing name")
	}
	if strings.Contains(body, "1.4 MB") {
		t.Error("artwork route must retain byte weight internally without displaying it")
	}
}

func TestArtworkRouteRendersCountedHoldingAndFullHTMXParity(t *testing.T) {
	app, request := newArtworkRouteApp(t)
	titles := []string{"Related Work A", "Related Work B", "Related Work C", "Related Work D", "Related Work E"}
	for i, id := range []string{"related00000001", "related00000002", "related00000003", "related00000004", "related00000005"} {
		saveRecordRecord(t, app, constants.CollectionArtworks, id, map[string]any{
			"title": titles[i], "author": []string{"artistone000001"}, "published": true,
			"form": []string{}, "image": "related.jpg", "date_start": 1900 + i,
		})
	}
	path := "/artists/synthetic-artist-artistone000001/a-painting-workone00000001"
	withoutMarkdown := request(path)
	if withoutMarkdown.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", withoutMarkdown.Code)
	}
	if strings.Contains(withoutMarkdown.Header().Get("Link"), `rel="alternate"`) || strings.Contains(withoutMarkdown.Body.String(), `rel="alternate" type="text/markdown"`) {
		t.Fatal("artwork response advertised an unavailable Markdown resource")
	}
	publishGeneratedMarkdownFixture(t, app, "agents/artworks/workone00000001.md", "https://gallery.example"+path, []string{path})

	full := request(path)
	fragment := request(path, true)
	if full.Code != http.StatusOK || fragment.Code != http.StatusOK {
		t.Fatalf("full/HTMX status = %d/%d, want 200/200", full.Code, fragment.Code)
	}
	if !strings.Contains(full.Body.String(), "FIND MORE 6 IN THE ARTWORK SEARCH") {
		t.Error("full response must expose the counted artist holding")
	}
	if !strings.Contains(full.Body.String(), `href="/artworks?artist=Synthetic+Artist"`) {
		t.Error("holding link must preserve the artist filter")
	}
	if !strings.Contains(fragment.Body.String(), "A Painting") || !strings.Contains(fragment.Body.String(), "FIND MORE 6 IN THE ARTWORK SEARCH") {
		t.Error("HTMX response must preserve the canonical artwork record and holding")
	}
	if got := fragment.Header().Get("HX-Push-Url"); got != "/artists/synthetic-artist-artistone000001/a-painting-workone00000001" {
		t.Errorf("HTMX HX-Push-Url = %q, want canonical artwork URL", got)
	}
	for name, recorder := range map[string]*httptest.ResponseRecorder{"full": full, "HTMX": fragment} {
		if got := recorder.Header().Get("Link"); !strings.Contains(got, "/agents/artworks/workone00000001.md") {
			t.Errorf("%s Link = %q, want Markdown alternate", name, got)
		}
		if !strings.Contains(recorder.Header().Get("Vary"), "Accept") {
			t.Errorf("%s Vary = %q, want Accept", name, recorder.Header().Get("Vary"))
		}
	}
	if !strings.Contains(full.Body.String(), `rel="alternate" type="text/markdown"`) || !strings.Contains(full.Body.String(), "/agents/artworks/workone00000001.md") {
		t.Error("full response should advertise the Markdown alternate in document metadata")
	}
}

func TestArtworkRoutePreservesNonDefaultBasis(t *testing.T) {
	_, request := newArtworkRouteApp(t)

	recorder := request("/artists/synthetic-artist-artistone000001/a-painting-workone00000001?basis=collection")

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", recorder.Code)
	}
	if got := recorder.Header().Get("HX-Push-Url"); got != "/artists/synthetic-artist-artistone000001/a-painting-workone00000001?basis=collection" {
		t.Errorf("HX-Push-Url = %q, want canonical URL with basis=collection", got)
	}
}

func TestArtworkRouteCanonicalisesInvalidBasis(t *testing.T) {
	_, request := newArtworkRouteApp(t)

	recorder := request("/artists/synthetic-artist-artistone000001/a-painting-workone00000001?basis=garbage")

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", recorder.Code)
	}
	if got := recorder.Header().Get("HX-Push-Url"); got != "/artists/synthetic-artist-artistone000001/a-painting-workone00000001" {
		t.Errorf("HX-Push-Url = %q, want canonical URL without basis (invalid input)", got)
	}
}

func TestArtworkRouteRedirectsPaletteBasis(t *testing.T) {
	_, request := newArtworkRouteApp(t)

	recorder := request("/artists/synthetic-artist-artistone000001/a-painting-workone00000001?basis=palette")

	if recorder.Code != http.StatusMovedPermanently {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusMovedPermanently)
	}
	if got := recorder.Header().Get("Location"); got != "/artists/synthetic-artist-artistone000001/a-painting-workone00000001" {
		t.Errorf("Location = %q, want canonical URL without palette basis", got)
	}
}

func TestArtworkRouteRejectsUnpublishedArtist(t *testing.T) {
	app, request := newArtworkRouteApp(t)
	saveRecordRecord(t, app, constants.CollectionArtists, "hiddenartist001", map[string]any{
		"name": "Hidden Artist", "slug": "hidden-artist", "published": false,
	})
	saveRecordRecord(t, app, constants.CollectionArtworks, "hiddenauthor001", map[string]any{
		"title": "Visible Work", "author": []string{"hiddenartist001"}, "published": true,
	})

	for _, target := range []string{
		"/artists/hidden-artist-hiddenartist001/visible-work-hiddenauthor001",
		"/artists/synthetic-artist-artistone000001/visible-work-hiddenauthor001",
	} {
		recorder := request(target)
		if recorder.Code != http.StatusNotFound || recorder.Header().Get("Location") != "" {
			t.Errorf("%s = %d to %q, want 404 (no published author)", target, recorder.Code, recorder.Header().Get("Location"))
		}
	}
}

func TestArtworkRouteRejectsUnpublishedArtwork(t *testing.T) {
	app, request := newArtworkRouteApp(t)
	saveRecordRecord(t, app, constants.CollectionArtworks, "hiddenwork00001", map[string]any{
		"title": "Hidden Work", "author": []string{"artistone000001"}, "published": false,
	})

	recorder := request("/artists/synthetic-artist-artistone000001/hidden-work-hiddenwork00001")
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404 (unpublished artwork)", recorder.Code)
	}
}

// TestArtworkRouteRedirectsFromAnotherArtist covers a work that was given to
// another artist: its address under the former artist leads to its current
// page, whether that artist is still published, hidden or gone.
func TestArtworkRouteRedirectsFromAnotherArtist(t *testing.T) {
	app, request := newArtworkRouteApp(t)
	saveRecordRecord(t, app, constants.CollectionArtists, "artisttwo000001", map[string]any{
		"name": "Other Artist", "slug": "other-artist", "published": true,
	})
	saveRecordRecord(t, app, constants.CollectionArtists, "hiddenartist001", map[string]any{
		"name": "Hidden Artist", "slug": "hidden-artist", "published": false,
	})
	saveRecordRecord(t, app, constants.CollectionArtworks, "otherwork000001", map[string]any{
		"title": "Other Work", "author": []string{"hiddenartist001", "artisttwo000001"}, "published": true,
	})
	saveRecordRecord(t, app, constants.CollectionArtworks, "hiddenwork00001", map[string]any{
		"title": "Hidden Work", "author": []string{"artisttwo000001"}, "published": false,
	})

	canonical := "/artists/other-artist-artisttwo000001/other-work-otherwork000001"
	for target, want := range map[string]string{
		"/artists/synthetic-artist-artistone000001/other-work-otherwork000001":                  canonical,
		"/artists/synthetic-artist-artistone000001/former-title-otherwork000001":                canonical,
		"/artists/hidden-artist-hiddenartist001/other-work-otherwork000001":                     canonical,
		"/artists/gone-artistgone00001/other-work-otherwork000001":                              canonical,
		"/artists/synthetic-artist-artistone000001/other-work-otherwork000001?basis=collection": canonical + "?basis=collection",
		"/artists/synthetic-artist-artistone000001/hidden-work-hiddenwork00001":                 "",
		"/artists/synthetic-artist-artistone000001/unknown-workunknown0001":                     "",
	} {
		wantStatus := http.StatusMovedPermanently
		if want == "" {
			wantStatus = http.StatusNotFound
		}
		recorder := request(target)
		if recorder.Code != wantStatus || recorder.Header().Get("Location") != want {
			t.Errorf("%s = %d to %q, want %d to %q", target, recorder.Code, recorder.Header().Get("Location"), wantStatus, want)
		}
	}
	if recorder := request(canonical); recorder.Code != http.StatusOK {
		t.Errorf("current address = %d, want 200", recorder.Code)
	}
}

// TestArtworkRouteCanonicalisesToTheStoredArtistSlug covers an artist whose
// stored slug was disambiguated because another artist's name normalises to
// the same slug. RecordPath serves the record, while a name-derived URL
// redirects to it.
func TestArtworkRouteCanonicalisesToTheStoredArtistSlug(t *testing.T) {
	app, request := newArtworkRouteApp(t)
	saveRecordRecord(t, app, constants.CollectionArtists, "artisttwo000002", map[string]any{
		"name": "Synthetic Artist", "slug": "synthetic-artist-artisttwo000002", "published": true,
	})
	saveRecordRecord(t, app, constants.CollectionArtworks, "worktwo00000002", map[string]any{
		"title": "Another Painting", "author": []string{"artisttwo000002"}, "published": true, "form": []string{},
	})
	artist, err := app.FindRecordById(constants.CollectionArtists, "artisttwo000002")
	if err != nil {
		t.Fatal(err)
	}
	artwork, err := app.FindRecordById(constants.CollectionArtworks, "worktwo00000002")
	if err != nil {
		t.Fatal(err)
	}

	canonical := artworks.RecordPath(artist, artwork)
	if want := "/artists/synthetic-artist-artisttwo000002-artisttwo000002/another-painting-worktwo00000002"; canonical != want {
		t.Fatalf("RecordPath() = %q, want %q", canonical, want)
	}
	if recorder := request(canonical); recorder.Code != http.StatusOK {
		t.Fatalf("canonical record status = %d, want 200", recorder.Code)
	}
	recorder := request("/artists/synthetic-artist-artisttwo000002/another-painting-worktwo00000002")
	if recorder.Code != http.StatusMovedPermanently || recorder.Header().Get("Location") != canonical {
		t.Fatalf("name-derived record = %d to %q, want 301 to %q", recorder.Code, recorder.Header().Get("Location"), canonical)
	}
}
