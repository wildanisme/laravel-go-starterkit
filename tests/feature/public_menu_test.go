package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func TestThePublicMenuIsManagedAndShown(t *testing.T) {
	client := withLanguages(t)
	client.Seed("menus")
	admin := superAdmin(t, client)

	client.ActingAs(&admin).Post("/administrator/public-menu", url.Values{
		"label": {"Tentang"}, "label_translations[en]": {"About"}, "url": {"/about"}, "sort_order": {"1"}, "is_active": {"true"},
	}).AssertRedirect("/administrator/public-menu")
	about, err := model.Query[models.PublicMenuItem]().WhereEq("label", "Tentang").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&admin).Post("/administrator/public-menu", url.Values{
		"label": {"Visi"}, "url": {"/about/vision"}, "parent_id": {fmt.Sprint(about.ID)}, "is_active": {"true"},
	})
	client.ActingAs(&admin).Post("/administrator/public-menu", url.Values{
		"label": {"Peraturan"}, "url": {"https://peraturan.go.id"}, "sort_order": {"2"}, "is_active": {"true"},
	})
	client.ActingAs(&admin).Post("/administrator/public-menu", url.Values{
		"label": {"Draf"}, "url": {"/draft"}, "sort_order": {"3"},
	})
	client.AssertDatabaseHas("audit_logs", db.Values{"auditable_type": "public_menu_items", "event": "created"})

	client.Get("/").
		AssertProp("public.menu.0.label", "Tentang").
		AssertProp("public.menu.0.url", "/about").
		AssertProp("public.menu.0.children.0.label", "Visi").
		AssertProp("public.menu.1.external", true).
		AssertProp("public.menu.1.label", "Peraturan")
	client.Get("/en").
		AssertProp("public.menu.0.label", "About").
		AssertProp("public.menu.0.url", "/en/about").
		AssertProp("public.menu.0.children.0.url", "/en/about/vision").
		AssertProp("public.menu.1.url", "https://peraturan.go.id")

	client.ActingAs(&admin).Post("/administrator/public-menu", url.Values{"label": {"x"}, "url": {"javascript:alert(1)"}}).
		AssertInvalid("url")
	client.ActingAs(&admin).Put("/administrator/public-menu/"+fmt.Sprint(about.ID), url.Values{
		"label": {"Tentang"}, "url": {"/about"}, "parent_id": {fmt.Sprint(about.ID)},
	}).AssertInvalid("parent_id")

	client.ActingAs(&admin).Delete("/administrator/public-menu/" + fmt.Sprint(about.ID))
	client.AssertDatabaseMissing("public_menu_items", db.Values{"label": "Visi"})

	viewer := userWithPermissions(t, client, "public-menu.view")
	client.ActingAs(&viewer).Get("/administrator/public-menu").AssertOK().AssertInertia("public-menu/Index")
	client.ActingAs(&viewer).Post("/administrator/public-menu", url.Values{"label": {"x"}, "url": {"/x"}}).AssertForbidden()
}
