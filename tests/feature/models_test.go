package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestRolesLinkUsersAndPermissions(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	user := client.Create(factories.User)

	menu := models.Menu{Key: "users", Title: "Users"}
	if err := model.Create(ctx, &menu); err != nil {
		t.Fatal(err)
	}
	view := models.Permission{MenuID: menu.ID, Action: "view", Name: "users.view", Label: "View"}
	if err := model.Create(ctx, &view); err != nil {
		t.Fatal(err)
	}
	role := models.Role{Name: "editor", Label: "Editor"}
	if err := model.Create(ctx, &role); err != nil {
		t.Fatal(err)
	}

	if _, err := model.Sync(ctx, &role, "permissions", []int64{view.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := model.Sync(ctx, &user, "roles", []int64{role.ID}); err != nil {
		t.Fatal(err)
	}

	loaded, err := model.Query[models.User]().With("roles.permissions.menu").Find(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}

	if len(loaded.Roles) != 1 || len(loaded.Roles[0].Permissions) != 1 {
		t.Fatalf("expected one role with one permission, got %+v", loaded.Roles)
	}
	if got := loaded.Roles[0].Permissions[0].Menu; got == nil || got.Key != "users" {
		t.Errorf("expected the permission to belong to the users menu, got %+v", got)
	}
}

func TestMenusNestUnderParents(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	parent := models.Menu{Key: "access", Title: "Access"}
	if err := model.Create(ctx, &parent); err != nil {
		t.Fatal(err)
	}
	child := models.Menu{ParentID: &parent.ID, Key: "roles", Title: "Roles"}
	if err := model.Create(ctx, &child); err != nil {
		t.Fatal(err)
	}

	loaded, err := model.Query[models.Menu]().With("children").Find(ctx, parent.ID)
	if err != nil {
		t.Fatal(err)
	}

	if len(loaded.Children) != 1 || loaded.Children[0].Key != "roles" {
		t.Errorf("expected the roles menu under access, got %+v", loaded.Children)
	}
	if !loaded.Active() {
		t.Error("expected menus to be active by default")
	}
}

func TestAuditLogsStoreJSONValues(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	log := models.AuditLog{
		Event:     "updated",
		NewValues: new(db.NewJSON(map[string]any{"name": "New"})),
	}
	if err := model.Create(ctx, &log); err != nil {
		t.Fatal(err)
	}

	found, err := model.Find[models.AuditLog](ctx, log.ID)
	if err != nil {
		t.Fatal(err)
	}

	if found.NewValues == nil || found.NewValues.V["name"] != "New" || found.CreatedAt.IsZero() {
		t.Errorf("unexpected audit log: %+v", found)
	}
}

func TestAccessFactoriesBuildValidRecords(t *testing.T) {
	client := tests.New(t)

	permission := client.Create(factories.Permission)
	role := client.Create(factories.Role)
	menu := client.Create(factories.Menu.State(factories.InactiveMenu))
	user := client.Create(factories.User.State(factories.Inactive))

	if permission.MenuID == 0 || role.ID == 0 {
		t.Errorf("expected persisted records, got permission=%+v role=%+v", permission, role)
	}
	if menu.Active() || user.Active() {
		t.Error("expected the inactive states to persist")
	}
}
