package hooks

import (
	"net/http"

	"github.com/pocketbase/pocketbase/core"
)

// closedAccountVerificationHook stops verification mail for auth collections
// that do not allow sign-in (nil AuthRule). PocketBase has no collection
// setting for this. The response matches the one for an unknown address, so it
// does not reveal whether an account exists. Superusers can still send the mail.
func closedAccountVerificationHook(app core.App) {
	app.OnRecordRequestVerificationRequest().BindFunc(func(e *core.RecordRequestVerificationRequestEvent) error {
		if e.Collection.AuthRule != nil || e.HasSuperuserAuth() {
			return e.Next()
		}

		return e.NoContent(http.StatusNoContent)
	})
}
