package feature_test

import (
	"context"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

// userWithPermissions creates a user whose only role grants the named
// permissions, each created on the menu its key names...
func userWithPermissions(t *testing.T, client *laraveltest.Client, names ...string) models.User {
	t.Helper()
	ctx := client.Context()

	role := client.Create(factories.Role)
	user := client.Create(factories.User)

	var ids []int64
	for _, name := range names {
		ids = append(ids, permissionNamed(t, ctx, client, name).ID)
	}
	if _, err := model.Sync(ctx, &role, "permissions", ids); err != nil {
		t.Fatal(err)
	}
	if _, err := model.Sync(ctx, &user, "roles", []int64{role.ID}); err != nil {
		t.Fatal(err)
	}

	return user
}

func superAdmin(t *testing.T, client *laraveltest.Client) models.User {
	t.Helper()

	role := roleNamed(t, client, models.SuperAdminRole)
	user := client.Create(factories.User)
	if _, err := model.Sync(client.Context(), &user, "roles", []int64{role.ID}); err != nil {
		t.Fatal(err)
	}

	return user
}

func roleNamed(t *testing.T, client *laraveltest.Client, name string) models.Role {
	t.Helper()

	role, _, err := model.FirstOrCreate[models.Role](client.Context(), db.Values{"name": name}, db.Values{"label": name})
	if err != nil {
		t.Fatal(err)
	}

	return role
}

func permissionNamed(t *testing.T, ctx context.Context, client *laraveltest.Client, name string) models.Permission {
	t.Helper()

	key, action := splitPermission(name)
	menu := menuKeyed(t, ctx, client, key)

	permission, _, err := model.FirstOrCreate[models.Permission](ctx,
		db.Values{"name": name},
		db.Values{"menu_id": menu.ID, "action": action, "label": action},
	)
	if err != nil {
		t.Fatal(err)
	}

	return permission
}

func menuKeyed(t *testing.T, ctx context.Context, client *laraveltest.Client, key string) models.Menu {
	t.Helper()

	menu, err := model.Query[models.Menu]().WhereEq("key", key).First(ctx)
	if err == nil {
		return menu
	}

	return client.Create(factories.Menu, func(m *models.Menu) {
		m.Key = key
		path := "/" + key
		m.Path = &path
	})
}

func splitPermission(name string) (key, action string) {
	i := strings.LastIndex(name, ".")

	return name[:i], name[i+1:]
}
