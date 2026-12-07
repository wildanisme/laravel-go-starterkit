package seeders

import (
	"context"
	"errors"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/services"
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

// users seeds the well-known development accounts below. Production never
// gets them: there db:seed creates only the super-admin named by
// ADMIN_EMAIL and ADMIN_PASSWORD, or no account at all...
func users(ctx context.Context) error {
	ctx = event.Muted(ctx)

	if config.From(ctx).App.Env == config.Production {
		return firstAdmin(ctx)
	}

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

func firstAdmin(ctx context.Context) error {
	admin := services.From(ctx).FirstAdmin
	if admin.Email == "" {
		return nil
	}

	_, err := actions.CreateSuperAdmin(ctx, admin.Name, admin.Email, admin.Password)
	if errors.Is(err, actions.ErrAdminExists) {
		return nil
	}

	return err
}
