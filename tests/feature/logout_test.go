package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func TestUsersCanLogOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertRedirect("/dashboard")

	client.Delete("/logout").AssertRedirect("/").AssertGuest()
	client.Get("/dashboard").AssertRedirect("/login")
	client.AssertDatabaseHas("audit_logs", db.Values{"event": "logout", "user_id": user.ID})
}

func TestGuestsCannotLogOut(t *testing.T) {
	client := tests.New(t)

	client.Delete("/logout").AssertRedirect("/login")
}

func TestASuccessfulLoginResetsTheThrottle(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	wrong := url.Values{"email": {user.Email}, "password": {"wrong-password"}}

	for range 4 {
		client.Post("/login", wrong)
	}
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertRedirect("/dashboard")
	client.Delete("/logout")

	for range 4 {
		client.Post("/login", wrong)
	}
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertRedirect("/dashboard")
}
