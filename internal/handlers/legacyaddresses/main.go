// Package legacyaddresses serves permanent redirects from the addresses of the
// original Web Gallery of Art.
package legacyaddresses

import (
	"errors"
	"net/http"
	"net/url"
	"strings"

	workflow "github.com/blackfyre/wga/internal/legacyaddresses"
	"github.com/blackfyre/wga/internal/logging"
	"github.com/blackfyre/wga/internal/utils"
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/core"
)

// RegisterHandlers registers the old artwork and artist address families and
// the frame page that carried an old pathname as its query.
func RegisterHandlers(app *pocketbase.PocketBase) {
	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		for _, route := range []string{"/html/{path...}", "/htmlf/{path...}", "/bio/{path...}"} {
			se.Router.GET(route, func(event *core.RequestEvent) error {
				return redirect(app, event, event.Request.URL.Path)
			})
		}
		se.Router.GET("/frames-e.html", func(event *core.RequestEvent) error {
			return redirect(app, event, framePath(event.Request.URL.RawQuery))
		})
		return se.Next()
	})
}

func redirect(app *pocketbase.PocketBase, event *core.RequestEvent, legacyPath string) error {
	destination, err := workflow.Resolve(app, legacyPath)
	if err == nil {
		return event.Redirect(http.StatusMovedPermanently, destination)
	}
	if !errors.Is(err, workflow.ErrNotFound) {
		logging.RequestLogger(app, event).Error("Resolve old address", "error", err)
		return utils.ServerFaultError(event, utils.ServerFailure{Category: "server_fault", Cause: err})
	}
	return utils.NotFoundError(event)
}

// framePath returns the old pathname in a frame address such as
// /frames-e.html?/html/a/aachen/adonis.html. Sharing services append their own
// parameters after "&" and may close the bare pathname with "=". No old pathname
// contains either character.
func framePath(rawQuery string) string {
	value, _, _ := strings.Cut(rawQuery, "&")
	path, err := url.PathUnescape(strings.TrimSuffix(value, "="))
	if err != nil {
		return ""
	}
	return path
}
