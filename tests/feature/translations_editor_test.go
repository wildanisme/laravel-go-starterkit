package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func TestTheTranslationEditorNeedsPermission(t *testing.T) {
	client := withLanguages(t)
	viewer := userWithPermissions(t, client, "translations.view")

	client.ActingAs(&viewer).Get("/administrator/translations").AssertOK()
	client.ActingAs(&viewer).Put("/administrator/translations", url.Values{
		"locale": {"id"}, "group": {"ui"}, "source": {"Save"}, "value": {"Simpan"},
	}).AssertForbidden()
}

func TestTheEditorListsEachTextWithItsTranslation(t *testing.T) {
	client := withLanguages(t)
	admin := superAdmin(t, client)

	client.ActingAs(&admin).Get("/administrator/translations?locale=id&group=ui&search=log+in+to").
		AssertOK().
		AssertProp("rows.data.0.source", "Log in to your account").
		AssertProp("rows.data.0.shipped", "Masuk ke akun Anda").
		AssertPropMissing("rows.data.1")

	client.ActingAs(&admin).Get("/administrator/translations?locale=id&group=messages&status=missing").
		AssertOK().
		AssertPropMissing("rows.data.0")
}

func TestEditedTranslationsShowRightAwayAndCanBeReset(t *testing.T) {
	client := withLanguages(t)
	admin := superAdmin(t, client)

	client.ActingAs(&admin).From("/administrator/translations").Put("/administrator/translations", url.Values{
		"locale": {"id"}, "group": {"ui"}, "source": {"Log in"}, "value": {"Login"},
	}).AssertRedirect("/administrator/translations")

	client.Get("/administrator/login").AssertProp("translations.Log in", "Login")
	client.AssertDatabaseHas("audit_logs", db.Values{"auditable_type": "translations", "event": "created"})

	edited, err := model.Query[models.Translation]().WhereEq("source", "Log in").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&admin).From("/administrator/translations").Delete(fmt.Sprintf("/administrator/translations/%d", edited.ID)).
		AssertRedirect("/administrator/translations")

	client.WithHeader("X-Inertia-Except-Once-Props", "").Get("/administrator/login").AssertProp("translations.Log in", "Masuk")
}

func TestTranslationsMustKeepTheirPlaceholders(t *testing.T) {
	client := withLanguages(t)
	admin := superAdmin(t, client)

	client.ActingAs(&admin).Put("/administrator/translations", url.Values{
		"locale": {"id"}, "group": {"ui"}, "source": {"Welcome back, :name"}, "value": {"Selamat datang kembali"},
	}).AssertInvalid("value")

	client.ActingAs(&admin).Put("/administrator/translations", url.Values{
		"locale": {"id"}, "group": {"validation"}, "source": {"The :attribute field is required."}, "value": {":Attribute wajib diisi."},
	}).AssertValid()

	client.ActingAs(&admin).Put("/administrator/translations", url.Values{
		"locale": {"id"}, "group": {"ui"}, "source": {"Not a text the app has"}, "value": {"Apa saja"},
	}).AssertInvalid("source")

	client.ActingAs(&admin).Put("/administrator/translations", url.Values{
		"locale": {"fr"}, "group": {"ui"}, "source": {"Save"}, "value": {"Enregistrer"},
	}).AssertInvalid("locale")
}
