package migrations

import (
	"errors"

	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

// This migration shares the 1784808002 bootstrap timestamp with the synthetic
// seed migration. Its filename sorts before "seed_synthetic_data" so the
// collection exists before seed.Import records the producer's mappings.
func init() {
	m.Register(addURLMappings, func(core.App) error {
		return errors.New("imported old-address mappings cannot be rolled back safely")
	})
}

// addURLMappings creates the collection that maps old Web Gallery of Art
// pathnames to application addresses. It carries no API rules, so only
// superusers can read it.
func addURLMappings(app core.App) error {
	collection := core.NewBaseCollection("Url_mappings")
	collection.Id = "url_mappings"
	collection.MarkAsNew()
	collection.Fields.Add(
		textField("legacy_path", true, true),
		textField("destination_url", true, false),
	)
	collection.Indexes = appendIndex(collection.Indexes,
		"CREATE UNIQUE INDEX `pbx_url_mappings_legacy_path` ON `Url_mappings` (`legacy_path`)",
	)

	return app.Save(collection)
}
