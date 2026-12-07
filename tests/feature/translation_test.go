package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/i18n"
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

func TestEditedTranslationsReachTheNextRequest(t *testing.T) {
	client := withLanguages(t)
	user := client.Create(factories.User)
	ctx := client.Context()
	form := url.Values{"name": {""}, "email": {user.Email}}

	client.ActingAs(&user).WithHeader("Accept-Language", "id").Put("/administrator/profile", form).
		AssertInvalidMessage("name", "Kolom nama wajib diisi.")

	err := model.Create(ctx, &models.Translation{Locale: "id", GroupName: i18n.Validation, Source: "The :attribute field is required.", Value: ":Attribute belum diisi."})
	if err != nil {
		t.Fatal(err)
	}
	if err := actions.TouchTranslations(ctx); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).WithHeader("Accept-Language", "id").Put("/administrator/profile", form).
		AssertInvalidMessage("name", "Nama belum diisi.")
}

func TestALanguageWithoutTranslationsYetBorrowsTheDefault(t *testing.T) {
	client := withLanguages(t)
	user := client.Create(factories.User)
	if err := model.Create(client.Context(), &models.Language{Code: "jv", Name: "Basa Jawa", IsActive: true, SortOrder: 3}); err != nil {
		t.Fatal(err)
	}
	if err := actions.TouchTranslations(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).WithHeader("Accept-Language", "jv").
		Put("/administrator/profile", url.Values{"name": {""}, "email": {user.Email}}).
		AssertInvalidMessage("name", "Kolom nama wajib diisi.")
}

func TestPagesCarryTheDictionaryForTheirLanguage(t *testing.T) {
	client := withLanguages(t)

	client.Get("/administrator/login").AssertOK().AssertProp("translations.Log in", "Masuk")
	client.WithCookie("locale", "en").Get("/administrator/login").AssertOK().AssertPropMissing("translations.Log in")
}

func TestServerMessagesComeBackInTheRequestsLanguage(t *testing.T) {
	client := withLanguages(t)
	user := client.Create(factories.User)

	client.Post("/administrator/login", url.Values{"email": {user.Email}, "password": {"wrong-password"}}).
		AssertInvalidMessage("email", "Email atau kata sandi tidak cocok dengan data kami.")

	client.ActingAs(&user).From("/administrator/profile").
		Put("/administrator/profile", url.Values{"name": {"Budi"}, "email": {user.Email}}).
		AssertFlash("toast", "Profil diperbarui.")

	client.WithCookie("locale", "en").ActingAs(&user).From("/administrator/profile").
		Put("/administrator/profile", url.Values{"name": {"Budi"}, "email": {user.Email}}).
		AssertFlash("toast", "Profile updated.")
}

func TestPageTitlesAreTranslated(t *testing.T) {
	client := withLanguages(t)

	client.Get("/administrator/login").AssertOK().AssertSee("Masuk · Laravel")
}

func TestRuleMessagesAndFieldLabelsAreTranslated(t *testing.T) {
	client := withLanguages(t)
	admin := superAdmin(t, client)

	client.ActingAs(&admin).Post("/administrator/roles", url.Values{"name": {"Not A Slug"}, "label": {"Editors"}}).
		AssertInvalidMessage("name", "Gunakan huruf kecil, angka, dan tanda hubung saja.")

	client.ActingAs(&admin).Post("/administrator/users", url.Values{
		"name": {"Budi"}, "email": {"budi@example.com"}, "password": {"a-long-password-1"},
		"password_confirmation": {"a-long-password-1"}, "role_ids[]": {"99999"},
	}).AssertInvalidMessage("role_ids.0", "Peran yang dipilih tidak valid.")
}
