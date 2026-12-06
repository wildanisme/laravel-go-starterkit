package feature_test

import (
	"fmt"
	"net/url"
	"slices"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func menuForm(key, title string) url.Values {
	return url.Values{
		"key":        {key},
		"title":      {title},
		"icon":       {"FileText"},
		"path":       {"/" + key},
		"sort_order": {"5"},
		"is_active":  {"true"},
	}
}

func groupMenu(t *testing.T, client *laraveltest.Client) models.Menu {
	t.Helper()

	return client.Create(factories.Menu, func(m *models.Menu) { m.Path = nil })
}

func TestUsersWithoutPermissionCannotManageMenus(t *testing.T) {
	client := tests.New(t)
	user := userWithPermissions(t, client, "users.view")

	client.ActingAs(&user).Get("/administrator/menus").AssertForbidden()
	client.ActingAs(&user).Post("/administrator/menus", menuForm("reports", "Reports")).AssertForbidden()
}

func TestMenusAreListed(t *testing.T) {
	client := tests.New(t)
	viewer := userWithPermissions(t, client, "menus.view")

	client.ActingAs(&viewer).Get("/administrator/menus").
		AssertOK().
		AssertInertia("menus/Index").
		AssertProp("menus.0.key", "menus").
		AssertProp("menus.0.permissions.0.name", "menus.view")
}

func TestPageMenusCanBeCreatedWithAViewPermission(t *testing.T) {
	client := tests.New(t)
	creator := userWithPermissions(t, client, "menus.create")
	group := groupMenu(t, client)

	form := menuForm("reports", "Reports")
	form.Set("parent_id", fmt.Sprint(group.ID))
	form.Set("create_view_permission", "true")
	client.ActingAs(&creator).Post("/administrator/menus", form).AssertRedirect("/administrator/menus")

	menu, err := model.Query[models.Menu]().WhereEq("key", "reports").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if menu.CreatedBy == nil || *menu.CreatedBy != creator.ID || menu.ParentID == nil || *menu.ParentID != group.ID {
		t.Errorf("unexpected menu: %+v", menu)
	}
	if names := permissionNames(t, client, &menu); !slices.Equal(names, []string{"reports.view"}) {
		t.Errorf("unexpected permissions: %v", names)
	}
}

func TestMenusCanBeCreatedWithoutPermissions(t *testing.T) {
	client := tests.New(t)
	creator := userWithPermissions(t, client, "menus.create")

	group := menuForm("operations", "Operations")
	group.Set("path", "")
	group.Set("create_view_permission", "true")
	client.ActingAs(&creator).Post("/administrator/menus", group).AssertRedirect("/administrator/menus")
	client.ActingAs(&creator).Post("/administrator/menus", menuForm("reports", "Reports")).AssertRedirect("/administrator/menus")

	client.AssertDatabaseHas("menus", db.Values{"key": "operations", "path": nil})
	client.AssertDatabaseMissing("permissions", db.Values{"name": "operations.view"})
	client.AssertDatabaseMissing("permissions", db.Values{"name": "reports.view"})
}

func TestMenuInputIsValidated(t *testing.T) {
	client := tests.New(t)
	creator := userWithPermissions(t, client, "menus.create")
	page := client.Create(factories.Menu)

	form := menuForm("Not A Key", "")
	form.Set("path", "no-slash")
	form.Set("icon", "lowercase")
	form.Set("parent_id", fmt.Sprint(page.ID))
	client.ActingAs(&creator).Post("/administrator/menus", form).AssertInvalid("key", "title", "path", "icon", "parent_id")

	client.ActingAs(&creator).Post("/administrator/menus", menuForm("menus", "Duplicate")).AssertInvalid("key")

	child := menuForm("orphan", "Orphan")
	child.Set("path", "")
	child.Set("parent_id", fmt.Sprint(groupMenu(t, client).ID))
	client.ActingAs(&creator).Post("/administrator/menus", child).AssertInvalid("path")
}

func TestUpdatingAMenuKeepsItsKeyAndPermissions(t *testing.T) {
	client := tests.New(t)
	editor := superAdmin(t, client)
	menu := client.Create(factories.Menu)
	if err := actions.EnsureMenuPermissions(client.Context(), &menu, []string{"view", "delete"}); err != nil {
		t.Fatal(err)
	}

	form := menuForm("ignored-key", "Renamed")
	form.Set("is_active", "false")
	client.ActingAs(&editor).Put(fmt.Sprintf("/administrator/menus/%d", menu.ID), form).AssertRedirect("/administrator/menus")

	client.AssertDatabaseHas("menus", db.Values{"id": menu.ID, "key": menu.Key, "title": "Renamed", "is_active": false})
	if names := permissionNames(t, client, &menu); !slices.Equal(names, []string{menu.Key + ".delete", menu.Key + ".view"}) {
		t.Errorf("unexpected permissions: %v", names)
	}
}

func TestPagesWithPermissionsCannotBecomeGroups(t *testing.T) {
	client := tests.New(t)
	admin := superAdmin(t, client)
	menu := client.Create(factories.Menu)
	if err := actions.EnsureMenuPermissions(client.Context(), &menu, []string{"view"}); err != nil {
		t.Fatal(err)
	}

	form := menuForm(menu.Key, menu.Title)
	form.Set("path", "")
	client.ActingAs(&admin).Put(fmt.Sprintf("/administrator/menus/%d", menu.ID), form).AssertInvalid("path")
}

func TestGroupsCannotGetAPathOrBeNested(t *testing.T) {
	client := tests.New(t)
	admin := superAdmin(t, client)
	group := groupMenu(t, client)
	client.Create(factories.Menu, func(m *models.Menu) { m.ParentID = &group.ID })

	client.ActingAs(&admin).Put(fmt.Sprintf("/administrator/menus/%d", group.ID), menuForm(group.Key, group.Title)).
		AssertInvalid("path")

	nested := menuForm(group.Key, group.Title)
	nested.Set("path", "")
	nested.Set("parent_id", fmt.Sprint(groupMenu(t, client).ID))
	client.ActingAs(&admin).Put(fmt.Sprintf("/administrator/menus/%d", group.ID), nested).AssertInvalid("path")
}

func TestTheMenusMenuCannotBeHidden(t *testing.T) {
	client := tests.New(t)
	admin := superAdmin(t, client)
	menu := menuKeyed(t, client.Context(), client, "menus")

	form := menuForm("menus", "Menus")
	form.Set("is_active", "false")
	client.ActingAs(&admin).Put(fmt.Sprintf("/administrator/menus/%d", menu.ID), form).AssertInvalid("is_active")
	client.ActingAs(&admin).Delete(fmt.Sprintf("/administrator/menus/%d", menu.ID)).AssertInvalid("menu")
}

func TestMenusCanBeMovedUpAndDown(t *testing.T) {
	client := tests.New(t)
	editor := userWithPermissions(t, client, "menus.update")
	ctx := client.Context()
	parent := client.Create(factories.Menu)
	first := client.Create(factories.Menu, func(m *models.Menu) { m.ParentID = &parent.ID; m.SortOrder = 1 })
	second := client.Create(factories.Menu, func(m *models.Menu) { m.ParentID = &parent.ID; m.SortOrder = 1 })

	client.ActingAs(&editor).From("/administrator/menus").
		Put(fmt.Sprintf("/administrator/menus/%d/position", second.ID), url.Values{"direction": {"up"}}).
		AssertRedirectBack()

	keys, err := model.Query[models.Menu]().WhereEq("parent_id", parent.ID).OrderBy("sort_order").OrderBy("id").Pluck[string](ctx, "key")
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) != 2 || keys[0] != second.Key || keys[1] != first.Key {
		t.Errorf("want %s before %s, got %v", second.Key, first.Key, keys)
	}

	client.ActingAs(&editor).Put(fmt.Sprintf("/administrator/menus/%d/position", second.ID), url.Values{"direction": {"sideways"}}).
		AssertInvalid("direction")
}

func TestMenusCanBeTrashedRestoredAndDeleted(t *testing.T) {
	client := tests.New(t)
	manager := userWithPermissions(t, client, "menus.view", "menus.soft-delete", "menus.restore", "menus.delete")
	menu := client.Create(factories.Menu)
	if err := actions.EnsureMenuPermissions(client.Context(), &menu, []string{"view"}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&manager).From("/administrator/menus").Delete(fmt.Sprintf("/administrator/menus/%d", menu.ID)).AssertRedirectBack()
	client.AssertDatabaseHas("menus", db.Values{"id": menu.ID, "deleted_by": manager.ID})
	client.ActingAs(&manager).Get("/administrator/menus?trashed=1").AssertOK().AssertProp("menus.0.id", menu.ID)

	client.ActingAs(&manager).From("/administrator/menus?trashed=1").Put(fmt.Sprintf("/administrator/trashed-menus/%d", menu.ID), nil).AssertRedirectBack()
	client.AssertDatabaseHas("menus", db.Values{"id": menu.ID, "deleted_at": nil})

	client.ActingAs(&manager).From("/administrator/menus").Delete(fmt.Sprintf("/administrator/menus/%d", menu.ID)).AssertRedirectBack()
	client.ActingAs(&manager).From("/administrator/menus?trashed=1").Delete(fmt.Sprintf("/administrator/trashed-menus/%d", menu.ID)).AssertRedirectBack()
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

	client.ActingAs(&admin).Delete(fmt.Sprintf("/administrator/trashed-menus/%d", parent.ID)).AssertInvalid("menu")
}
