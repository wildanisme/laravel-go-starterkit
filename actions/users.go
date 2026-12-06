package actions

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"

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
