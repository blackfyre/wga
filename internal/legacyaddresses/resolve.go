// Package legacyaddresses resolves addresses of the original Web Gallery of
// Art to the canonical addresses of published records.
package legacyaddresses

import (
	"database/sql"
	"errors"
	"fmt"
	"regexp"

	"github.com/blackfyre/wga/internal/artworks"
	"github.com/blackfyre/wga/internal/constants"
	"github.com/blackfyre/wga/internal/repositories"
	"github.com/blackfyre/wga/internal/utils"
	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
)

// ErrNotFound reports an old address without an exact, published destination.
var ErrNotFound = errors.New("old address has no published destination")

// destinationPattern captures the artist and optional artwork identifier that
// end each segment of a producer destination.
var destinationPattern = regexp.MustCompile(`^/artists/(?:[^/]*-)?([a-z0-9]{15})(?:/(?:[^/]*-)?([a-z0-9]{15}))?$`)

// Resolve returns the canonical application address for an old pathname. The
// stored destination only identifies the records: the returned address is built
// from the published records, so stored or requested text never becomes a
// redirect location.
func Resolve(app core.App, legacyPath string) (string, error) {
	mapping, err := app.FindFirstRecordByData(constants.CollectionURLMappings, "legacy_path", legacyPath)
	if err != nil {
		return "", lookupError("mapping", err)
	}
	identifiers := destinationPattern.FindStringSubmatch(mapping.GetString("destination_url"))
	if identifiers == nil {
		return "", ErrNotFound
	}

	artists := repositories.NewArtistRecordRepository(app)
	if identifiers[2] == "" {
		artist, err := artists.FindPublishedArtist(identifiers[1])
		if err != nil {
			return "", lookupError("artist", err)
		}
		return "/artists/" + utils.GenerateArtistSlug(artist), nil
	}

	artwork, err := app.FindRecordById(constants.CollectionArtworks, identifiers[2], func(q *dbx.SelectQuery) error {
		q.AndWhere(dbx.NewExp("published = true"))
		return nil
	})
	if err != nil {
		return "", lookupError("artwork", err)
	}
	artist, err := artists.FindPublishedAuthor(artwork, identifiers[1])
	if err != nil {
		return "", lookupError("artwork author", err)
	}

	return artworks.RecordPath(artist, artwork), nil
}

func lookupError(subject string, err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}

	return fmt.Errorf("find old-address %s: %w", subject, err)
}
