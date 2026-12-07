package feature_test

import (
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
