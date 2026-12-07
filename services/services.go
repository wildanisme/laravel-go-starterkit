package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	// Registration lets visitors create their own accounts. It is off unless
	// turned on, since an admin console rarely wants strangers signing up;
	// admins add users from the Users page.
	Registration bool

	// FirstAdmin is the super-admin that db:seed creates in production, and
	// the defaults admin:create offers, so an unattended deploy can create
	// one without the well-known development account...
	FirstAdmin FirstAdmin
}

type FirstAdmin struct {
	Name     string
	Email    string
	Password string
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Registration: env.Bool("REGISTRATION_ENABLED", false),
		FirstAdmin: FirstAdmin{
			Name:     env.String("ADMIN_NAME", "Administrator"),
			Email:    env.String("ADMIN_EMAIL", ""),
			Password: env.String("ADMIN_PASSWORD", ""),
		},
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
