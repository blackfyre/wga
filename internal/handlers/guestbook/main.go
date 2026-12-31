package guestbook

import (
	"bytes"
	"errors"
	"net/http"
	neturl "net/url"
	"strconv"
	"strings"
	"time"

	"github.com/blackfyre/wga/internal/assets/templ/pages"
	tmplUtils "github.com/blackfyre/wga/internal/assets/templ/utils"
	"github.com/blackfyre/wga/internal/constants"
	"github.com/blackfyre/wga/internal/errs"
	"github.com/blackfyre/wga/internal/logging"
	"github.com/blackfyre/wga/internal/requesttrust"
	"github.com/blackfyre/wga/internal/utils"
	"github.com/blackfyre/wga/internal/utils/url"
	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/core"
)

const (
	guestbookYearsCacheTTL = 10 * time.Minute
	guestbookPageSize      = 10
	// guestbookMaxEntries bounds the entries one response can carry.
	guestbookMaxEntries = 100

	yearAll = "all"
)

type filters struct {
	Query string
	Year  string
	// From and Show are the 1-based positions of the first and last requested
	// entries, newest first.
	From int
	Show int
}

// buildFilters parses the archive state. A missing or invalid year falls back
// to defaultYear; now bounds the years a visitor can ask for.
func buildFilters(c *core.RequestEvent, defaultYear string, now time.Time) filters {
	query := c.Request.URL.Query()
	show, err := strconv.Atoi(query.Get("show"))
	if err != nil || show < guestbookPageSize {
		show = guestbookPageSize
	}
	from, err := strconv.Atoi(query.Get("from"))
	if err != nil || from < 1 || from > show {
		from = 1
	}

	year := query.Get("year")
	if year != yearAll {
		parsedYear, err := strconv.Atoi(year)
		if err != nil || parsedYear < 1998 || parsedYear > now.UTC().Year() {
			year = defaultYear
		}
	}

	return filters{
		Query: strings.TrimSpace(query.Get("q")),
		Year:  year,
		From:  from,
		Show:  show,
	}
}

// window clamps the requested positions to the matching entries and returns the
// offset and number of entries to load, never more than guestbookMaxEntries. A
// longer range keeps its end, so continuing from it stays possible. With more
// set, only the last page is loaded, for a list that already shows the rest.
func (f *filters) window(scopeTotal int, more bool) (int, int) {
	if more {
		offset := min(f.Show-guestbookPageSize, scopeTotal)
		return offset, min(guestbookPageSize, scopeTotal-offset)
	}
	f.Show = min(f.Show, scopeTotal)
	f.From = max(1, min(f.From, f.Show), f.Show-guestbookMaxEntries+1)

	return f.From - 1, f.Show - f.From + 1
}

func (f filters) buildFilter() (string, dbx.Params) {
	return publicFilter(f)
}

func yearOptions(app core.App) ([]string, error) {
	return utils.GetOrLoadCachedValue(app, constants.CacheGuestbookYears, guestbookYearsCacheTTL, func() ([]string, error) {
		return (repository{app: app}).approvedYears()
	})
}

// openingYear is the year shown when the visitor chose none: the newest year
// with approved entries, or the whole archive when there is none.
func openingYear(years []string) string {
	if len(years) == 0 {
		return yearAll
	}

	return years[0]
}

func guestbookView(app core.App, c *core.RequestEvent, form pages.GuestbookFormView, more bool) (pages.GuestbookView, error) {
	years, err := yearOptions(app)
	if err != nil {
		return pages.GuestbookView{}, err
	}
	selected := buildFilters(c, openingYear(years), time.Now())
	repo := repository{app: app}

	total, scopeTotal, err := repo.publicCounts(selected)
	if err != nil {
		return pages.GuestbookView{}, err
	}
	offset, limit := selected.window(scopeTotal, more)
	entries, err := repo.publicEntries(selected, limit, offset)
	if err != nil {
		return pages.GuestbookView{}, err
	}

	return pages.GuestbookView{
		Total:        total,
		Query:        selected.Query,
		From:         selected.From,
		Offset:       offset,
		Shown:        offset + len(entries),
		ScopeTotal:   scopeTotal,
		SelectedYear: selected.Year,
		YearOptions:  years,
		Entries:      entries,
		Form:         form,
	}, nil
}

func renderGuestbook(app core.App, c *core.RequestEvent, status int, form pages.GuestbookFormView) error {
	more := utils.RequestTriggeredBy(c, pages.GuestbookMoreLinkID)
	view, err := guestbookView(app, c, form, more)
	if err != nil {
		return err
	}
	view.PreserveQuery = utils.RequestTriggeredBy(c, pages.GuestbookSearchFormID)

	fullURL := url.GenerateCurrentPageUrl(c)
	ctx := tmplUtils.DecorateContext(tmplUtils.ContextFromRequest(c.Request), tmplUtils.TitleKey, "Guestbook")
	ctx = tmplUtils.DecorateContext(ctx, tmplUtils.DescriptionKey, "Read approved notes from visitors or leave a moderated guestbook entry.")
	ctx = tmplUtils.DecorateContext(ctx, tmplUtils.CanonicalUrlKey, fullURL)

	var buff bytes.Buffer
	if more {
		err = pages.GuestbookMoreEntries(view).Render(ctx, &buff)
	} else if utils.IsHtmxRequest(c) && !utils.RequestsMainContentArea(c) {
		err = pages.GuestbookBlock(view).Render(ctx, &buff)
	} else {
		err = pages.GuestbookPage(view).Render(ctx, &buff)
	}
	if err != nil {
		return err
	}

	c.Response.Header().Set("HX-Push-Url", fullURL)
	return c.HTML(status, buff.String())
}

func EntriesHandler(app *pocketbase.PocketBase, c *core.RequestEvent) error {
	logger := logging.RequestLogger(app, c)
	form := pages.GuestbookFormView{Submitted: c.Request.URL.Query().Get("submitted") == "1"}
	if err := renderGuestbook(app, c, http.StatusOK, form); err != nil {
		logger.Error("Guestbook archive failed",
			"event", "guestbook.archive.failed",
			"outcome", "render_or_query_error",
			"error_type", logging.ErrorType(err),
			"error", logging.Redact(err),
		)
		return utils.ServerFaultError(c, utils.ServerFailure{Category: "server_fault", Cause: err})
	}

	return nil
}

// sameOriginRequest reports whether the request carries an explicit same-origin
// Origin or Referer header, or neither header at all. The no-header case
// preserves non-browser and no-JavaScript clients that never send either value.
func sameOriginRequest(r *http.Request) bool {
	if r == nil {
		return false
	}

	if origin := r.Header.Get("Origin"); origin != "" {
		return sameOriginReference(origin, r.Host, true)
	}

	if referer := r.Header.Get("Referer"); referer != "" {
		return sameOriginReference(referer, r.Host, false)
	}

	return true
}

// sameOriginReference validates a full reference URL against the request Host
// using URL hostname/port semantics, including default-port equivalence so
// that "example.com" and "example.com:443" compare equal.
func sameOriginReference(rawValue, requestHost string, requireHTTPScheme bool) bool {
	reference, err := neturl.Parse(rawValue)
	if err != nil {
		return false
	}
	if requireHTTPScheme && reference.Scheme != "http" && reference.Scheme != "https" {
		return false
	}

	defaultPort := ""
	switch reference.Scheme {
	case "http":
		defaultPort = "80"
	case "https":
		defaultPort = "443"
	}

	referenceHostname, referencePort, ok := authorityParts(reference, defaultPort)
	if !ok {
		return false
	}

	requestURL, err := neturl.Parse("//" + requestHost)
	if err != nil {
		return false
	}
	requestHostname, requestPort, ok := authorityParts(requestURL, defaultPort)
	if !ok {
		return false
	}

	return referenceHostname == requestHostname && referencePort == requestPort
}

// authorityParts reduces a parsed authority to a lower-cased hostname and an
// effective port, substituting the scheme's default port when none is present.
func authorityParts(u *neturl.URL, defaultPort string) (string, string, bool) {
	hostname := strings.ToLower(u.Hostname())
	if hostname == "" {
		return "", "", false
	}

	port := u.Port()
	if port == "" {
		port = defaultPort
	}

	return hostname, port, true
}

func storeEntryHandler(app core.App, c *core.RequestEvent, limiter *submissionRateLimiter, resolver requesttrust.Resolver) error {
	logger := logging.RequestLogger(app, c)

	if !sameOriginRequest(c.Request) {
		logger.Warn("Guestbook submission rejected",
			"event", "guestbook.submission.rejected",
			"outcome", "cross_origin",
		)
		return renderSubmissionFailure(app, c, http.StatusForbidden, submissionInput{}, submissionErrors{Form: "Check the form and try again."})
	}

	clientID, ok := "", false
	if resolver != nil {
		clientID, ok = resolver(c.Request)
	}
	if !ok || clientID == "" {
		logger.Warn("Guestbook submission rejected",
			"event", "guestbook.submission.rejected",
			"outcome", "missing_trusted_identity",
		)
		return renderSubmissionFailure(app, c, http.StatusBadRequest, submissionInput{}, submissionErrors{Form: "Check the form and try again."})
	}

	input := submissionInput{}
	if err := c.BindBody(&input); err != nil {
		logger.Warn("Guestbook submission rejected",
			"event", "guestbook.submission.rejected",
			"outcome", "invalid_payload",
			"error_type", logging.ErrorType(err),
			"error", logging.Redact(err),
		)
		return renderSubmissionFailure(app, c, http.StatusBadRequest, input, submissionErrors{Form: "Check the form and try again."})
	}

	prepared, validationErrors, err := prepareSubmission(input)
	if err != nil {
		if errors.Is(err, errs.ErrHoneypotTriggered) {
			logger.Warn("Guestbook submission rejected",
				"event", "guestbook.submission.rejected",
				"outcome", "honeypot",
			)
			return c.NoContent(http.StatusNoContent)
		}
		return utils.ServerFaultError(c, utils.ServerFailure{Category: "server_fault", Cause: err})
	}
	if validationErrors.any() {
		logger.Info("Guestbook submission rejected",
			"event", "guestbook.submission.rejected",
			"outcome", "validation",
		)
		return renderSubmissionFailure(app, c, http.StatusUnprocessableEntity, prepared, validationErrors)
	}

	if !limiter.allow(clientID) {
		logger.Warn("Guestbook submission rejected",
			"event", "guestbook.submission.rejected",
			"outcome", "rate_limited",
		)
		return renderSubmissionFailure(app, c, http.StatusTooManyRequests, prepared, submissionErrors{Form: "Too many notes were submitted from this connection. Please try again later."})
	}

	repo := repository{app: app}
	if err := repo.createUnreviewed(prepared, time.Now()); err != nil {
		logger.Error("Guestbook submission persistence failed",
			"event", "guestbook.submission.failed",
			"outcome", "persistence_error",
			"error_type", logging.ErrorType(err),
			"error", logging.Redact(err),
		)
		return renderSubmissionFailure(app, c, http.StatusInternalServerError, prepared, submissionErrors{Form: "The note could not be saved. Please try again later."})
	}

	logger.Info("Guestbook submission queued for review",
		"event", "guestbook.submission.queued",
		"outcome", guestbookStateUnreviewed,
	)

	if c.Request.Header.Get("HX-Request") != "true" {
		return c.Redirect(http.StatusSeeOther, "/guestbook?submitted=1")
	}

	return renderGuestbook(app, c, http.StatusOK, pages.GuestbookFormView{Submitted: true})
}

func renderSubmissionFailure(app core.App, c *core.RequestEvent, status int, input submissionInput, validationErrors submissionErrors) error {
	return renderGuestbook(app, c, status, pages.GuestbookFormView{
		Name:          input.Name,
		Location:      input.Location,
		Message:       input.Message,
		NameError:     validationErrors.Name,
		LocationError: validationErrors.Location,
		MessageError:  validationErrors.Message,
		FormError:     validationErrors.Form,
	})
}

func RegisterHandlers(app *pocketbase.PocketBase, resolver requesttrust.Resolver) {
	limiter := newSubmissionRateLimiter(time.Now)

	RegisterRedactionHook(app)

	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		group := se.Router.Group("/guestbook")
		group.GET("", func(c *core.RequestEvent) error {
			return EntriesHandler(app, c)
		})
		group.POST("/add", func(c *core.RequestEvent) error {
			return storeEntryHandler(app, c, limiter, resolver)
		})

		return se.Next()
	})
}
