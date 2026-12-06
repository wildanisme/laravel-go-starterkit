package feature_test

import (
	"fmt"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func roleForm(name, label string, permissionIDs ...int64) url.Values {
	form := url.Values{"name": {name}, "label": {label}}
	for _, id := range permissionIDs {
		form.Add("permission_ids[]", strconv.FormatInt(id, 10))
	}

	return form
}

func TestUsersWithoutPermissionCannotListRoles(t *testing.T) {
	client := tests.New(t)
	user := userWithPermissions(t, client, "users.view")

	client.ActingAs(&user).Get("/administrator/roles").AssertForbidden()
}

func TestRolesAreListedWithCounts(t *testing.T) {
	client := tests.New(t)
	viewer := userWithPermissions(t, client, "roles.view")

	client.ActingAs(&viewer).Get("/administrator/roles").
		AssertOK().
		AssertInertia("roles/Index").
		AssertProp("roles.total", 1).
		AssertProp("roles.data.0.users_count", 1).
		AssertProp("roles.data.0.permissions_count", 1)
}

func TestRolesCanBeCreatedWithPermissions(t *testing.T) {
	client := tests.New(t)
	creator := userWithPermissions(t, client, "roles.create", "users.view")
	usersView := permissionNamed(t, client.Context(), client, "users.view")

	client.ActingAs(&creator).Post("/administrator/roles", roleForm("editor", "Editor", usersView.ID)).
		AssertRedirect("/administrator/roles")

	role, err := model.Query[models.Role]().WhereEq("name", "editor").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("permission_role", db.Values{"role_id": role.ID, "permission_id": usersView.ID})
	client.AssertDatabaseHas("audit_logs", db.Values{"event": "permissions-synced", "auditable_id": role.ID})
}

func TestRoleNamesMustBeSlugsAndUnique(t *testing.T) {
	client := tests.New(t)
	creator := userWithPermissions(t, client, "roles.create")
	roleNamed(t, client, "taken")

	client.ActingAs(&creator).Post("/administrator/roles", roleForm("taken", "")).AssertInvalid("name", "label")
	client.ActingAs(&creator).Post("/administrator/roles", roleForm("not a slug", "Label")).AssertInvalid("name")
}

func TestAdminsCannotGrantPermissionsTheyLack(t *testing.T) {
	client := tests.New(t)
	creator := userWithPermissions(t, client, "roles.create")
	menusDelete := permissionNamed(t, client.Context(), client, "menus.delete")

	client.ActingAs(&creator).Post("/administrator/roles", roleForm("escalated", "Escalated", menusDelete.ID)).
		AssertInvalid("permission_ids")
	client.AssertDatabaseMissing("roles", db.Values{"name": "escalated"})
}

func TestRolesCanBeUpdated(t *testing.T) {
	client := tests.New(t)
	editor := superAdmin(t, client)
	role := client.Create(factories.Role)
	permission := permissionNamed(t, client.Context(), client, "users.view")

	client.ActingAs(&editor).Get(fmt.Sprintf("/administrator/roles/%d/edit", role.ID)).AssertOK().AssertInertia("roles/Edit")
	client.ActingAs(&editor).Put(fmt.Sprintf("/administrator/roles/%d", role.ID), roleForm(role.Name, "Renamed", permission.ID)).
		AssertRedirect("/administrator/roles")

	client.AssertDatabaseHas("roles", db.Values{"id": role.ID, "label": "Renamed", "updated_by": editor.ID})
	client.AssertDatabaseHas("permission_role", db.Values{"role_id": role.ID, "permission_id": permission.ID})
}

func TestTheSuperAdminRoleIsLocked(t *testing.T) {
	client := tests.New(t)
	admin := superAdmin(t, client)
	role := roleNamed(t, client, models.SuperAdminRole)

	client.ActingAs(&admin).Get(fmt.Sprintf("/administrator/roles/%d/edit", role.ID)).AssertForbidden()
	client.ActingAs(&admin).Delete(fmt.Sprintf("/administrator/roles/%d", role.ID)).AssertForbidden()
}

func TestTheDefaultRoleKeepsItsName(t *testing.T) {
	client := tests.New(t)
	admin := superAdmin(t, client)
	role := roleNamed(t, client, models.DefaultRole)

	client.ActingAs(&admin).Put(fmt.Sprintf("/administrator/roles/%d", role.ID), roleForm("member", "Member")).AssertInvalid("name")
	client.ActingAs(&admin).Delete(fmt.Sprintf("/administrator/roles/%d", role.ID)).AssertInvalid("role")
}

func TestRolesInUseCannotBeDeleted(t *testing.T) {
	client := tests.New(t)
	admin := superAdmin(t, client)
	role := client.Create(factories.Role)
	user := client.Create(factories.User)
	if _, err := model.Sync(client.Context(), &user, "roles", []int64{role.ID}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).Delete(fmt.Sprintf("/administrator/roles/%d", role.ID)).AssertInvalid("role")
	client.AssertDatabaseHas("roles", db.Values{"id": role.ID})
}

func TestUnusedRolesCanBeDeleted(t *testing.T) {
	client := tests.New(t)
	admin := superAdmin(t, client)
	role := client.Create(factories.Role)

	client.ActingAs(&admin).From("/administrator/roles").Delete(fmt.Sprintf("/administrator/roles/%d", role.ID)).AssertRedirectBack()
	client.AssertDatabaseMissing("roles", db.Values{"id": role.ID})
	client.AssertDatabaseHas("audit_logs", db.Values{"event": "deleted", "auditable_type": "roles", "auditable_id": role.ID})
}

func TestTheRoleMatrixListsPageMenusWithTheirGroup(t *testing.T) {
	client := tests.New(t)
	client.Seed("menus")
	admin := superAdmin(t, client)

	client.ActingAs(&admin).Get("/administrator/roles/create").
		AssertOK().
		AssertInertia("roles/Create").
		AssertProp("menus.0.key", "dashboard").
		AssertProp("menus.1.key", "users").
		AssertProp("menus.1.parent.key", "access")
}
