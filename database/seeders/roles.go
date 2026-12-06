package seeders

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/models"
)

type roleSeed struct {
	name        string
	label       string
	permissions func(q *model.Builder[models.Permission]) *model.Builder[models.Permission]
}

var defaultRoles = []roleSeed{
	{name: models.SuperAdminRole, label: "Super Admin"},
	{name: "admin", label: "Administrator", permissions: func(q *model.Builder[models.Permission]) *model.Builder[models.Permission] {
		return q.WhereNotLike("name", "menus.%", false).WhereNotLike("name", "permissions.%", false)
	}},
	{name: models.DefaultRole, label: "User", permissions: func(q *model.Builder[models.Permission]) *model.Builder[models.Permission] {
		return q.WhereEq("name", "dashboard.view")
	}},
}

// roles grants each default role its permissions only when the role is new,
// so permissions changed from the Roles page survive a rerun...
func roles(ctx context.Context) error {
	ctx = event.Muted(ctx)

	for _, seed := range defaultRoles {
		role, created, err := model.FirstOrCreate[models.Role](ctx, db.Values{"name": seed.name}, db.Values{"label": seed.label})
		if err != nil {
			return err
		}
		if !created || seed.permissions == nil {
			continue
		}

		ids, err := model.Query[models.Permission]().Scope(seed.permissions).Pluck[int64](ctx, "id")
		if err != nil {
			return err
		}
		if _, err := model.Sync(ctx, &role, "permissions", ids); err != nil {
			return err
		}
	}

	return nil
}
