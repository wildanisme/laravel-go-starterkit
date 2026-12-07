package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
)

func TestGuestsCanSwitchTheLanguageOnTheSignInPages(t *testing.T) {
	client := withLanguages(t)

	client.From("/administrator/login").Put("/administrator/locale", url.Values{"locale": {"en"}}).
		AssertRedirectBack().
		AssertCookie("locale", "en")
}

func TestUsersKeepTheLanguageTheyChoose(t *testing.T) {
	client := withLanguages(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/administrator/profile").Put("/administrator/locale", url.Values{"locale": {"en"}}).
		AssertRedirectBack()

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "locale": "en"})
	client.ActingAs(&user).WithHeader("Accept-Language", "id").Get("/administrator/profile").AssertProp("locale", "en")
}

func TestOnlyActiveLanguagesCanBeChosen(t *testing.T) {
	client := withLanguages(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Put("/administrator/locale", url.Values{"locale": {"fr"}}).AssertInvalid("locale")
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "locale": nil})
}

func TestImpersonatorsSwitchOnlyTheirOwnLanguage(t *testing.T) {
	client := withLanguages(t)
	admin := superAdmin(t, client)
	target := client.Create(factories.User)

	logIn(client, admin)
	client.Post(fmt.Sprintf("/administrator/users/%d/impersonation", target.ID), nil).AssertRedirect("/administrator/dashboard")

	client.From("/administrator/dashboard").Put("/administrator/locale", url.Values{"locale": {"en"}}).
		AssertRedirectBack().
		AssertCookie("locale", "en")

	client.AssertDatabaseHas("users", db.Values{"id": target.ID, "locale": nil})
}
