package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/webtest"
)

func TestTranslationsExportAsTheShippedFormat(t *testing.T) {
	client := withLanguages(t)
	admin := superAdmin(t, client)
	client.ActingAs(&admin).Get("/administrator/translation-exports/id").
		AssertOK().
		AssertDownload("id.json").
		AssertJSONPath("ui.Log in to your account", "Masuk ke akun Anda").
		AssertJSONPath("messages.Users", "Pengguna")

	client.ActingAs(&admin).Get("/administrator/translation-exports/fr").AssertNotFound()
}

func TestImportsTakeOnlyTextsThatFit(t *testing.T) {
	client := withLanguages(t)
	admin := superAdmin(t, client)

	file := webtest.File{Field: "file", Name: "id.json", Content: []byte(`{
		"ui": {
			"Log in": "Login",
			"Log in to your account": "Masuk ke akun Anda",
			"Welcome back, :name": "Selamat datang",
			"Not in the app": "Apa saja"
		},
		"secrets": {"Log in": "x"}
	}`)}
	client.ActingAs(&admin).From("/administrator/translations").
		Upload("/administrator/translation-imports", url.Values{"locale": {"id"}}, file).
		AssertRedirect("/administrator/translations").
		AssertFlash("toast", "2 terjemahan diimpor, 3 dilewati.")

	client.AssertDatabaseHas("translations", db.Values{"locale": "id", "source": "Log in", "value": "Login"})
	client.AssertDatabaseMissing("translations", db.Values{"source": "Log in to your account"})
	client.AssertDatabaseMissing("translations", db.Values{"source": "Welcome back, :name"})
	client.AssertDatabaseHas("audit_logs", db.Values{"auditable_type": "translations", "event": "imported"})
	client.Get("/administrator/login").AssertProp("translations.Log in", "Login")

	client.ActingAs(&admin).Upload("/administrator/translation-imports", url.Values{"locale": {"id"}},
		webtest.File{Field: "file", Name: "id.json", Content: []byte("not json")}).
		AssertInvalid("file")
}
