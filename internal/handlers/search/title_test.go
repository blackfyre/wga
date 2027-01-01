package search

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/router"
)

func TestSearchTitle(t *testing.T) {
	for _, test := range []struct {
		term string
		want string
	}{
		{term: "", want: "Search"},
		{term: "giotto", want: "“giotto” · Search"},
	} {
		if got := searchTitle(test.term); got != test.want {
			t.Errorf("searchTitle(%q) = %q, want %q", test.term, got, test.want)
		}
	}
}

func renderSearchForTitle(t *testing.T, target string, htmx bool) string {
	t.Helper()
	app := newSearchTestApp(t)
	request := httptest.NewRequest(http.MethodGet, target, nil)
	if htmx {
		request.Header.Set("HX-Request", "true")
	}
	recorder := httptest.NewRecorder()
	event := &core.RequestEvent{Event: router.Event{Request: request, Response: recorder}}
	if err := render(app, event); err != nil {
		t.Fatalf("render(%s) error = %v", target, err)
	}
	return recorder.Body.String()
}

func TestSearchResultsFragmentStartsWithRootTitle(t *testing.T) {
	body := renderSearchForTitle(t, "/search/results?q=giotto", true)

	if want := "<title>“giotto” · Search - WGA</title>"; !strings.HasPrefix(strings.TrimSpace(body), want) {
		t.Fatalf("fragment does not start with %q:\n%.300s", want, body)
	}
	if count := strings.Count(body, "<title>"); count != 1 {
		t.Fatalf("fragment has %d <title> elements, want 1", count)
	}
}

func TestSearchFullPageTitles(t *testing.T) {
	for _, test := range []struct {
		target string
		want   string
	}{
		{target: "/search", want: "<title>Search - WGA"},
		{target: "/search?q=giotto", want: "<title>“giotto” · Search - WGA"},
	} {
		body := renderSearchForTitle(t, test.target, false)
		head, _, _ := strings.Cut(body, "</head>")
		if !strings.Contains(head, test.want) {
			t.Errorf("%s head missing %q", test.target, test.want)
		}
		if count := strings.Count(body, "<title>"); count != 1 {
			t.Errorf("%s has %d <title> elements, want 1", test.target, count)
		}
	}
}

// The heading outside the results names the same search as the fragment, and the
// field is not part of the response, so the swap cannot disturb typing.
func TestSearchResultsFragmentUpdatesHeadingOutOfBand(t *testing.T) {
	fragment := renderSearchForTitle(t, "/search/results?q=giotto", true)
	_, heading, found := strings.Cut(fragment, `<h1 id="global-search-heading"`)
	heading, _, _ = strings.Cut(heading, "</h1>")
	if !found || !strings.Contains(heading, `hx-swap-oob="true"`) || !strings.Contains(heading, "Results for &#34;giotto&#34;") {
		t.Fatalf("fragment heading is not an out-of-band heading for giotto: %q", heading)
	}
	if strings.Contains(fragment, "data-text-search") {
		t.Fatal("fragment contains the search field")
	}
	if page := renderSearchForTitle(t, "/search?q=giotto", false); strings.Contains(page, "hx-swap-oob") {
		t.Fatal("full page heading is marked out of band")
	}
}

func TestSearchResultsPushOnlyANewAddress(t *testing.T) {
	app := newSearchTestApp(t)
	for _, test := range []struct {
		name    string
		target  string
		current string
		want    string
	}{
		{name: "new search", target: "/search/results?q=van+Gogh+%26+co", current: "http://localhost/search?q=van", want: "/search?q=van+Gogh+%26+co"},
		{name: "cleared search", target: "/search/results?q=", current: "http://localhost/search?q=van", want: "/search"},
		{name: "first search", target: "/search/results?q=van", current: "http://localhost/search", want: "/search?q=van"},
		{name: "repeated search", target: "/search/results?q=van", current: "http://localhost/search?q=van"},
		{name: "added space", target: "/search/results?q=van+", current: "http://localhost/search?q=van"},
		{name: "no browser address", target: "/search/results?q=van", want: "/search?q=van"},
	} {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, test.target, nil)
			request.Header.Set("HX-Request", "true")
			request.Header.Set("HX-Current-URL", test.current)
			recorder := httptest.NewRecorder()
			event := &core.RequestEvent{Event: router.Event{Request: request, Response: recorder}}
			if err := render(app, event); err != nil {
				t.Fatalf("render(%s) error = %v", test.target, err)
			}
			if got := recorder.Header().Get("HX-Push-Url"); got != test.want {
				t.Errorf("HX-Push-Url = %q, want %q", got, test.want)
			}
		})
	}
}

// The page body defaults hx-select to #mc-area, which the results fragment does
// not contain. The debounced form must opt out so the swap keeps its target.
func TestSearchFormSwapDoesNotInheritPageSelect(t *testing.T) {
	page := renderSearchForTitle(t, "/search?q=giotto", false)
	if want := `hx-get="/search/results" hx-target="#global-search-results" hx-swap="outerHTML" hx-select="unset"`; !strings.Contains(page, want) {
		t.Fatalf("search form missing %q", want)
	}

	fragment := renderSearchForTitle(t, "/search/results?q=giotto", true)
	if strings.Contains(fragment, `id="mc-area"`) {
		t.Fatal("results fragment unexpectedly contains #mc-area")
	}
	if !strings.Contains(fragment, `<div id="global-search-results"`) {
		t.Fatal("results fragment missing its #global-search-results swap root")
	}
}
