package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/tests"
)

func TestTheLoginPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/administrator/login").AssertOK().AssertInertia("auth/Login")
}

func TestGuestsAreSentToTheLoginPage(t *testing.T) {
	client := tests.New(t)

	client.Get("/administrator/dashboard").AssertRedirect("/administrator/login")
}

func TestUsersCanLogIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/administrator/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/administrator/dashboard").
		AssertAuthenticatedAs(&user)

	client.AssertDatabaseHas("audit_logs", db.Values{"event": "login", "user_id": user.ID})
}

func TestLoginsAreAuditedWithTheClientsAddress(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/administrator/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertRedirect("/administrator/dashboard")

	logs := auditLogsFor(t, client, "users", user.ID)
	login := logs[len(logs)-1]
	if login.IPAddress == nil || *login.IPAddress == "" {
		t.Errorf("expected the login to record an IP address, got %+v", login)
	}
}

func TestEmailsAreMatchedCaseInsensitively(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/administrator/login", url.Values{"email": {"  " + upper(user.Email)}, "password": {"password"}}).
		AssertRedirect("/administrator/dashboard")
}

func TestUsersCannotLogInWithTheWrongPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/administrator/login", url.Values{"email": {user.Email}, "password": {"wrong-password"}}).
		AssertInvalid("email").
		AssertGuest()
}

func TestRememberedUsersGetACookie(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/administrator/login", url.Values{"email": {user.Email}, "password": {"password"}, "remember": {"1"}}).
		AssertCookiePresent("remember_web")
}

func TestSignedInUsersSkipTheLoginPage(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/administrator/login").AssertRedirect("/administrator/dashboard")
}

func upper(s string) string {
	return strings.ToUpper(s)
}

func TestRepeatedFailedLoginsAreThrottled(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	for range 5 {
		client.Post("/administrator/login", url.Values{"email": {user.Email}, "password": {"wrong-password"}}).AssertInvalid("email")
	}

	client.Post("/administrator/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertInvalid("email").
		AssertGuest()
}

func TestInactiveUsersCannotLogIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Inactive))

	client.Post("/administrator/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertInvalidMessage("email", "This account has been deactivated.").
		AssertGuest()
}

func TestTrashedUsersCannotLogIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	if err := actions.SoftDelete(client.Context(), &user); err != nil {
		t.Fatal(err)
	}

	client.Post("/administrator/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertInvalid("email").
		AssertGuest()
}

func TestDeactivatingAUserSignsThemOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/administrator/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertRedirect("/administrator/dashboard")
	client.Get("/administrator/dashboard").AssertOK()

	if err := model.Update(client.Context(), &user, db.Values{"is_active": false}); err != nil {
		t.Fatal(err)
	}

	client.Get("/administrator/dashboard").AssertRedirect("/administrator/login")
}
