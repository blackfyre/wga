package migrations

import (
	"database/sql"
	"errors"

	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
	"github.com/pocketbase/pocketbase/tools/security"
	"github.com/pocketbase/pocketbase/tools/types"
)

// defaultUsersCollectionID identifies the account collection that PocketBase
// creates in every new database. WGA has no visitor accounts.
const defaultUsersCollectionID = "_pb_users_auth_"

func init() {
	m.Register(closeUsersCollection, reopenUsersCollection)
}

// closeUsersCollection limits the unused users collection to superusers and
// disables every sign-in method. Existing accounts are kept.
func closeUsersCollection(app core.App) error {
	users, err := app.FindCollectionByNameOrId(defaultUsersCollectionID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}

	users.ListRule = nil
	users.ViewRule = nil
	users.CreateRule = nil
	users.UpdateRule = nil
	users.DeleteRule = nil
	users.ManageRule = nil
	users.AuthRule = nil
	users.PasswordAuth.Enabled = false
	users.OAuth2.Enabled = false
	users.OTP.Enabled = false
	users.MFA.Enabled = false
	// PocketBase does not revoke issued tokens when an empty auth rule becomes
	// nil, and confirmation links stay valid regardless of the rules, so replace
	// every signing secret explicitly.
	for _, token := range []*core.TokenConfig{
		&users.AuthToken,
		&users.PasswordResetToken,
		&users.EmailChangeToken,
		&users.VerificationToken,
		&users.FileToken,
	} {
		token.Secret = security.RandomString(50)
	}

	return app.Save(users)
}

// reopenUsersCollection restores the PocketBase default rules and password
// sign-in. Tokens revoked by closeUsersCollection stay revoked.
func reopenUsersCollection(app core.App) error {
	users, err := app.FindCollectionByNameOrId(defaultUsersCollectionID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}

	const ownerRule = "id = @request.auth.id"
	users.ListRule = types.Pointer(ownerRule)
	users.ViewRule = types.Pointer(ownerRule)
	users.CreateRule = types.Pointer("")
	users.UpdateRule = types.Pointer(ownerRule)
	users.DeleteRule = types.Pointer(ownerRule)
	users.AuthRule = types.Pointer("")
	users.PasswordAuth.Enabled = true

	return app.Save(users)
}
