package actions

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/audit"
	"app/models"
)

func CreateUser(ctx context.Context, user *models.User, roleIDs []int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, user); err != nil {
			return fmt.Errorf("create user: %w", err)
		}

		if len(roleIDs) == 0 {
			return nil
		}
		if _, err := model.Sync(ctx, user, "roles", roleIDs); err != nil {
			return fmt.Errorf("assign roles: %w", err)
		}

		return nil
	})
}

func DefaultRoleIDs(ctx context.Context) ([]int64, error) {
	role, err := model.Query[models.Role]().WhereEq("name", models.DefaultRole).First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return []int64{role.ID}, nil
}

// UpdateUser saves the user's changes and roles together, and audits role
// changes, since join-table writes dispatch no model events...
func UpdateUser(ctx context.Context, user *models.User, values db.Values, roleIDs []int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, user, values); err != nil {
			return fmt.Errorf("update user: %w", err)
		}

		changes, err := model.Sync(ctx, user, "roles", roleIDs)
		if err != nil {
			return fmt.Errorf("sync roles: %w", err)
		}
		if len(changes.Attached) == 0 && len(changes.Detached) == 0 {
			return nil
		}

		return audit.Record(ctx, audit.Entry{
			Event: "roles-synced",
			Type:  "users",
			ID:    &user.ID,
			Old:   map[string]any{"detached_role_ids": changes.Detached},
			New:   map[string]any{"attached_role_ids": changes.Attached},
		})
	})
}

// IsLastSuperAdmin reports whether user is the only active, untrashed
// super-admin, whom no one may demote, deactivate, or delete...
func IsLastSuperAdmin(ctx context.Context, user *models.User) (bool, error) {
	others, err := model.Query[models.User]().
		Scope(models.WithoutTrashed).
		WhereEq("is_active", true).
		WhereNe("id", user.ID).
		WhereRelationEq("roles", "name", models.SuperAdminRole).
		Exists(ctx)
	if err != nil {
		return false, err
	}
	if others {
		return false, nil
	}

	return model.Related[models.Role](user, "roles").WhereEq("name", models.SuperAdminRole).Exists(ctx)
}
