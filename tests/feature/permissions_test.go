package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestUsersWithoutPermissionCannotManagePermissions(t *testing.T) {
	client := tests.New(t)
	user := userWithPermissions(t, client, "menus.view")

	client.ActingAs(&user).Get("/administrator/permissions").AssertForbidden()
	client.ActingAs(&user).Post("/administrator/permissions", url.Values{}).AssertForbidden()
}

func TestPermissionsAreListedAndFilteredByMenu(t *testing.T) {
	client := tests.New(t)
	viewer := userWithPermissions(t, client, "permissions.view", "users.view")
	users := menuKeyed(t, client.Context(), client, "users")

	client.ActingAs(&viewer).Get(fmt.Sprintf("/administrator/permissions?menu=%d", users.ID)).
		AssertOK().
		AssertInertia("permissions/Index").
		AssertProp("permissions.total", 1).
		AssertProp("permissions.data.0.name", "users.view").
		AssertProp("permissions.data.0.roles_count", 1)
}

func TestPermissionsAreCreatedOnAPageMenu(t *testing.T) {
	client := tests.New(t)
	creator := userWithPermissions(t, client, "permissions.create")
	menu := client.Create(factories.Menu, func(m *models.Menu) { m.Key = "reports" })

	client.ActingAs(&creator).Post("/administrator/permissions", url.Values{
		"menu_id": {fmt.Sprint(menu.ID)},
		"action":  {"export"},
		"label":   {"Export reports"},
	}).AssertRedirect("/administrator/permissions")

	client.AssertDatabaseHas("permissions", db.Values{
		"menu_id": menu.ID, "action": "export", "name": "reports.export", "label": "Export reports",
	})
	client.AssertDatabaseHas("audit_logs", db.Values{"event": "created", "auditable_type": "permissions", "user_id": creator.ID})
}

func TestPermissionsNeedAPageMenuAndAUniqueAction(t *testing.T) {
	client := tests.New(t)
	creator := userWithPermissions(t, client, "permissions.create")
	group := groupMenu(t, client)
	menu := menuKeyed(t, client.Context(), client, "permissions")

	client.ActingAs(&creator).Post("/administrator/permissions", url.Values{"menu_id": {fmt.Sprint(group.ID)}, "action": {"bad action"}}).
		AssertInvalid("menu_id", "action", "label")

	client.ActingAs(&creator).Post("/administrator/permissions", url.Values{
		"menu_id": {fmt.Sprint(menu.ID)}, "action": {"create"}, "label": {"Create"},
	}).AssertInvalid("action")
}

func TestOnlyThePermissionLabelCanChange(t *testing.T) {
	client := tests.New(t)
	editor := userWithPermissions(t, client, "permissions.update")
	permission := permissionNamed(t, client.Context(), client, "reports.export")

	client.ActingAs(&editor).Get(fmt.Sprintf("/administrator/permissions/%d/edit", permission.ID)).AssertOK().AssertInertia("permissions/Edit")
	client.ActingAs(&editor).Put(fmt.Sprintf("/administrator/permissions/%d", permission.ID), url.Values{
		"label": {"Export to CSV"}, "action": {"hijack"}, "name": {"users.delete"},
	}).AssertRedirect("/administrator/permissions")

	client.AssertDatabaseHas("permissions", db.Values{"id": permission.ID, "name": "reports.export", "action": "export", "label": "Export to CSV"})
}

func TestDeletingAPermissionRemovesItFromRoles(t *testing.T) {
	client := tests.New(t)
	admin := superAdmin(t, client)
	holder := userWithPermissions(t, client, "reports.export")
	permission := permissionNamed(t, client.Context(), client, "reports.export")

	client.ActingAs(&admin).From("/administrator/permissions").Delete(fmt.Sprintf("/administrator/permissions/%d", permission.ID)).AssertRedirectBack()

	client.AssertDatabaseMissing("permissions", db.Values{"id": permission.ID})
	client.AssertDatabaseMissing("permission_role", db.Values{"permission_id": permission.ID})
	access, err := models.LoadAccess(client.Context(), holder.ID)
	if err != nil {
		t.Fatal(err)
	}
	if access.Can("reports.export") {
		t.Error("the deleted permission still grants access")
	}
}
