package feature_test

import (
	"context"
	"slices"
	"testing"

	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func permissionNames(t *testing.T, client interface{ Context() context.Context }, menu *models.Menu) []string {
	t.Helper()

	names, err := model.Related[models.Permission](menu, "permissions").OrderBy("name").Pluck[string](client.Context(), "name")
	if err != nil {
		t.Fatal(err)
	}

	return names
}

func TestSyncingMenuPermissionsCreatesAndRemovesActions(t *testing.T) {
	client := tests.New(t)
	menu := client.Create(factories.Menu, func(m *models.Menu) { m.Key = "reports" })

	if err := actions.SyncMenuPermissions(client.Context(), &menu, []string{"view", "export"}); err != nil {
		t.Fatal(err)
	}
	if err := actions.SyncMenuPermissions(client.Context(), &menu, []string{"view", "soft-delete"}); err != nil {
		t.Fatal(err)
	}

	if names := permissionNames(t, client, &menu); !slices.Equal(names, []string{"reports.soft-delete", "reports.view"}) {
		t.Errorf("unexpected permissions: %v", names)
	}
}

func TestEnsuringMenuPermissionsKeepsExistingActions(t *testing.T) {
	client := tests.New(t)
	menu := client.Create(factories.Menu, func(m *models.Menu) { m.Key = "reports" })

	if err := actions.SyncMenuPermissions(client.Context(), &menu, []string{"export"}); err != nil {
		t.Fatal(err)
	}
	if err := actions.EnsureMenuPermissions(client.Context(), &menu, []string{"view"}); err != nil {
		t.Fatal(err)
	}

	if names := permissionNames(t, client, &menu); !slices.Equal(names, []string{"reports.export", "reports.view"}) {
		t.Errorf("unexpected permissions: %v", names)
	}
}

func TestActionLabelsAreReadable(t *testing.T) {
	if got := actions.ActionLabel("soft-delete"); got != "Soft Delete" {
		t.Errorf("got %q", got)
	}
}

func TestTheMenusSeederCreatesTheDefaultMenusAndPermissions(t *testing.T) {
	client := tests.New(t)

	client.Seed("menus")
	client.Seed("menus")

	users, err := model.Query[models.Menu]().With("parent").WhereEq("key", "users").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if users.Parent == nil || users.Parent.Key != "access" {
		t.Errorf("expected users under access control, got %+v", users.Parent)
	}

	names := permissionNames(t, client, &users)
	want := []string{"users.create", "users.delete", "users.restore", "users.soft-delete", "users.update", "users.view"}
	if !slices.Equal(names, want) {
		t.Errorf("unexpected users permissions: %v", names)
	}
}
