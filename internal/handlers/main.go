package handlers

import (
	"github.com/blackfyre/wga/internal/antiabuse"
	"github.com/blackfyre/wga/internal/config"
	contributorworkflow "github.com/blackfyre/wga/internal/contributors"
	"github.com/blackfyre/wga/internal/handlers/artists"
	"github.com/blackfyre/wga/internal/handlers/artworks"
	contributorhandlers "github.com/blackfyre/wga/internal/handlers/contributors"
	"github.com/blackfyre/wga/internal/handlers/diagnostics"
	"github.com/blackfyre/wga/internal/handlers/dual"
	"github.com/blackfyre/wga/internal/handlers/feedback"
	"github.com/blackfyre/wga/internal/handlers/glossary"
	"github.com/blackfyre/wga/internal/handlers/guestbook"
	"github.com/blackfyre/wga/internal/handlers/health"
	"github.com/blackfyre/wga/internal/handlers/inspire"
	itineraryhandlers "github.com/blackfyre/wga/internal/handlers/itineraries"
	"github.com/blackfyre/wga/internal/handlers/keyboard"
	"github.com/blackfyre/wga/internal/handlers/landing"
	"github.com/blackfyre/wga/internal/handlers/legacyaddresses"
	"github.com/blackfyre/wga/internal/handlers/licences"
	"github.com/blackfyre/wga/internal/handlers/music"
	"github.com/blackfyre/wga/internal/handlers/search"
	"github.com/blackfyre/wga/internal/handlers/static"
	"github.com/blackfyre/wga/internal/handlers/statistics"
	"github.com/blackfyre/wga/internal/handlers/studyboard"
	"github.com/blackfyre/wga/internal/handlers/timeline"
	"github.com/blackfyre/wga/internal/handlers/tours"

	"github.com/blackfyre/wga/internal/handlers/postcards"
	"github.com/blackfyre/wga/internal/observability"
	"github.com/blackfyre/wga/internal/requestprotection"
	"github.com/blackfyre/wga/internal/requesttrust"
	"github.com/pocketbase/pocketbase"
)

// RegisterHandlers registers all the handlers for the application.
// It takes a pointer to a PocketBase instance and initializes the cache.
// The cache is used to store frequently accessed data for faster access.
// The cache is automatically cleaned up every 30 minutes.
//
// It returns an error when an integration that must fail closed at startup
// (currently the visitor-itinerary anonymous-write surface) rejects its
// security policy.
func RegisterHandlers(app *pocketbase.PocketBase, environment config.Environment, captcha config.Captcha, postcardKeyring config.PostcardTokenKeyring, contributorReader contributorworkflow.Reader, captchaVerifier antiabuse.Verifier, itineraryPolicy itineraryhandlers.SecurityPolicy, authenticateOrigin requesttrust.OriginAuthenticator, clientIdentity requesttrust.Resolver, publicURL config.PublicURL, publicReadPolicy *requestprotection.Policy, browserTunnel *observability.BrowserTunnel) error {

	app.Logger().Debug("Registering route handlers...")
	if err := registerResponseCompression(app); err != nil {
		return err
	}
	registerFailureOnlyActivityLog(app)
	if err := registerProtectedReadMiddleware(app, environment, publicURL.String(), authenticateOrigin, clientIdentity, publicReadPolicy); err != nil {
		return err
	}
	registerMarkdownNegotiationMiddleware(app)
	registerPublicCatalogueCache(app)
	registerTrustedHeadMarkupMiddleware(app)

	feedback.RegisterHandlers(app, environment)
	glossary.RegisterHandlers(app)
	music.RegisterHandlers(app)
	guestbook.RegisterHandlers(app, clientIdentity)
	health.RegisterHandlers(app)
	keyboard.RegisterHandlers(app)
	artists.RegisterHandlers(app, environment)
	postcards.RegisterPostcardHandlers(app, captcha, postcardKeyring, captchaVerifier, clientIdentity)
	contributorhandlers.RegisterHandlers(app, contributorReader)
	static.RegisterHandlers(app)
	artworks.RegisterArtworksHandlers(app)
	inspire.RegisterHandlers(app)
	landing.RegisterHandlers(app)
	legacyaddresses.RegisterHandlers(app)
	licences.RegisterHandlers(app)
	search.RegisterHandlers(app)
	statistics.RegisterHandlers(app)
	studyboard.RegisterHandlers(app)
	tours.RegisterHandlers(app)
	dual.RegisterHandlers(app)
	timeline.RegisterHandlers(app)

	if err := itineraryhandlers.RegisterHandlers(app, itineraryPolicy); err != nil {
		return err
	}
	if err := diagnostics.RegisterHandlers(app, browserTunnel, publicURL.String(), clientIdentity); err != nil {
		return err
	}

	return nil
}
