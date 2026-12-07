package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func roleWithPermissions(t *testing.T, client *laraveltest.Client, names ...string) models.Role {
	t.Helper()
	ctx := client.Context()

	role := client.Create(factories.Role)
	var ids []int64
	for _, name := range names {
		ids = append(ids, permissionNamed(t, ctx, client, name).ID)
	}
	if _, err := model.Sync(ctx, &role, "permissions", ids); err != nil {
		t.Fatal(err)
	}

	return role
}

func userWithRole(t *testing.T, client *laraveltest.Client, role models.Role) models.User {
	t.Helper()

	user := client.Create(factories.User)
	if _, err := model.Sync(client.Context(), &user, "roles", []int64{role.ID}); err != nil {
		t.Fatal(err)
	}

	return user
}

func TestManagersCannotGrantRolesBeyondTheirOwnPermissions(t *testing.T) {
	client := tests.New(t)
	manager := userWithPermissions(t, client, "users.view", "users.create", "users.update")
	stronger := roleWithPermissions(t, client, "menus.delete")

	client.ActingAs(&manager).
		Post("/administrator/users", userForm("Sneaky", "sneaky@example.com", stronger.ID)).
		AssertInvalid("role_ids")
	client.AssertDatabaseMissing("users", db.Values{"email": "sneaky@example.com"})

	own, err := model.Query[models.Role]().WhereRelationEq("users", "id", manager.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&manager).Get("/administrator/users/create").
		AssertOK().
		AssertProp("roles.0.id", own.ID).
		AssertPropMissing("roles.1")
}

func TestManagersCannotChangeAccountsWithMoreAccessThanTheirs(t *testing.T) {
	client := tests.New(t)
	manager := userWithPermissions(t, client, "users.view", "users.update", "users.soft-delete")
	boss := userWithRole(t, client, roleWithPermissions(t, client, "users.view", "menus.delete"))

	form := userForm(boss.Name, boss.Email)
	client.ActingAs(&manager).Put(fmt.Sprintf("/administrator/users/%d", boss.ID), form).AssertForbidden()
	client.ActingAs(&manager).Delete(fmt.Sprintf("/administrator/users/%d", boss.ID)).AssertForbidden()
	client.ActingAs(&manager).Get("/administrator/users").AssertOK().AssertProp("manageable", []int64{})
}

func TestManagersCanChangeAccountsWithinTheirAccess(t *testing.T) {
	client := tests.New(t)
	manager := userWithPermissions(t, client, "users.view", "users.update")
	helper := roleWithPermissions(t, client, "users.view")
	staff := userWithRole(t, client, helper)

	form := userForm("Renamed", staff.Email, helper.ID)
	form.Del("password")
	client.ActingAs(&manager).Put(fmt.Sprintf("/administrator/users/%d", staff.ID), form).AssertRedirect("/administrator/users")
	client.AssertDatabaseHas("users", db.Values{"id": staff.ID, "name": "Renamed"})
}
