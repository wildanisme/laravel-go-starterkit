package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func withLanguages(t *testing.T) *laraveltest.Client {
	t.Helper()

	client := tests.New(t)
	client.Seed("languages")

	return client
}

func TestValidationErrorsComeBackInTheRequestsLanguage(t *testing.T) {
	client := withLanguages(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).WithHeader("Accept-Language", "id-ID,id;q=0.9").
		Put("/administrator/profile", url.Values{"name": {""}, "email": {"not-an-email"}}).
		AssertInvalidMessage("name", "Kolom nama wajib diisi.").
		AssertInvalidMessage("email", "Kolom email harus berupa alamat email yang valid.")

	client.ActingAs(&user).WithHeader("Accept-Language", "en-US").
		Put("/administrator/profile", url.Values{"name": {""}, "email": {user.Email}}).
		AssertInvalidMessage("name", "The name field is required.")
}

func TestVisitorsGetTheDefaultLanguageUnlessTheyAskForAnother(t *testing.T) {
	client := withLanguages(t)

	client.Get("/administrator/login").AssertOK().
		AssertProp("locale", "id").
		AssertProp("languages.0.code", "id").
		AssertProp("languages.1.code", "en")
	client.WithHeader("Accept-Language", "fr-FR,en;q=0.8").Get("/administrator/login").AssertProp("locale", "en")
	client.WithCookie("locale", "en").Get("/administrator/login").AssertProp("locale", "en")
}

func TestAUsersOwnChoiceBeatsTheirBrowser(t *testing.T) {
	client := withLanguages(t)
	english := "en"
	user := client.Create(factories.User, func(u *models.User) { u.Locale = &english })

	client.ActingAs(&user).WithHeader("Accept-Language", "id").Get("/administrator/profile").AssertProp("locale", "en")
}

func TestSwitchedOffLanguagesAreNeverUsed(t *testing.T) {
	client := withLanguages(t)
	if _, err := db.Table("languages").WhereEq("code", "en").Update(client.Context(), db.Values{"is_active": false}); err != nil {
		t.Fatal(err)
	}

	client.WithCookie("locale", "en").Get("/administrator/login").
		AssertProp("locale", "id").
		AssertPropMissing("languages.1")
}

func TestWithoutLanguagesTheAppFallsBackToEnglish(t *testing.T) {
	tests.New(t).Get("/administrator/login").AssertOK().AssertProp("locale", "en")
}
