package seeders

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

type userSeed struct {
	name  string
	email string
	role  string
}

var defaultUsers = []userSeed{
	{name: "Administrator", email: "admin@example.com", role: models.SuperAdminRole},
	{name: "Test User", email: "test@example.com", role: models.DefaultRole},
}

func users(ctx context.Context) error {
	ctx = event.Muted(ctx)

	password, err := hash.Make(ctx, "password")
	if err != nil {
		return err
	}

	for _, seed := range defaultUsers {
		user, created, err := model.FirstOrCreate[models.User](ctx,
			db.Values{"email": seed.email},
			db.Values{"name": seed.name, "password": password, "email_verified_at": date.Now(ctx)},
		)
		if err != nil {
			return err
		}
		if !created {
			continue
		}

		role, err := model.Query[models.Role]().WhereEq("name", seed.role).First(ctx)
		if err != nil {
			return err
		}
		if _, err := model.Sync(ctx, &user, "roles", []int64{role.ID}); err != nil {
			return err
		}
	}

	return nil
}
