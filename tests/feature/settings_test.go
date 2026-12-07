package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/actions"
	"app/i18n"
	"app/settings"
	"app/tests"
)

func TestSavedSettingsAreReadBackAndAudited(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	general, err := actions.Settings[settings.General](ctx)
	if err != nil {
		t.Fatal(err)
	}
	if general.Name != "" {
		t.Fatalf("unsaved settings read %q, want the zero value", general.Name)
	}

	general.Name = "JDIH Kabupaten"
	general.NameTranslations = i18n.Translations{"en": "Regency Legal Documentation"}
	if err := actions.SaveSettings(ctx, general); err != nil {
		t.Fatal(err)
	}

	saved, err := actions.Settings[settings.General](ctx)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Name != "JDIH Kabupaten" || saved.NameTranslations["en"] != "Regency Legal Documentation" {
		t.Errorf("read back %+v", saved)
	}
	client.AssertDatabaseHas("audit_logs", db.Values{"auditable_type": "settings.general", "event": "updated"})
}

func TestEachSettingsSectionNeedsItsOwnPermission(t *testing.T) {
	client := tests.New(t)
	viewer := userWithPermissions(t, client, "site-settings.view")
	editor := userWithPermissions(t, client, "site-settings.view", "site-settings.general")

	client.ActingAs(&viewer).Get("/administrator/site-settings").AssertRedirect("/administrator/site-settings/general")
	client.ActingAs(&viewer).Get("/administrator/site-settings/general").AssertOK()
	client.ActingAs(&viewer).Put("/administrator/site-settings/general", url.Values{"name": {"Mine"}}).AssertForbidden()

	client.ActingAs(&editor).Put("/administrator/site-settings/general", url.Values{"name": {"JDIH"}}).
		AssertRedirect("/administrator/site-settings/general")
	client.ActingAs(&viewer).Get("/administrator/site-settings/general").AssertProp("general.name", "JDIH")

	stranger := userWithPermissions(t, client, "dashboard.view")
	client.ActingAs(&stranger).Get("/administrator/site-settings/general").AssertForbidden()
}

func TestTheGeneralSectionKeepsTheSitesNameAndContact(t *testing.T) {
	client := withLanguages(t)
	admin := superAdmin(t, client)

	client.ActingAs(&admin).Put("/administrator/site-settings/general", url.Values{
		"name": {"JDIH Kabupaten"}, "name_translations[en]": {"Regency Legal Documentation"}, "name_translations[fr]": {"Ignored"},
		"tagline": {"Hukum untuk semua"}, "description": {"Dokumen hukum daerah."},
		"email": {"jdih@example.go.id"}, "phone": {"+62 21 555"}, "address": {"Jl. Merdeka 1"},
	}).AssertRedirect("/administrator/site-settings/general")

	general, err := actions.Settings[settings.General](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if general.Name != "JDIH Kabupaten" || general.NameTranslations["en"] != "Regency Legal Documentation" ||
		general.NameTranslations["fr"] != "" || general.Email != "jdih@example.go.id" {
		t.Errorf("saved %+v", general)
	}

	client.ActingAs(&admin).Put("/administrator/site-settings/general", url.Values{"name": {""}, "email": {"not-an-email"}}).
		AssertInvalid("name", "email")
}
