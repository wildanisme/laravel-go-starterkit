package feature_test

import (
	"go.laravel.com/db"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/tests"
)

func TestTheForgotPasswordPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/administrator/forgot-password").AssertOK().AssertInertia("auth/ForgotPassword")
}

func TestUsersCanRequestAResetLink(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)

	client.Post("/administrator/forgot-password", url.Values{"email": {user.Email}}).
		AssertRedirect("/").
		AssertFlash("status", "If that email has an account, we've sent it a password reset link.")

	if sent := emails.Queued[auth.ResetPasswordEmail](); len(sent) != 1 || !sent[0].HasTo(user.Email) {
		t.Fatalf("expected one reset email to %s, got %d", user.Email, len(sent))
	}
}

func TestUnknownEmailsGetTheSameAnswerAndNoEmail(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	client.Post("/administrator/forgot-password", url.Values{"email": {"nobody@example.com"}}).
		AssertRedirect("/").
		AssertFlash("status", "If that email has an account, we've sent it a password reset link.")

	emails.AssertNothingSent()
}

func requestResetToken(t *testing.T, client *laraveltest.Client, emails *mailtest.Fake, email string) string {
	t.Helper()

	client.Post("/administrator/forgot-password", url.Values{"email": {email}}).AssertRedirect("/")

	sent := emails.Queued[auth.ResetPasswordEmail]()
	if len(sent) == 0 {
		t.Fatal("expected a reset email")
	}
	link, err := url.Parse(sent[len(sent)-1].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}

	return strings.TrimPrefix(link.Path, "/administrator/reset-password/")
}

func TestTheResetPageShowsTheFormForAValidLink(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	token := requestResetToken(t, client, emails, user.Email)

	client.Get("/administrator/reset-password/"+token+"?email="+url.QueryEscape(user.Email)).
		AssertOK().
		AssertInertia("auth/ResetPassword").
		AssertProp("email", user.Email)
}

func TestTheResetPageExplainsAnExpiredLink(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Get("/administrator/reset-password/not-a-token?email=" + url.QueryEscape(user.Email)).
		AssertOK().
		AssertInertia("auth/ResetLinkExpired")
}

func TestUsersCanResetTheirPassword(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	token := requestResetToken(t, client, emails, user.Email)

	client.Post("/administrator/reset-password", url.Values{
		"token":                 {token},
		"email":                 {user.Email},
		"password":              {"brand-new-password"},
		"password_confirmation": {"brand-new-password"},
	}).AssertRedirect("/administrator/login")
	client.AssertDatabaseHas("audit_logs", db.Values{"event": "password-reset", "auditable_id": user.ID, "user_id": user.ID})

	client.Post("/administrator/login", url.Values{"email": {user.Email}, "password": {"brand-new-password"}}).
		AssertRedirect("/administrator/dashboard")
}

func TestAnInvalidTokenCannotResetThePassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/administrator/reset-password", url.Values{
		"token":                 {"forged"},
		"email":                 {user.Email},
		"password":              {"brand-new-password"},
		"password_confirmation": {"brand-new-password"},
	}).AssertInvalid("email")
}
