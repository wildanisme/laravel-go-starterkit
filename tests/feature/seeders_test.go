package feature_test

import (
	"context"
	"net/url"
	"slices"
	"testing"

	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func rolePermissions(t *testing.T, client interface{ Context() context.Context }, name string) []string {
	t.Helper()

	role, err := model.Query[models.Role]().WhereEq("name", name).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	names, err := model.Related[models.Permission](&role, "permissions").OrderBy("name").Pluck[string](client.Context(), "name")
	if err != nil {
		t.Fatal(err)
	}

	return names
}

func TestTheRolesSeederGrantsDefaultPermissions(t *testing.T) {
	client := tests.New(t)
	client.Seed("menus")
	client.Seed("roles")

	if got := rolePermissions(t, client, models.DefaultRole); !slices.Equal(got, []string{"dashboard.view"}) {
		t.Errorf("unexpected user permissions: %v", got)
	}

	admin := rolePermissions(t, client, "admin")
	if !slices.Contains(admin, "users.create") || slices.Contains(admin, "menus.view") || slices.Contains(admin, "permissions.view") {
		t.Errorf("expected admin to manage users but not menus, got %v", admin)
	}

	if got := rolePermissions(t, client, models.SuperAdminRole); len(got) != 0 {
		t.Errorf("expected super-admin to rely on its bypass, got %v", got)
	}
}

func TestRerunningTheRolesSeederKeepsEditedPermissions(t *testing.T) {
	client := tests.New(t)
	client.Seed("menus")
	client.Seed("roles")

	role, err := model.Query[models.Role]().WhereEq("name", models.DefaultRole).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := model.Sync(client.Context(), &role, "permissions", []int64{}); err != nil {
		t.Fatal(err)
	}

	client.Seed("roles")

	if got := rolePermissions(t, client, models.DefaultRole); len(got) != 0 {
		t.Errorf("expected the edited permissions to survive, got %v", got)
	}
}

func TestTheSeededAdminCanLogInAsSuperAdmin(t *testing.T) {
	client := tests.New(t)
	client.Seed("menus")
	client.Seed("roles")
	client.Seed("users")
	client.Seed("users")

	client.Post("/administrator/login", url.Values{"email": {"admin@example.com"}, "password": {"password"}}).
		AssertRedirect("/administrator/dashboard")

	client.Get("/administrator/dashboard").AssertOK().AssertProp("auth.isSuperAdmin", true)
}

func TestTheDemoSeederAddsUsersOnce(t *testing.T) {
	client := tests.New(t)
	client.Seed("menus")
	client.Seed("roles")
	client.Seed("demo")
	client.Seed("demo")

	count, err := model.Query[models.User]().WhereLike("email", "%@demo.test", false).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 20 {
		t.Errorf("want 20 demo users, got %d", count)
	}
	client.AssertDatabaseHas("users", map[string]any{"email": "demo05@demo.test", "is_active": false})
}
