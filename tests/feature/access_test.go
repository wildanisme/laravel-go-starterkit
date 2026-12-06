package feature_test

import (
	"slices"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/tests"
)

func TestAccessListsPermissionsFromEveryRole(t *testing.T) {
	client := tests.New(t)
	user := userWithPermissions(t, client, "users.view", "users.create")

	access, err := models.LoadAccess(client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}

	if !slices.Equal(access.Permissions, []string{"users.create", "users.view"}) {
		t.Errorf("unexpected permissions: %v", access.Permissions)
	}
	if !access.Can("users.view") || access.Can("users.delete") {
		t.Error("expected Can to follow the granted permissions")
	}
}

func TestPermissionsOfInactiveMenusDoNotApply(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	user := userWithPermissions(t, client, "users.view")
	menu := menuKeyed(t, ctx, client, "users")

	if err := model.Update(ctx, &menu, db.Values{"is_active": false}); err != nil {
		t.Fatal(err)
	}

	access, err := models.LoadAccess(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if access.Can("users.view") {
		t.Error("expected an inactive menu to revoke its permissions")
	}
}

func TestPermissionsOfTrashedMenusDoNotApply(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	user := userWithPermissions(t, client, "users.view")
	menu := menuKeyed(t, ctx, client, "users")

	if err := actions.SoftDelete(ctx, &menu); err != nil {
		t.Fatal(err)
	}

	access, err := models.LoadAccess(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if access.Can("users.view") {
		t.Error("expected a trashed menu to revoke its permissions")
	}
}

func TestPermissionsUnderAnInactiveParentMenuDoNotApply(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	user := userWithPermissions(t, client, "users.view")
	menu := menuKeyed(t, ctx, client, "users")
	parent := menuKeyed(t, ctx, client, "access")

	if err := model.Update(ctx, &menu, db.Values{"parent_id": parent.ID}); err != nil {
		t.Fatal(err)
	}
	if err := model.Update(ctx, &parent, db.Values{"is_active": false}); err != nil {
		t.Fatal(err)
	}

	access, err := models.LoadAccess(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if access.Can("users.view") {
		t.Error("expected an inactive parent menu to revoke its children's permissions")
	}
}

func TestSuperAdminsCanDoEverything(t *testing.T) {
	client := tests.New(t)
	user := superAdmin(t, client)

	access, err := models.LoadAccess(client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !access.IsSuperAdmin() || !access.Can("anything.at-all") {
		t.Errorf("expected a super admin to pass every check, got %+v", access)
	}
}

func TestThePermissionAbilityFollowsTheUsersAccess(t *testing.T) {
	client := tests.New(t)
	user := userWithPermissions(t, client, "users.view")
	ctx := auth.WithUser(client.Context(), &user)

	if err := auth.Authorize(ctx, models.HasPermission("users.view")); err != nil {
		t.Errorf("expected users.view to be allowed, got %v", err)
	}
	if err := auth.Authorize(ctx, models.HasPermission("users.delete")); err == nil {
		t.Error("expected users.delete to be denied")
	}
}
