package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func TestTheSidebarShowsMenusInTheChosenLanguage(t *testing.T) {
	client := withLanguages(t)
	client.Seed("menus")
	user := userWithPermissions(t, client, "dashboard.view")

	client.ActingAs(&user).Get("/administrator/dashboard").AssertProp("navigation.0.title", "Dasbor")
	client.ActingAs(&user).WithCookie("locale", "en").Get("/administrator/dashboard").AssertProp("navigation.0.title", "Dashboard")
}

func TestMenuTitlesCanBeTranslated(t *testing.T) {
	client := withLanguages(t)
	admin := superAdmin(t, client)

	form := menuForm("reports", "Laporan")
	form.Set("title_translations[en]", "Reports")
	form.Set("title_translations[id]", "")
	form.Set("title_translations[fr]", "Rapports")
	client.ActingAs(&admin).Post("/administrator/menus", form).AssertRedirect("/administrator/menus")

	menu, err := model.Query[models.Menu]().WhereEq("key", "reports").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if got := menu.TitleTranslations.V; len(got) != 1 || got["en"] != "Reports" {
		t.Errorf("stored translations %v, want only the English one", got)
	}

	client.ActingAs(&admin).WithCookie("locale", "en").Get("/administrator/menus").AssertProp("menus.0.title", "Reports")
	client.ActingAs(&admin).Get("/administrator/menus").AssertProp("menus.0.title", "Laporan")

	// The edit form gets the title as stored, so saving it can't overwrite it
	// with a translation.
	client.ActingAs(&admin).WithCookie("locale", "en").Get(fmt.Sprintf("/administrator/menus/%d/edit", menu.ID)).
		AssertProp("menu.title", "Laporan").
		AssertProp("menu.title_translations.en", "Reports")
}

func TestSeedingTranslatesOnlyMenusNobodyChanged(t *testing.T) {
	client := withLanguages(t)
	client.Seed("menus")

	users, err := model.Query[models.Menu]().WhereEq("key", "users").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &users, db.Values{"title": "People", "title_translations": db.JSON[map[string]string]{V: map[string]string{}}}); err != nil {
		t.Fatal(err)
	}
	client.Seed("menus")

	client.AssertDatabaseHas("menus", db.Values{"key": "users", "title": "People"})
	users, _ = model.Query[models.Menu]().WhereEq("key", "users").First(client.Context())
	if len(users.TitleTranslations.V) != 0 {
		t.Errorf("the seeder translated a menu an admin renamed: %v", users.TitleTranslations.V)
	}
}
