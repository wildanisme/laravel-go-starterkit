package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	// Registration lets visitors create their own accounts; when off, only
	// admins add users from the Users page.
	Registration bool
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Registration: env.Bool("REGISTRATION_ENABLED", true),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
