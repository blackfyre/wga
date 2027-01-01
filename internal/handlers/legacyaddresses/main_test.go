package legacyaddresses

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/blackfyre/wga/internal/constants"
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"
)

const (
	artistID           = "artistone000001"
	hiddenArtistID     = "artisthidden001"
	workID             = "workone00000001"
	hiddenWorkID       = "workhidden00001"
	hiddenAuthorWorkID = "workhidden00002"
	artistAddress      = "/artists/jan-steen-" + artistID
	workAddress        = artistAddress + "/current-title-" + workID
)

func TestOldAddressesRedirectOnlyToPublishedRecords(t *testing.T) {
	request := newLegacyAddressApp(t, map[string]string{
		"/html/s/steen/work.html":          "/artists/former-name-" + artistID + "/former-title-" + workID,
		"/html/s/steen/index.html":         artistAddress,
		"/bio/s/steen/biograph.html":       artistAddress,
		"/htmlf/steen/biograph.html":       artistAddress,
		"/html/s/steen/untitled.html":      artistAddress + "/-" + workID,
		"/html/s/steen/hidden.html":        artistAddress + "/hidden-" + hiddenWorkID,
		"/html/s/steen/missing.html":       artistAddress + "/missing-workmissing0001",
		"/html/h/hidden/index.html":        "/artists/hidden-" + hiddenArtistID,
		"/html/s/steen/other.html":         "/artists/other-artistother0001/current-title-" + workID,
		"/html/s/steen/hidden-author.html": artistAddress + "/title-" + hiddenAuthorWorkID,
		"/html/x/absolute.html":            "https://example.com" + artistAddress,
		"/html/x/protocol.html":            "//example.com" + artistAddress,
		"/html/x/traversal.html":           artistAddress + "/../" + workID,
		"/tours/gothic/title.html":         "/tours/gothic/1",
		"/html/x/tour-destination.html":    "/tours/gothic/1",
	})

	for target, want := range map[string]string{
		"/html/s/steen/work.html":                                      workAddress,
		"/html/s/steen/work.html?utm_source=x":                         workAddress,
		"/html/s/steen/untitled.html":                                  workAddress,
		"/html/s/steen/index.html":                                     artistAddress,
		"/bio/s/steen/biograph.html":                                   artistAddress,
		"/htmlf/steen/biograph.html":                                   artistAddress,
		"/frames-e.html?/html/s/steen/work.html":                       workAddress,
		"/frames-e.html?%2Fhtml%2Fs%2Fsteen%2Fwork.html":               workAddress,
		"/frames-e.html?/html/s/steen/work.html&fbclid=abc":            workAddress,
		"/frames-e.html?%2Fhtml%2Fs%2Fsteen%2Fwork.html=&utm_source=x": workAddress,
		"/frames-e.html?/bio/s/steen/biograph.html":                    artistAddress,
		"/html/s/steen/hidden.html":                                    "",
		"/html/s/steen/missing.html":                                   "",
		"/html/h/hidden/index.html":                                    "",
		"/html/s/steen/other.html":                                     workAddress,
		"/html/s/steen/hidden-author.html":                             "",
		"/html/x/absolute.html":                                        "",
		"/html/x/protocol.html":                                        "",
		"/html/x/traversal.html":                                       "",
		"/html/x/tour-destination.html":                                "",
		"/html/s/steen/Work.html":                                      "",
		"/html/s/steen/unknown.html":                                   "",
		"/html/":                                                       "",
		"/frames-e.html":                                               "",
		"/frames-e.html?%zz":                                           "",
		"/frames-e.html?https://example.com/":                          "",
		"/frames-e.html?//example.com/html/s/steen/work.html":          "",
		"/frames-e.html?page=/html/s/steen/work.html":                  "",
		"/frames-e.html?https://www.wga.hu/html/s/steen/work.html":     "",
	} {
		t.Run(target, func(t *testing.T) {
			recorder := request(target)
			wantStatus := http.StatusMovedPermanently
			if want == "" {
				wantStatus = http.StatusNotFound
			}
			if recorder.Code != wantStatus || recorder.Header().Get("Location") != want {
				t.Fatalf("response = %d to %q, want %d to %q", recorder.Code, recorder.Header().Get("Location"), wantStatus, want)
			}
		})
	}
}

// newLegacyAddressApp builds an app with one published and one unpublished
// artist and artwork, and the given old-address mappings.
func newLegacyAddressApp(t *testing.T, mappings map[string]string) func(string) *httptest.ResponseRecorder {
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

	saveCollection(t, app, constants.CollectionArtists,
		&core.TextField{Name: "name"}, &core.TextField{Name: "filing_name"}, &core.TextField{Name: "short_name"},
		&core.TextField{Name: "slug"}, &core.BoolField{Name: "published"})
	saveCollection(t, app, constants.CollectionArtworks,
		&core.TextField{Name: "title"}, &core.BoolField{Name: "published"},
		&core.RelationField{Name: "author", CollectionId: constants.CollectionArtists, MaxSelect: 10},
		&core.RelationField{Name: "primary_author", CollectionId: constants.CollectionArtists, MaxSelect: 1},
		&core.RelationField{Name: "co_authors", CollectionId: constants.CollectionArtists, MaxSelect: 10})
	saveCollection(t, app, constants.CollectionURLMappings,
		&core.TextField{Name: "legacy_path"}, &core.TextField{Name: "destination_url"})

	for id, published := range map[string]bool{artistID: true, "artistother0001": true, hiddenArtistID: false} {
		saveRecord(t, app, constants.CollectionArtists, map[string]any{
			"id": id, "name": "Jan Steen", "filing_name": "STEEN, Jan", "short_name": "Jan Steen", "slug": "jan-steen", "published": published,
		})
	}
	saveRecord(t, app, constants.CollectionArtworks, map[string]any{
		"id": workID, "title": "Current Title", "author": []string{artistID}, "primary_author": artistID, "published": true,
	})
	saveRecord(t, app, constants.CollectionArtworks, map[string]any{
		"id": hiddenWorkID, "title": "Hidden", "author": []string{artistID}, "primary_author": artistID, "published": false,
	})
	saveRecord(t, app, constants.CollectionArtworks, map[string]any{
		"id": hiddenAuthorWorkID, "title": "Title", "author": []string{hiddenArtistID}, "primary_author": hiddenArtistID, "published": true,
	})
	for legacyPath, destination := range mappings {
		saveRecord(t, app, constants.CollectionURLMappings, map[string]any{"legacy_path": legacyPath, "destination_url": destination})
	}

	RegisterHandlers(app)
	router, err := apis.NewRouter(app)
	if err != nil {
		t.Fatalf("new router: %v", err)
	}
	if err := app.OnServe().Trigger(&core.ServeEvent{App: app, Router: router}); err != nil {
		t.Fatalf("register routes: %v", err)
	}
	mux, err := router.BuildMux()
	if err != nil {
		t.Fatalf("build mux: %v", err)
	}

	return func(target string) *httptest.ResponseRecorder {
		recorder := httptest.NewRecorder()
		mux.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, target, nil))
		return recorder
	}
}

func saveCollection(t *testing.T, app core.App, id string, fields ...core.Field) {
	t.Helper()
	collection := core.NewBaseCollection(id)
	collection.Id = id
	collection.MarkAsNew()
	collection.Fields.Add(fields...)
	if err := app.Save(collection); err != nil {
		t.Fatalf("save %s collection: %v", id, err)
	}
}

func saveRecord(t *testing.T, app core.App, collectionID string, values map[string]any) {
	t.Helper()
	collection, err := app.FindCollectionByNameOrId(collectionID)
	if err != nil {
		t.Fatalf("find %s collection: %v", collectionID, err)
	}
	record := core.NewRecord(collection)
	record.Load(values)
	if err := app.Save(record); err != nil {
		t.Fatalf("save %s record: %v", collectionID, err)
	}
}
