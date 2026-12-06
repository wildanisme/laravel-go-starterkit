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

	client.Post("/administrator/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertRedirect("/administrator/dashboard")

	client.Delete("/administrator/logout").AssertRedirect("/administrator/login").AssertGuest()
	client.Get("/administrator/dashboard").AssertRedirect("/administrator/login")
	client.AssertDatabaseHas("audit_logs", db.Values{"event": "logout", "user_id": user.ID})
}

func TestGuestsCannotLogOut(t *testing.T) {
	client := tests.New(t)

	client.Delete("/administrator/logout").AssertRedirect("/administrator/login")
}

func TestASuccessfulLoginResetsTheThrottle(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	wrong := url.Values{"email": {user.Email}, "password": {"wrong-password"}}

	for range 4 {
		client.Post("/administrator/login", wrong)
	}
	client.Post("/administrator/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertRedirect("/administrator/dashboard")
	client.Delete("/administrator/logout")

	for range 4 {
		client.Post("/administrator/login", wrong)
	}
	client.Post("/administrator/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertRedirect("/administrator/dashboard")
}
