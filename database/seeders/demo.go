package seeders

import (
	"context"
	"fmt"

	"go.laravel.com/config"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

const demoUsers = 20

// demo fills a local database with users to browse; production never gets
// dummy accounts, even when someone runs db:seed there...
func demo(ctx context.Context) error {
	if config.From(ctx).App.Env == config.Production {
		return nil
	}

	exists, err := model.Query[models.User]().WhereLike("email", "%@demo.test", false).Exists(ctx)
	if err != nil || exists {
		return err
	}

	role, err := model.Query[models.Role]().WhereEq("name", models.DefaultRole).First(ctx)
	if err != nil {
		return err
	}

	for i := range demoUsers {
		user, err := factories.User.Create(ctx, func(u *models.User) {
			u.Email = fmt.Sprintf("demo%02d@demo.test", i+1)
			if i%5 == 4 {
				u.IsActive = new(false)
			}
		})
		if err != nil {
			return err
		}
		if _, err := model.Sync(ctx, &user, "roles", []int64{role.ID}); err != nil {
			return err
		}
	}

	return nil
}
