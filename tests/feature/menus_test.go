package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func menuForm(key, title string, actions ...string) url.Values {
	form := url.Values{
		"key":        {key},
		"title":      {title},
		"icon":       {"FileText"},
		"path":       {"/" + key},
		"sort_order": {"5"},
		"is_active":  {"true"},
	}
	for _, action := range actions {
		form.Add("actions[]", action)
	}

	return form
}

func TestUsersWithoutPermissionCannotManageMenus(t *testing.T) {
	client := tests.New(t)
	user := userWithPermissions(t, client, "users.view")

	client.ActingAs(&user).Get("/menus").AssertForbidden()
	client.ActingAs(&user).Post("/menus", menuForm("reports", "Reports", "view")).AssertForbidden()
}

func TestMenusAreListed(t *testing.T) {
	client := tests.New(t)
	viewer := userWithPermissions(t, client, "menus.view")

	client.ActingAs(&viewer).Get("/menus").
		AssertOK().
		AssertInertia("menus/Index").
		AssertProp("menus.0.key", "menus").
		AssertProp("menus.0.permissions.0.name", "menus.view")
}

func TestMenusAreCreatedWithTheirPermissions(t *testing.T) {
	client := tests.New(t)
	creator := userWithPermissions(t, client, "menus.create")

	client.ActingAs(&creator).Post("/menus", menuForm("reports", "Reports", "view", "export")).
		AssertRedirect("/menus")

	menu, err := model.Query[models.Menu]().WhereEq("key", "reports").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if menu.CreatedBy == nil || *menu.CreatedBy != creator.ID || menu.Path == nil || *menu.Path != "/reports" {
		t.Errorf("unexpected menu: %+v", menu)
	}
	client.AssertDatabaseHas("permissions", db.Values{"menu_id": menu.ID, "name": "reports.view", "label": "View"})
	client.AssertDatabaseHas("permissions", db.Values{"menu_id": menu.ID, "name": "reports.export", "label": "Export"})
}

func TestMenuInputIsValidated(t *testing.T) {
	client := tests.New(t)
	creator := userWithPermissions(t, client, "menus.create")
	child := client.Create(factories.Menu)
	parent := client.Create(factories.Menu)
	if err := model.Update(client.Context(), &child, db.Values{"parent_id": parent.ID}); err != nil {
		t.Fatal(err)
	}

	form := menuForm("Not A Key", "", "Bad Action")
	form.Set("path", "no-slash")
	form.Set("icon", "lowercase")
	form.Set("parent_id", fmt.Sprint(child.ID))
	client.ActingAs(&creator).Post("/menus", form).
		AssertInvalid("key", "title", "path", "icon", "parent_id", "actions.0")

	client.ActingAs(&creator).Post("/menus", menuForm("menus", "Duplicate")).AssertInvalid("key")
}

func TestUpdatingAMenuSyncsItsPermissions(t *testing.T) {
	client := tests.New(t)
	editor := superAdmin(t, client)
	menu := client.Create(factories.Menu)
	if err := actions.SyncMenuPermissions(client.Context(), &menu, []string{"view", "delete"}); err != nil {
		t.Fatal(err)
	}

	form := menuForm("ignored-key", "Renamed", "view", "create")
	form.Set("is_active", "false")
	client.ActingAs(&editor).Put(fmt.Sprintf("/menus/%d", menu.ID), form).AssertRedirect("/menus")

	client.AssertDatabaseHas("menus", db.Values{"id": menu.ID, "key": menu.Key, "title": "Renamed", "is_active": false})
	client.AssertDatabaseHas("permissions", db.Values{"name": menu.Key + ".create"})
	client.AssertDatabaseMissing("permissions", db.Values{"name": menu.Key + ".delete"})
	client.AssertDatabaseHas("audit_logs", db.Values{"event": "deleted", "auditable_type": "permissions"})
}

func TestTheMenusMenuCannotBeHidden(t *testing.T) {
	client := tests.New(t)
	admin := superAdmin(t, client)
	menu := menuKeyed(t, client.Context(), client, "menus")

	form := menuForm("menus", "Menus", "view")
	form.Set("is_active", "false")
	client.ActingAs(&admin).Put(fmt.Sprintf("/menus/%d", menu.ID), form).AssertInvalid("is_active")
	client.ActingAs(&admin).Delete(fmt.Sprintf("/menus/%d", menu.ID)).AssertInvalid("menu")
}

func TestMenusCanBeMovedUpAndDown(t *testing.T) {
	client := tests.New(t)
	editor := userWithPermissions(t, client, "menus.update")
	ctx := client.Context()
	parent := client.Create(factories.Menu)
	first := client.Create(factories.Menu, func(m *models.Menu) { m.ParentID = &parent.ID; m.SortOrder = 1 })
	second := client.Create(factories.Menu, func(m *models.Menu) { m.ParentID = &parent.ID; m.SortOrder = 1 })

	client.ActingAs(&editor).From("/menus").
		Put(fmt.Sprintf("/menus/%d/position", second.ID), url.Values{"direction": {"up"}}).
		AssertRedirectBack()

	keys, err := model.Query[models.Menu]().WhereEq("parent_id", parent.ID).OrderBy("sort_order").OrderBy("id").Pluck[string](ctx, "key")
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) != 2 || keys[0] != second.Key || keys[1] != first.Key {
		t.Errorf("want %s before %s, got %v", second.Key, first.Key, keys)
	}

	client.ActingAs(&editor).Put(fmt.Sprintf("/menus/%d/position", second.ID), url.Values{"direction": {"sideways"}}).
		AssertInvalid("direction")
}

func TestMenusCanBeTrashedRestoredAndDeleted(t *testing.T) {
	client := tests.New(t)
	manager := userWithPermissions(t, client, "menus.view", "menus.soft-delete", "menus.restore", "menus.delete")
	menu := client.Create(factories.Menu)
	if err := actions.SyncMenuPermissions(client.Context(), &menu, []string{"view"}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&manager).From("/menus").Delete(fmt.Sprintf("/menus/%d", menu.ID)).AssertRedirectBack()
	client.AssertDatabaseHas("menus", db.Values{"id": menu.ID, "deleted_by": manager.ID})
	client.ActingAs(&manager).Get("/menus?trashed=1").AssertOK().AssertProp("menus.0.id", menu.ID)

	client.ActingAs(&manager).From("/menus?trashed=1").Put(fmt.Sprintf("/trashed-menus/%d", menu.ID), nil).AssertRedirectBack()
	client.AssertDatabaseHas("menus", db.Values{"id": menu.ID, "deleted_at": nil})

	client.ActingAs(&manager).From("/menus").Delete(fmt.Sprintf("/menus/%d", menu.ID)).AssertRedirectBack()
	client.ActingAs(&manager).From("/menus?trashed=1").Delete(fmt.Sprintf("/trashed-menus/%d", menu.ID)).AssertRedirectBack()
	client.AssertDatabaseMissing("menus", db.Values{"id": menu.ID})
	client.AssertDatabaseMissing("permissions", db.Values{"menu_id": menu.ID})
}

func TestMenusWithChildrenCannotBeDeletedPermanently(t *testing.T) {
	client := tests.New(t)
	admin := superAdmin(t, client)
	parent := client.Create(factories.Menu)
	client.Create(factories.Menu, func(m *models.Menu) { m.ParentID = &parent.ID })
	if err := actions.SoftDelete(client.Context(), &parent); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).Delete(fmt.Sprintf("/trashed-menus/%d", parent.ID)).AssertInvalid("menu")
}
