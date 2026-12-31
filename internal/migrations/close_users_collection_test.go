package migrations

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/blackfyre/wga/internal/hooks"
	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"
)

const (
	closeUsersMigrationFile = "1798669241_close_users_collection.go"
	usersTestPassword       = "synthetic-password"
)

func TestUsersCollectionIsClosedOnFreshDatabase(t *testing.T) {
	app := newMigratedUsersApp(t)
	createUsersTestAccount(t, app, "existing@example.com")
	server := newUsersTestServer(t, app)

	assertUsersEndpointsClosed(t, app, server, "existing@example.com", "")
	assertSuperuserManagesUsers(t, app, server)
}

func TestUsersCollectionIsClosedOnMigratedDatabase(t *testing.T) {
	app := newMigratedUsersApp(t)

	// Return to the state of a database that predates the migration.
	if err := reopenUsersCollection(app); err != nil {
		t.Fatalf("reopen users collection: %v", err)
	}
	if _, err := app.DB().Delete(core.DefaultMigrationsTable, dbx.HashExp{"file": closeUsersMigrationFile}).Execute(); err != nil {
		t.Fatalf("clear migration history: %v", err)
	}
	server := newUsersTestServer(t, app)

	// The open collection proves that the requests below reach their endpoints.
	server.expect(t, http.MethodPost, "/records", usersTestAccountBody("visitor@example.com"), "", http.StatusOK)
	server.expect(t, http.MethodPost, "/request-verification", `{"email":"visitor@example.com"}`, "", http.StatusNoContent)
	select {
	case <-server.mail:
	case <-time.After(5 * time.Second):
		t.Fatal("expected the open collection to send verification mail")
	}

	// A second account, because PocketBase limits repeated mail per account.
	account := createUsersTestAccount(t, app, "existing@example.com")
	token, err := account.NewAuthToken()
	if err != nil {
		t.Fatalf("create auth token: %v", err)
	}
	server.expect(t, http.MethodPost, "/auth-refresh", "", token, http.StatusOK)
	confirmations := newUsersConfirmations(t, account)

	if err := app.RunAllMigrations(); err != nil {
		t.Fatalf("run migrations: %v", err)
	}

	users, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		t.Fatalf("find users collection: %v", err)
	}
	assertUsersCollectionClosed(t, users)
	assertUsersEndpointsClosed(t, app, server, "existing@example.com", token)
	for path, body := range confirmations {
		server.expect(t, http.MethodPost, path, body, "", http.StatusBadRequest)
	}
	assertSuperuserManagesUsers(t, app, server)

	for _, email := range []string{"visitor@example.com", "existing@example.com"} {
		if _, err := app.FindAuthRecordByEmail("users", email); err != nil {
			t.Errorf("expected account %s to be kept: %v", email, err)
		}
	}
}

func TestCloseUsersCollectionToleratesMissingCollection(t *testing.T) {
	app := newMigratedUsersApp(t)
	users, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		t.Fatalf("find users collection: %v", err)
	}
	if err := app.Delete(users); err != nil {
		t.Fatalf("delete users collection: %v", err)
	}
	if err := closeUsersCollection(app); err != nil {
		t.Fatalf("close missing users collection: %v", err)
	}
}

// No collection accepts anonymous record creation through the PocketBase API,
// and superusers are the only accounts that can sign in.
func TestCollectionsRejectAnonymousAccountsAndRecords(t *testing.T) {
	app := newMigratedUsersApp(t)
	collections, err := app.FindAllCollections()
	if err != nil {
		t.Fatalf("list collections: %v", err)
	}
	for _, collection := range collections {
		if collection.CreateRule != nil {
			t.Errorf("%s create rule = %q, want superusers only", collection.Name, *collection.CreateRule)
		}
		if collection.IsAuth() && collection.Name != core.CollectionNameSuperusers && collection.AuthRule != nil {
			t.Errorf("%s allows sign-in, want superusers only", collection.Name)
		}
	}
}

func newMigratedUsersApp(t *testing.T) *core.BaseApp {
	t.Helper()
	configureMigrations(t)
	app := newMigrationTestApp(t, t.TempDir())
	t.Cleanup(func() {
		if err := app.ClearBootstrap(); err != nil {
			t.Error(err)
		}
	})
	if err := app.RunAllMigrations(); err != nil {
		t.Fatalf("run migrations: %v", err)
	}

	return app
}

func createUsersTestAccount(t *testing.T, app core.App, email string) *core.Record {
	t.Helper()
	users, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		t.Fatalf("find users collection: %v", err)
	}
	account := core.NewRecord(users)
	account.SetEmail(email)
	account.SetPassword(usersTestPassword)
	if err := app.Save(account); err != nil {
		t.Fatalf("save account: %v", err)
	}

	return account
}

// newUsersConfirmations returns the request body for each confirmation endpoint,
// with a token that is valid when it is issued.
func newUsersConfirmations(t *testing.T, account *core.Record) map[string]string {
	t.Helper()
	reset, err := account.NewPasswordResetToken()
	if err != nil {
		t.Fatalf("create password reset token: %v", err)
	}
	verification, err := account.NewVerificationToken()
	if err != nil {
		t.Fatalf("create verification token: %v", err)
	}
	emailChange, err := account.NewEmailChangeToken("changed@example.com")
	if err != nil {
		t.Fatalf("create email change token: %v", err)
	}

	return map[string]string{
		"/confirm-password-reset": `{"token":"` + reset + `","password":"changed-password","passwordConfirm":"changed-password"}`,
		"/confirm-verification":   `{"token":"` + verification + `"}`,
		"/confirm-email-change":   `{"token":"` + emailChange + `","password":"` + usersTestPassword + `"}`,
	}
}

func usersTestAccountBody(email string) string {
	return `{"email":"` + email + `","password":"` + usersTestPassword + `","passwordConfirm":"` + usersTestPassword + `"}`
}

func assertUsersCollectionClosed(t *testing.T, users *core.Collection) {
	t.Helper()
	for name, rule := range map[string]*string{
		"list": users.ListRule, "view": users.ViewRule, "create": users.CreateRule,
		"update": users.UpdateRule, "delete": users.DeleteRule,
		"auth": users.AuthRule, "manage": users.ManageRule,
	} {
		if rule != nil {
			t.Errorf("users %s rule = %q, want superusers only", name, *rule)
		}
	}
	if users.PasswordAuth.Enabled || users.OAuth2.Enabled || users.OTP.Enabled || users.MFA.Enabled {
		t.Error("expected every users sign-in method to be disabled")
	}
}

// assertUsersEndpointsClosed sends anonymous requests, and requests with a token
// issued before the migration when one is given, to an existing account.
func assertUsersEndpointsClosed(t *testing.T, app core.App, server *usersTestServer, email, token string) {
	t.Helper()
	before, err := app.CountRecords("users")
	if err != nil {
		t.Fatalf("count accounts: %v", err)
	}
	account, err := app.FindAuthRecordByEmail("users", email)
	if err != nil {
		t.Fatalf("find account: %v", err)
	}
	emailBody := `{"email":"` + email + `"}`

	server.expect(t, http.MethodPost, "/records", usersTestAccountBody("new@example.com"), token, http.StatusForbidden)
	server.expectUpload(t, http.MethodPost, "/records", token, http.StatusForbidden)
	server.expectUpload(t, http.MethodPatch, "/records/"+account.Id, token, http.StatusForbidden)
	server.expect(t, http.MethodPost, "/auth-with-password", `{"identity":"`+email+`","password":"`+usersTestPassword+`"}`, "", http.StatusForbidden)
	server.expect(t, http.MethodPost, "/auth-refresh", "", token, http.StatusUnauthorized)
	server.expect(t, http.MethodPost, "/request-otp", emailBody, "", http.StatusForbidden)
	server.expect(t, http.MethodPost, "/request-password-reset", emailBody, "", http.StatusBadRequest)
	server.expect(t, http.MethodPost, "/request-email-change", `{"newEmail":"new@example.com"}`, token, http.StatusUnauthorized)
	server.expect(t, http.MethodPost, "/request-verification", emailBody, "", http.StatusNoContent)

	// PocketBase sends this mail in the background.
	select {
	case subject := <-server.mail:
		t.Errorf("unexpected mail %q", subject)
	case <-time.After(300 * time.Millisecond):
	}

	after, err := app.CountRecords("users")
	if err != nil {
		t.Fatalf("count accounts: %v", err)
	}
	if after != before {
		t.Errorf("accounts = %d, want %d", after, before)
	}
}

func assertSuperuserManagesUsers(t *testing.T, app core.App, server *usersTestServer) {
	t.Helper()
	superusers, err := app.FindCollectionByNameOrId(core.CollectionNameSuperusers)
	if err != nil {
		t.Fatalf("find superusers: %v", err)
	}
	superuser := core.NewRecord(superusers)
	superuser.SetEmail("admin@example.com")
	superuser.SetPassword(usersTestPassword)
	if err := app.Save(superuser); err != nil {
		t.Fatalf("save superuser: %v", err)
	}
	token, err := superuser.NewAuthToken()
	if err != nil {
		t.Fatalf("create superuser token: %v", err)
	}

	server.expectAt(t, http.MethodPost, "/api/collections/_superusers/auth-with-password",
		`{"identity":"admin@example.com","password":"`+usersTestPassword+`"}`, "", http.StatusOK)
	server.expect(t, http.MethodGet, "/records", "", token, http.StatusOK)
	server.expect(t, http.MethodPost, "/records", usersTestAccountBody("managed@example.com"), token, http.StatusOK)
}

type usersTestServer struct {
	url  string
	mail chan string
}

// newUsersTestServer listens on a loopback port with the application hooks and
// captures mail instead of delivering it.
func newUsersTestServer(t *testing.T, app *core.BaseApp) *usersTestServer {
	t.Helper()
	hooks.RegisterHooks(app)
	mail := make(chan string, 16)
	app.OnMailerSend().BindFunc(func(e *core.MailerEvent) error {
		mail <- e.Message.Subject
		return nil
	})
	router, err := apis.NewRouter(app)
	if err != nil {
		t.Fatalf("create router: %v", err)
	}
	mux, err := router.BuildMux()
	if err != nil {
		t.Fatalf("build router: %v", err)
	}
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	return &usersTestServer{url: server.URL, mail: mail}
}

func (s *usersTestServer) expect(t *testing.T, method, path, body, token string, want int) {
	t.Helper()
	s.expectAt(t, method, "/api/collections/users"+path, body, token, want)
}

func (s *usersTestServer) expectAt(t *testing.T, method, path, body, token string, want int) {
	t.Helper()
	request, err := http.NewRequest(method, s.url+path, strings.NewReader(body))
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	request.Header.Set("Content-Type", "application/json")
	s.send(t, request, token, want)
}

func (s *usersTestServer) expectUpload(t *testing.T, method, path, token string, want int) {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	for name, value := range map[string]string{
		"email": "upload@example.com", "password": usersTestPassword, "passwordConfirm": usersTestPassword,
	} {
		if err := form.WriteField(name, value); err != nil {
			t.Fatalf("write form field: %v", err)
		}
	}
	file, err := form.CreateFormFile("avatar", "avatar.gif")
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	if _, err := file.Write([]byte("GIF89a")); err != nil {
		t.Fatalf("write form file: %v", err)
	}
	if err := form.Close(); err != nil {
		t.Fatalf("close form: %v", err)
	}
	request, err := http.NewRequest(method, s.url+"/api/collections/users"+path, &body)
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	request.Header.Set("Content-Type", form.FormDataContentType())
	s.send(t, request, token, want)
}

func (s *usersTestServer) send(t *testing.T, request *http.Request, token string, want int) {
	t.Helper()
	if token != "" {
		request.Header.Set("Authorization", token)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("%s %s: %v", request.Method, request.URL.Path, err)
	}
	if err := response.Body.Close(); err != nil {
		t.Fatalf("close response: %v", err)
	}
	if response.StatusCode != want {
		t.Errorf("%s %s status = %d, want %d", request.Method, request.URL.Path, response.StatusCode, want)
	}
}
