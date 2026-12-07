package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
)

func languageIn(t *testing.T, client *laraveltest.Client, code string) models.Language {
	t.Helper()

	language, err := model.Query[models.Language]().WhereEq("code", code).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return language
}

func TestLanguagesNeedPermission(t *testing.T) {
	client := withLanguages(t)
	user := userWithPermissions(t, client, "dashboard.view")

	client.ActingAs(&user).Get("/administrator/languages").AssertForbidden()
}

func TestLanguagesCanBeAddedAndOfferedRightAway(t *testing.T) {
	client := withLanguages(t)
	admin := superAdmin(t, client)

	client.ActingAs(&admin).Post("/administrator/languages", url.Values{
		"code": {"jv"}, "name": {"Basa Jawa"}, "is_active": {"true"}, "sort_order": {"30"},
	}).AssertRedirect("/administrator/languages")

	client.AssertDatabaseHas("languages", db.Values{"code": "jv", "name": "Basa Jawa", "is_default": false})
	client.ActingAs(&admin).Get("/administrator/dashboard").AssertProp("languages.2.code", "jv")

	client.ActingAs(&admin).Post("/administrator/languages", url.Values{"code": {"jv"}, "name": {"Jawa"}}).AssertInvalid("code")
	client.ActingAs(&admin).Post("/administrator/languages", url.Values{"code": {"java"}, "name": {"Jawa"}}).AssertInvalid("code")
}

func TestTheDefaultMovesToTheLanguageMadeDefault(t *testing.T) {
	client := withLanguages(t)
	admin := superAdmin(t, client)
	english := languageIn(t, client, "en")

	client.ActingAs(&admin).Put(fmt.Sprintf("/administrator/languages/%d", english.ID), url.Values{
		"name": {"English"}, "is_active": {"true"}, "is_default": {"true"},
	}).AssertRedirect("/administrator/languages")

	client.AssertDatabaseHas("languages", db.Values{"code": "en", "is_default": true})
	client.AssertDatabaseHas("languages", db.Values{"code": "id", "is_default": false})
	client.Get("/administrator/login").AssertProp("locale", "en")
}

func TestTheDefaultLanguageStaysActiveAndCannotBeDeleted(t *testing.T) {
	client := withLanguages(t)
	admin := superAdmin(t, client)
	indonesian := languageIn(t, client, "id")
	path := fmt.Sprintf("/administrator/languages/%d", indonesian.ID)

	client.ActingAs(&admin).Put(path, url.Values{"name": {"Indonesia"}, "is_default": {"true"}}).AssertInvalid("is_active")
	client.ActingAs(&admin).Put(path, url.Values{"name": {"Indonesia"}, "is_active": {"true"}}).AssertInvalid("is_default")
	client.ActingAs(&admin).Delete(path).AssertInvalid("language")

	client.AssertDatabaseHas("languages", db.Values{"code": "id", "is_default": true, "is_active": true})
}

func TestDeletingALanguageDeletesItsTranslations(t *testing.T) {
	client := withLanguages(t)
	admin := superAdmin(t, client)
	english := languageIn(t, client, "en")
	if err := model.Create(client.Context(), &models.Translation{Locale: "en", GroupName: "ui", Source: "Save", Value: "Keep"}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).Delete(fmt.Sprintf("/administrator/languages/%d", english.ID)).AssertRedirect("/administrator/languages")

	client.AssertDatabaseMissing("languages", db.Values{"code": "en"})
	client.AssertDatabaseMissing("translations", db.Values{"locale": "en"})
	client.AssertDatabaseHas("audit_logs", db.Values{"auditable_type": "languages", "event": "deleted"})
}
